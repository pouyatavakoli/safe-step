package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

const marketContents = marketPath + "/contents"

func contentPath(id uint, rest string) string {
	return fmt.Sprintf("/api/contents/%d%s", id, rest)
}

// contentTest returns the API with one open neighbourhood, and one user with
// their session.
func contentTest(t *testing.T) (http.Handler, *service.Service, models.Neighborhood, models.User, *http.Cookie) {
	t.Helper()
	handler, svc := authTest(t)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	user := testutil.User(t, svc.DB)
	return handler, svc, area, user, userSession(t, svc, user.ID)
}

// bannedCookie returns the session of a user with an active ban.
func bannedCookie(t *testing.T, svc *service.Service) *http.Cookie {
	t.Helper()
	user := testutil.User(t, svc.DB)
	testutil.Ban(t, svc.DB, user, nil)
	return userSession(t, svc, user.ID)
}

// scorePost creates a visible post with this title, score and age.
func scorePost(t *testing.T, svc *service.Service, authorID, areaID uint, title string, score int, age time.Duration) models.Content {
	t.Helper()
	return userTestContent(t, svc, models.Content{
		Kind: models.ContentKindReview, AuthorID: authorID, NeighborhoodID: areaID,
		Title: title, Body: "Body", Score: score, CreatedAt: testNow.Add(-age),
	})
}

func contentRows(t *testing.T, list any) []map[string]any {
	t.Helper()
	items, ok := list.([]any)
	if !ok {
		t.Fatalf("list = %v, want an array", list)
	}
	rows := make([]map[string]any, len(items))
	for i, item := range items {
		rows[i] = item.(map[string]any)
		assertContentKeys(t, rows[i])
	}
	return rows
}

// assertIDs checks the IDs of the rows and their order.
func assertIDs(t *testing.T, rows []map[string]any, want ...uint) {
	t.Helper()
	got := make([]uint, len(rows))
	for i, row := range rows {
		got[i] = uint(row["id"].(float64))
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
}

// listed returns the items of a page and checks its total.
func listed(t *testing.T, handler http.Handler, query string, total int) []map[string]any {
	t.Helper()
	body := decodeObject(t, send(handler, http.MethodGet, marketContents+query, "", nil), http.StatusOK)
	assertKeys(t, body, "items", "total")
	if body["total"] != float64(total) {
		t.Fatalf("%s total = %v, want %d", query, body["total"], total)
	}
	return contentRows(t, body["items"])
}

// decodeRows reads a 200 response that is a list of objects.
func decodeRows(t *testing.T, rec *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return rows
}

func decodeList(t *testing.T, rec *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	rows := decodeRows(t, rec)
	for _, row := range rows {
		assertContentKeys(t, row)
	}
	return rows
}

func TestListContent_HiddenAndPaging(t *testing.T) {
	handler, svc, area, user, _ := contentTest(t)
	other := userTestPlace(t, svc, "open", "briar", "market")
	visible, removed := models.ContentStatusVisible, models.ContentStatusRemoved

	post := userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, visible, testNow)
	tip := userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, visible, testNow.Add(-time.Hour))
	userTestComment(t, svc, user.ID, area.ID, tip.ID, visible, testNow)
	userTestPost(t, svc, user.ID, other.ID, models.ContentKindReview, visible, testNow)
	// A hidden post stays only while it has a visible reply.
	userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, removed, testNow)
	answered := userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, removed, testNow.Add(-2*time.Hour))
	userTestComment(t, svc, user.ID, area.ID, answered.ID, visible, testNow)

	rows := listed(t, handler, "?sort=new", 3)
	assertIDs(t, rows, post.ID, tip.ID, answered.ID)
	if rows[1]["reply_count"] != float64(1) || rows[1]["city_slug"] != "ashford" || rows[1]["my_vote"] != float64(0) {
		t.Fatalf("tip = %v", rows[1])
	}
	hidden := rows[2]
	if hidden["author"] != nil || hidden["title"] != "" || hidden["body"] != "" || hidden["status"] != "removed" {
		t.Fatalf("hidden post shows its text or author: %v", hidden)
	}
	assertIDs(t, listed(t, handler, "?sort=new&limit=1&offset=1", 3), tip.ID)

	for _, query := range []string{"?sort=best", "?query=%00", "?aspect=%00"} {
		assertError(t, send(handler, http.MethodGet, marketContents+query, "", nil), http.StatusBadRequest, "invalid")
	}
	if err := svc.DB.Model(&models.City{}).Where("id = ?", area.CityID).Update("status", "locked").Error; err != nil {
		t.Fatalf("lock city: %v", err)
	}
	assertError(t, send(handler, http.MethodGet, marketContents, "", nil), http.StatusNotFound, "not_found")
}

