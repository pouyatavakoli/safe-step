package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

const spamReport = `{"reason":"Spam","details":"This is an advertisement"}`

func userReports(id uint) string { return fmt.Sprintf("/api/users/%d/reports", id) }

// assertVote votes and checks the answer.
func assertVote(t *testing.T, handler http.Handler, cookie *http.Cookie, id uint, value, score int) {
	t.Helper()
	body := decodeObject(t, send(handler, http.MethodPut, contentPath(id, "/vote"), fmt.Sprintf(`{"value":%d}`, value), cookie), http.StatusOK)
	assertKeys(t, body, "score", "my_vote")
	if body["score"] != float64(score) || body["my_vote"] != float64(value) {
		t.Fatalf("vote %d = %v, want score %d", value, body, score)
	}
}

func assertKarma(t *testing.T, svc *service.Service, userID uint, post, comment int) {
	t.Helper()
	var user models.User
	if err := svc.DB.First(&user, userID).Error; err != nil {
		t.Fatalf("find user: %v", err)
	}
	if user.PostKarma != post || user.CommentKarma != comment {
		t.Fatalf("karma = %d and %d, want %d and %d", user.PostKarma, user.CommentKarma, post, comment)
	}
}

func assertCreated(t *testing.T, handler http.Handler, path, body string, cookie *http.Cookie) {
	t.Helper()
	if rec := send(handler, http.MethodPost, path, body, cookie); rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
}

func TestVote_Upvote(t *testing.T) {
	handler, svc, area, user, cookie := contentTest(t)
	author := testutil.User(t, svc.DB)
	post := scorePost(t, svc, author.ID, area.ID, "post", 0, 0)
	if err := svc.Vote(testutil.User(t, svc.DB).ID, post.ID, 1); err != nil {
		t.Fatalf("Vote: %v", err)
	}
	assertVote(t, handler, cookie, post.ID, 1, 2)
	assertVote(t, handler, cookie, post.ID, 1, 2)

	for _, body := range []string{`{"value":2}`, `{"value":-2}`, `{"value":0.5}`, `{"value":null}`, `{}`} {
		assertError(t, send(handler, http.MethodPut, contentPath(post.ID, "/vote"), body, cookie), http.StatusBadRequest, "invalid")
	}
	removed := userTestPost(t, svc, author.ID, area.ID, models.ContentKindReview, models.ContentStatusRemoved, testNow)
	locked := userTestPlace(t, svc, "locked", "briar", "old-gate")
	lockedPost := scorePost(t, svc, author.ID, locked.ID, "locked", 0, 0)
	for _, id := range []uint{removed.ID, lockedPost.ID, 999999} {
		assertError(t, send(handler, http.MethodPut, contentPath(id, "/vote"), `{"value":1}`, cookie), http.StatusNotFound, "not_found")
	}
	own := scorePost(t, svc, user.ID, area.ID, "own", 0, 0)
	assertError(t, send(handler, http.MethodPut, contentPath(own.ID, "/vote"), `{"value":1}`, cookie), http.StatusForbidden, "not_allowed")
}

func TestVote_Clear(t *testing.T) {
	handler, svc, area, _, cookie := contentTest(t)
	post := scorePost(t, svc, testutil.User(t, svc.DB).ID, area.ID, "post", 0, 0)
	assertVote(t, handler, cookie, post.ID, -1, -1)
	assertVote(t, handler, cookie, post.ID, 0, 0)

	var votes int64
	if err := svc.DB.Model(&models.ContentVote{}).Count(&votes).Error; err != nil || votes != 0 {
		t.Fatalf("votes = %d, %v; want none", votes, err)
	}
}

func TestVote_UpdatesKarma(t *testing.T) {
	handler, svc, area, _, cookie := contentTest(t)
	author := testutil.User(t, svc.DB)
	post := scorePost(t, svc, author.ID, area.ID, "post", 0, 0)
	comment := userTestComment(t, svc, author.ID, area.ID, post.ID, models.ContentStatusVisible, testNow)

	assertVote(t, handler, cookie, post.ID, 1, 1)
	assertKarma(t, svc, author.ID, 1, 0)
	assertVote(t, handler, cookie, post.ID, -1, -1)
	assertKarma(t, svc, author.ID, -1, 0)
	assertVote(t, handler, cookie, comment.ID, 1, 1)
	assertKarma(t, svc, author.ID, -1, 1)
	assertVote(t, handler, cookie, post.ID, 0, 0)
	assertKarma(t, svc, author.ID, 0, 1)
}