func TestListContent_HotSort(t *testing.T) {
	handler, svc, area, user, _ := contentTest(t)
	// A score of 100 is worth 2 points, as much as 25 hours.
	fresh := scorePost(t, svc, user.ID, area.ID, "fresh", 0, 0)
	loved := scorePost(t, svc, user.ID, area.ID, "loved", 100, 20*time.Hour)
	faded := scorePost(t, svc, user.ID, area.ID, "faded", 100, 30*time.Hour)
	disliked := scorePost(t, svc, user.ID, area.ID, "disliked", -100, 0)

	hot := []uint{loved.ID, fresh.ID, faded.ID, disliked.ID}
	assertIDs(t, listed(t, handler, "", 4), hot...)
	assertIDs(t, listed(t, handler, "?sort=hot", 4), hot...)
	assertIDs(t, listed(t, handler, "?sort=new", 4), disliked.ID, fresh.ID, loved.ID, faded.ID)
	assertIDs(t, listed(t, handler, "?sort=top", 4), loved.ID, faded.ID, fresh.ID, disliked.ID)
}

func TestListContent_Search(t *testing.T) {
	handler, svc, area, user, _ := contentTest(t)
	mina := userTestUser(t, svc)
	post := func(authorID uint, title, body, status string) models.Content {
		return userTestContent(t, svc, models.Content{
			Kind: models.ContentKindReview, AuthorID: authorID, NeighborhoodID: area.ID,
			Title: title, Body: body, Status: status, CreatedAt: testNow,
		})
	}
	byTitle := post(user.ID, "Dark STAIRS", "", models.ContentStatusVisible)
	byBody := post(user.ID, "Careful", "The stairs are wet, 100% sure", models.ContentStatusVisible)
	byAuthor := post(mina.ID, "Hello", "", models.ContentStatusVisible)
	hidden := post(user.ID, "Removed stairs", "", models.ContentStatusRemoved)
	userTestComment(t, svc, user.ID, area.ID, hidden.ID, models.ContentStatusVisible, testNow)

	// The hidden post must not tell that it once said "stairs".
	assertIDs(t, listed(t, handler, "?sort=new&query=stairs", 2), byBody.ID, byTitle.ID)
	assertIDs(t, listed(t, handler, "?query=mina", 1), byAuthor.ID)
	assertIDs(t, listed(t, handler, "?query=100%25", 1), byBody.ID)
	assertIDs(t, listed(t, handler, "?query=t_e", 0))
}

func TestContent_Banned(t *testing.T) {
	handler, svc, area, user, _ := contentTest(t)
	post := scorePost(t, svc, user.ID, area.ID, "post", 0, 0)
	banned := bannedCookie(t, svc)

	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPost, marketContents, `{"body":"x"}`},
		{http.MethodPost, contentPath(post.ID, "/replies"), `{"body":"x"}`},
		{http.MethodPatch, contentPath(post.ID, ""), `{"body":"x"}`},
		{http.MethodDelete, contentPath(post.ID, ""), ""},
	} {
		assertError(t, send(handler, tc.method, tc.path, tc.body, banned), http.StatusForbidden, "not_allowed")
		assertError(t, send(handler, tc.method, tc.path, tc.body, nil), http.StatusUnauthorized, "unauthorized")
	}
}

func TestGetContent_Visible(t *testing.T) {
	handler, svc, area, user, cookie := contentTest(t)
	author := testutil.User(t, svc.DB)
	post := scorePost(t, svc, author.ID, area.ID, "post", 0, 0)
	if err := svc.Vote(user.ID, post.ID, 1); err != nil {
		t.Fatalf("Vote: %v", err)
	}

	row := decodeObject(t, send(handler, http.MethodGet, contentPath(post.ID, ""), "", cookie), http.StatusOK)
	assertContentKeys(t, row)
	if row["id"] != float64(post.ID) || row["title"] != "post" || row["score"] != float64(1) || row["my_vote"] != float64(1) {
		t.Fatalf("content = %v", row)
	}
	row = decodeObject(t, send(handler, http.MethodGet, contentPath(post.ID, ""), "", nil), http.StatusOK)
	if row["my_vote"] != float64(0) {
		t.Fatalf("guest my_vote = %v, want 0", row["my_vote"])
	}
}

func TestGetContent_Removed(t *testing.T) {
	handler, svc, area, user, _ := contentTest(t)
	locked := userTestPlace(t, svc, "locked", "briar", "old-gate")
	visible := models.ContentStatusVisible
	post := userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, visible, testNow)

	for name, id := range map[string]uint{
		"removed": userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, models.ContentStatusRemoved, testNow).ID,
		"deleted": userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, models.ContentStatusDeleted, testNow).ID,
		"locked":  userTestPost(t, svc, user.ID, locked.ID, models.ContentKindReview, visible, testNow).ID,
		"comment": userTestComment(t, svc, user.ID, area.ID, post.ID, visible, testNow).ID,
		"unknown": 999999,
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, send(handler, http.MethodGet, contentPath(id, ""), "", nil), http.StatusNotFound, "not_found")
			assertError(t, send(handler, http.MethodGet, contentPath(id, "/neighbors"), "", nil), http.StatusNotFound, "not_found")
		})
	}
	assertError(t, send(handler, http.MethodGet, "/api/contents/first", "", nil), http.StatusBadRequest, "invalid")
}

func TestThread_ReturnsReplies(t *testing.T) {
	handler, svc, area, user, _ := contentTest(t)
	root := scorePost(t, svc, user.ID, area.ID, "root", 0, 0)
	reply := func(parent models.Content, score int, age time.Duration, status string) models.Content {
		return userTestContent(t, svc, models.Content{
			Kind: models.ContentKindComment, AuthorID: user.ID, NeighborhoodID: area.ID, Body: "reply",
			ParentID: &parent.ID, RootID: &root.ID, Depth: parent.Depth + 1, Score: score, Status: status, CreatedAt: testNow.Add(-age),
		})
	}
	visible, removed := models.ContentStatusVisible, models.ContentStatusRemoved
	young := reply(root, 1, 0, visible)
	old := reply(root, 1, time.Hour, visible)
	best := reply(root, 5, 0, visible)
	under := reply(old, 9, 0, visible)
	reply(root, 7, 0, removed)
	answered := reply(root, -1, 0, removed)
	answer := reply(answered, 0, 0, visible)

	rows := decodeList(t, send(handler, http.MethodGet, contentPath(root.ID, "/thread"), "", nil))
	assertIDs(t, rows, best.ID, old.ID, under.ID, young.ID, answered.ID, answer.ID)
	if hidden := rows[4]; hidden["author"] != nil || hidden["body"] != "" || hidden["status"] != "removed" {
		t.Fatalf("hidden reply shows its text or author: %v", hidden)
	}

	empty := scorePost(t, svc, user.ID, area.ID, "empty", 0, 0)
	if rows := decodeList(t, send(handler, http.MethodGet, contentPath(empty.ID, "/thread"), "", nil)); len(rows) != 0 {
		t.Fatalf("thread = %v, want none", rows)
	}
	locked := userTestPlace(t, svc, "locked", "briar", "old-gate")
	lockedPost := scorePost(t, svc, user.ID, locked.ID, "locked", 0, 0)
	for _, id := range []uint{lockedPost.ID, best.ID, 999999} {
		assertError(t, send(handler, http.MethodGet, contentPath(id, "/thread"), "", nil), http.StatusNotFound, "not_found")
	}
}

func TestReply_Valid(t *testing.T) {
	handler, svc, area, user, cookie := contentTest(t)
	post := scorePost(t, svc, testutil.User(t, svc.DB).ID, area.ID, "post", 0, 0)

	first := decodeObject(t, send(handler, http.MethodPost, contentPath(post.ID, "/replies"), `{"body":"Thanks"}`, cookie), http.StatusCreated)
	assertContentKeys(t, first)
	author, _ := first["author"].(map[string]any)
	if first["kind"] != "comment" || first["body"] != "Thanks" || first["parent_id"] != float64(post.ID) ||
		first["root_id"] != float64(post.ID) || first["depth"] != float64(1) || author["id"] != float64(user.ID) {
		t.Fatalf("reply = %v", first)
	}
	firstID := uint(first["id"].(float64))
	second := decodeObject(t, send(handler, http.MethodPost, contentPath(firstID, "/replies"), `{"body":"Sure"}`, cookie), http.StatusCreated)
	if second["parent_id"] != float64(firstID) || second["root_id"] != float64(post.ID) || second["depth"] != float64(2) {
		t.Fatalf("reply to a reply = %v", second)
	}

	for _, body := range []string{`{"body":" "}`, `{}`, `{"body":"` + strings.Repeat("x", 10001) + `"}`} {
		assertError(t, send(handler, http.MethodPost, contentPath(post.ID, "/replies"), body, cookie), http.StatusBadRequest, "invalid")
	}
	removed := userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, models.ContentStatusRemoved, testNow)
	assertError(t, send(handler, http.MethodPost, contentPath(removed.ID, "/replies"), `{"body":"x"}`, cookie), http.StatusNotFound, "not_found")
}