func TestVote_Banned(t *testing.T) {
	handler, svc, area, user, _ := contentTest(t)
	post := scorePost(t, svc, user.ID, area.ID, "post", 0, 0)
	banned := bannedCookie(t, svc)

	assertError(t, send(handler, http.MethodPut, contentPath(post.ID, "/vote"), `{"value":1}`, banned), http.StatusForbidden, "not_allowed")
	assertError(t, send(handler, http.MethodPut, contentPath(post.ID, "/vote"), `{"value":1}`, nil), http.StatusUnauthorized, "unauthorized")
	for _, path := range []string{contentPath(post.ID, "/reports"), userReports(user.ID), "/api/cats/1/reports"} {
		assertError(t, send(handler, http.MethodPost, path, spamReport, banned), http.StatusForbidden, "not_allowed")
		assertError(t, send(handler, http.MethodPost, path, spamReport, nil), http.StatusUnauthorized, "unauthorized")
	}
}

func TestReportContent_Valid(t *testing.T) {
	handler, svc, area, user, cookie := contentTest(t)
	post := scorePost(t, svc, testutil.User(t, svc.DB).ID, area.ID, "post", 0, 0)

	for name, body := range map[string]string{
		"no reason":      `{"reason":" ","details":""}`,
		"reason length":  `{"reason":"` + strings.Repeat("س", 101) + `"}`,
		"details length": `{"reason":"Spam","details":"` + strings.Repeat("x", 501) + `"}`,
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, send(handler, http.MethodPost, contentPath(post.ID, "/reports"), body, cookie), http.StatusBadRequest, "invalid")
		})
	}
	assertCreated(t, handler, contentPath(post.ID, "/reports"), spamReport, cookie)

	var report models.Report
	if err := svc.DB.First(&report).Error; err != nil {
		t.Fatalf("find report: %v", err)
	}
	if report.ReporterID != user.ID || report.ContentID == nil || *report.ContentID != post.ID || report.TargetUserID != nil ||
		report.Reason != "Spam" || report.Details != "This is an advertisement" || report.Status != "open" {
		t.Fatalf("report = %+v", report)
	}
	removed := userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, models.ContentStatusRemoved, testNow)
	assertError(t, send(handler, http.MethodPost, contentPath(removed.ID, "/reports"), spamReport, cookie), http.StatusNotFound, "not_found")
}

func TestReportContent_OwnContent(t *testing.T) {
	handler, svc, area, user, cookie := contentTest(t)
	post := scorePost(t, svc, user.ID, area.ID, "post", 0, 0)
	assertError(t, send(handler, http.MethodPost, contentPath(post.ID, "/reports"), spamReport, cookie), http.StatusForbidden, "not_allowed")
}

func TestReportContent_Duplicate(t *testing.T) {
	handler, svc, area, _, cookie := contentTest(t)
	post := scorePost(t, svc, testutil.User(t, svc.DB).ID, area.ID, "post", 0, 0)
	assertCreated(t, handler, contentPath(post.ID, "/reports"), spamReport, cookie)
	assertError(t, send(handler, http.MethodPost, contentPath(post.ID, "/reports"), spamReport, cookie), http.StatusConflict, "conflict")
}

func TestReportUser_Valid(t *testing.T) {
	handler, svc, _, user, cookie := contentTest(t)
	target, other := testutil.User(t, svc.DB), testutil.User(t, svc.DB)
	assertCreated(t, handler, userReports(target.ID), `{"reason":"Unkind language"}`, cookie)
	assertCreated(t, handler, userReports(other.ID), spamReport, cookie)

	var report models.Report
	if err := svc.DB.Where("target_user_id = ?", target.ID).First(&report).Error; err != nil {
		t.Fatalf("find report: %v", err)
	}
	if report.ReporterID != user.ID || report.ContentID != nil || report.Reason != "Unkind language" {
		t.Fatalf("report = %+v", report)
	}
	assertError(t, send(handler, http.MethodPost, userReports(target.ID), spamReport, cookie), http.StatusConflict, "conflict")
	assertError(t, send(handler, http.MethodPost, userReports(999999), spamReport, cookie), http.StatusNotFound, "not_found")
	assertError(t, send(handler, http.MethodPost, "/api/users/mina/reports", spamReport, cookie), http.StatusBadRequest, "invalid")
}

func TestReportUser_Self(t *testing.T) {
	handler, _, _, user, cookie := contentTest(t)
	assertError(t, send(handler, http.MethodPost, userReports(user.ID), spamReport, cookie), http.StatusForbidden, "not_allowed")
}

func TestReportCat_Unknown(t *testing.T) {
	handler, _, _, _, cookie := contentTest(t)
	assertError(t, send(handler, http.MethodPost, "/api/cats/1/reports", spamReport, cookie), http.StatusNotFound, "not_found")
	assertError(t, send(handler, http.MethodPost, "/api/cats/1/reports", `{"reason":""}`, cookie), http.StatusBadRequest, "invalid")
}