func TestEditContent_Author(t *testing.T) {
	handler, svc, area, user, cookie := contentTest(t)
	post := scorePost(t, svc, user.ID, area.ID, "post", 0, 0)
	comment := userTestComment(t, svc, user.ID, area.ID, post.ID, models.ContentStatusVisible, testNow)

	row := decodeObject(t, send(handler, http.MethodPatch, contentPath(post.ID, ""), `{"body":"New","aspects":[],"image_ids":[]}`, cookie), http.StatusOK)
	assertContentKeys(t, row)
	// Only older reviews have a title, and it stays as it was.
	if row["title"] != "post" || row["body"] != "New" || row["edited_at"] == nil {
		t.Fatalf("edited = %v", row)
	}
	row = decodeObject(t, send(handler, http.MethodPatch, contentPath(comment.ID, ""), `{"body":"Changed"}`, cookie), http.StatusOK)
	if row["title"] != "" || row["body"] != "Changed" {
		t.Fatalf("edited comment = %v", row)
	}
	assertError(t, send(handler, http.MethodPatch, contentPath(post.ID, ""), `{"title":"x","body":"x"}`, cookie), http.StatusBadRequest, "invalid")
	assertError(t, send(handler, http.MethodPatch, contentPath(comment.ID, ""), `{"body":" "}`, cookie), http.StatusBadRequest, "invalid")
}

func TestEditContent_NotAuthor(t *testing.T) {
	handler, svc, area, _, cookie := contentTest(t)
	post := scorePost(t, svc, testutil.User(t, svc.DB).ID, area.ID, "post", 0, 0)

	assertError(t, send(handler, http.MethodPatch, contentPath(post.ID, ""), `{"body":"x"}`, cookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(handler, http.MethodDelete, contentPath(post.ID, ""), "", cookie), http.StatusForbidden, "not_allowed")
}

func TestDeleteContent_Author(t *testing.T) {
	handler, svc, area, user, cookie := contentTest(t)
	post := scorePost(t, svc, user.ID, area.ID, "post", 0, 0)

	rec := send(handler, http.MethodDelete, contentPath(post.ID, ""), "", cookie)
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	var stored models.Content
	if err := svc.DB.First(&stored, post.ID).Error; err != nil {
		t.Fatalf("find content: %v", err)
	}
	if stored.Status != models.ContentStatusDeleted {
		t.Fatalf("status = %s, want deleted", stored.Status)
	}
	assertError(t, send(handler, http.MethodDelete, contentPath(post.ID, ""), "", cookie), http.StatusNotFound, "not_found")
}

func TestNeighbors_MiddlePost(t *testing.T) {
	handler, svc, area, user, _ := contentTest(t)
	other := userTestPlace(t, svc, "open", "briar", "market")
	oldest := scorePost(t, svc, user.ID, area.ID, "oldest", 0, 2*time.Hour)
	middle := scorePost(t, svc, user.ID, area.ID, "middle", 0, time.Hour)
	// Two posts of the same moment: the higher ID counts as newer.
	newer := scorePost(t, svc, user.ID, area.ID, "newer", 0, time.Hour)
	scorePost(t, svc, user.ID, other.ID, "elsewhere", 0, time.Hour)
	userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, models.ContentStatusRemoved, testNow.Add(-90*time.Minute))
	userTestComment(t, svc, user.ID, area.ID, middle.ID, models.ContentStatusVisible, testNow.Add(-90*time.Minute))

	around := func(id uint) map[string]any {
		body := decodeObject(t, send(handler, http.MethodGet, contentPath(id, "/neighbors"), "", nil), http.StatusOK)
		assertKeys(t, body, "previous", "next")
		return body
	}
	body := around(middle.ID)
	previous, _ := body["previous"].(map[string]any)
	next, _ := body["next"].(map[string]any)
	assertKeys(t, previous, "id", "title")
	if previous["id"] != float64(newer.ID) || previous["title"] != "newer" || next["id"] != float64(oldest.ID) {
		t.Fatalf("neighbours = %v", body)
	}
	if body := around(newer.ID); body["previous"] != nil {
		t.Fatalf("newest post has a previous one: %v", body)
	}
	if body := around(oldest.ID); body["next"] != nil {
		t.Fatalf("oldest post has a next one: %v", body)
	}
}
