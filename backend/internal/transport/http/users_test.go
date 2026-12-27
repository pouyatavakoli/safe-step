package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

var contentKeys = []string{
	"id", "kind", "author", "city_slug", "neighborhood_slug", "parent_id", "root_id",
	"depth", "title", "body", "url", "option_ids", "status", "score", "my_vote",
	"reply_count", "edited_at", "created_at",
}

func userTestUser(t *testing.T, svc *service.Service) models.User {
	t.Helper()
	user := testutil.User(t, svc.DB)
	if err := svc.DB.Model(&user).Updates(map[string]any{
		"display_name":  "Mina",
		"bio":           "Hello",
		"post_karma":    42,
		"comment_karma": 10,
		"created_at":    testNow.Add(-24 * time.Hour),
	}).Error; err != nil {
		t.Fatalf("update test user: %v", err)
	}
	return user
}

func userTestPlace(t *testing.T, svc *service.Service, status, citySlug, areaSlug string) models.Neighborhood {
	t.Helper()
	city := testutil.City(t, svc.DB, status)
	if err := svc.DB.Model(&city).Updates(map[string]any{"slug": citySlug}).Error; err != nil {
		t.Fatalf("rename test city: %v", err)
	}
	n := testutil.Neighborhood(t, svc.DB, city)
	if err := svc.DB.Model(&n).Updates(map[string]any{"slug": areaSlug}).Error; err != nil {
		t.Fatalf("rename test neighborhood: %v", err)
	}
	return n
}

func userTestContent(t *testing.T, svc *service.Service, c models.Content) models.Content {
	t.Helper()
	if err := svc.DB.Create(&c).Error; err != nil {
		t.Fatalf("create test content: %v", err)
	}
	return c
}

func userTestPost(t *testing.T, svc *service.Service, authorID, neighborhoodID uint, kind, status string, createdAt time.Time) models.Content {
	t.Helper()
	return userTestContent(t, svc, models.Content{
		Kind: kind, AuthorID: authorID, NeighborhoodID: neighborhoodID,
		Title: "Title", Body: "Body", Status: status, CreatedAt: createdAt,
	})
}

func userTestComment(t *testing.T, svc *service.Service, authorID, neighborhoodID, rootID uint, status string, createdAt time.Time) models.Content {
	t.Helper()
	parent := rootID
	return userTestContent(t, svc, models.Content{
		Kind: models.ContentKindComment, AuthorID: authorID, NeighborhoodID: neighborhoodID,
		ParentID: &parent, RootID: &parent, Depth: 1, Status: status, CreatedAt: createdAt,
	})
}

func userSession(t *testing.T, svc *service.Service, userID uint) *http.Cookie {
	t.Helper()
	token, _, err := svc.CreateSession(userID, false)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	return &http.Cookie{Name: sessionCookieName, Value: token}
}

func assertContentKeys(t *testing.T, row map[string]any) {
	t.Helper()
	assertKeys(t, row, contentKeys...)
}

func TestUserProfile_Found(t *testing.T) {
	handler, svc := authTest(t)
	user := userTestUser(t, svc)
	other := testutil.User(t, svc.DB)
	openArea := userTestPlace(t, svc, "open", "ashford", "market")
	lockedArea := userTestPlace(t, svc, "locked", "briar", "old-gate")

	root := userTestPost(t, svc, user.ID, openArea.ID, models.ContentKindPost, models.ContentStatusVisible, testNow)
	userTestComment(t, svc, user.ID, openArea.ID, root.ID, models.ContentStatusVisible, testNow)
	userTestPost(t, svc, user.ID, openArea.ID, models.ContentKindPost, models.ContentStatusRemoved, testNow)
	userTestPost(t, svc, user.ID, lockedArea.ID, models.ContentKindPost, models.ContentStatusVisible, testNow)
	userTestPost(t, svc, other.ID, openArea.ID, models.ContentKindPost, models.ContentStatusVisible, testNow)

	rec := send(handler, http.MethodGet, fmt.Sprintf("/api/users/%d", user.ID), "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	var row map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &row); err != nil {
		t.Fatalf("decode: %v", err)
	}
	assertKeys(t, row, "id", "display_name", "bio", "post_karma", "comment_karma", "contribution_count", "created_at")
	if row["id"] != float64(user.ID) || row["display_name"] != "Mina" || row["bio"] != "Hello" ||
		row["post_karma"] != float64(42) || row["comment_karma"] != float64(10) || row["contribution_count"] != float64(2) {
		t.Fatalf("profile = %v", row)
	}
	created, err := time.Parse(time.RFC3339Nano, row["created_at"].(string))
	if err != nil || !created.Equal(user.CreatedAt) {
		t.Fatalf("created_at = %v, want %v", row["created_at"], user.CreatedAt)
	}
}

func TestUserProfile_NotFound(t *testing.T) {
	handler, svc := authTest(t)
	user := userTestUser(t, svc)

	assertError(t, send(handler, http.MethodGet, fmt.Sprintf("/api/users/%d", user.ID+1000), "", nil),
		http.StatusNotFound, "not_found")
	assertError(t, send(handler, http.MethodGet, "/api/users/not-a-number", "", nil),
		http.StatusBadRequest, "invalid")
	// One more than a PostgreSQL bigint can hold.
	assertError(t, send(handler, http.MethodGet, "/api/users/9223372036854775808", "", nil),
		http.StatusBadRequest, "invalid")
}

func TestUserContents_Posts(t *testing.T) {
	handler, svc := authTest(t)
	author := userTestUser(t, svc)
	viewer := testutil.User(t, svc.DB)
	openArea := userTestPlace(t, svc, "open", "ashford", "market")
	lockedArea := userTestPlace(t, svc, "locked", "briar", "old-gate")
	if _, err := svc.Seed("owner@example.test", testPassword); err != nil {
		t.Fatalf("Seed: %v", err)
	}
	var dimWhat, dimWhen models.SafetyDimension
	if err := svc.DB.Where("key = ?", "what").First(&dimWhat).Error; err != nil {
		t.Fatalf("find dimension what: %v", err)
	}
	if err := svc.DB.Where("key = ?", "when").First(&dimWhen).Error; err != nil {
		t.Fatalf("find dimension when: %v", err)
	}
	var optA, optB models.SafetyOption
	if err := svc.DB.Where("key = ?", "theft").First(&optA).Error; err != nil {
		t.Fatalf("find option theft: %v", err)
	}
	if err := svc.DB.Where("key = ?", "day").First(&optB).Error; err != nil {
		t.Fatalf("find option day: %v", err)
	}

	oldPost := userTestPost(t, svc, author.ID, openArea.ID, models.ContentKindPost, models.ContentStatusVisible, testNow.Add(-2*time.Hour))
	note := userTestPost(t, svc, author.ID, openArea.ID, models.ContentKindNote, models.ContentStatusVisible, testNow.Add(-time.Hour))
	for _, v := range []models.SafetyNoteValue{
		{ContentID: note.ID, DimensionID: dimWhen.ID, OptionID: optB.ID},
		{ContentID: note.ID, DimensionID: dimWhat.ID, OptionID: optA.ID},
	} {
		if err := svc.DB.Create(&v).Error; err != nil {
			t.Fatalf("create safety note value: %v", err)
		}
	}
	photo := userTestPost(t, svc, author.ID, openArea.ID, models.ContentKindPhoto, models.ContentStatusVisible, testNow)
	userTestComment(t, svc, author.ID, openArea.ID, photo.ID, models.ContentStatusVisible, testNow)
	userTestComment(t, svc, author.ID, openArea.ID, photo.ID, models.ContentStatusRemoved, testNow)
	userTestPost(t, svc, author.ID, openArea.ID, models.ContentKindPost, models.ContentStatusRemoved, testNow)
	userTestPost(t, svc, author.ID, openArea.ID, models.ContentKindTip, models.ContentStatusDeleted, testNow)
	userTestPost(t, svc, author.ID, lockedArea.ID, models.ContentKindPost, models.ContentStatusVisible, testNow)
	userTestPost(t, svc, viewer.ID, openArea.ID, models.ContentKindPost, models.ContentStatusVisible, testNow)

	if err := svc.Vote(viewer.ID, photo.ID, 1); err != nil {
		t.Fatalf("Vote +1: %v", err)
	}
	if err := svc.Vote(viewer.ID, oldPost.ID, -1); err != nil {
		t.Fatalf("Vote -1: %v", err)
	}

	rec := send(handler, http.MethodGet, fmt.Sprintf("/api/users/%d/contents", author.ID), "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("guest status = %d, body %q", rec.Code, rec.Body.String())
	}
	var guest struct {
		Items []map[string]any `json:"items"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &guest); err != nil {
		t.Fatalf("decode guest response: %v", err)
	}
	if guest.Total != 3 || len(guest.Items) != 3 {
		t.Fatalf("guest total = %d, items = %d; want 3: %v", guest.Total, len(guest.Items), guest.Items)
	}
	wantIDs := []float64{float64(photo.ID), float64(note.ID), float64(oldPost.ID)}
	wantKinds := []string{models.ContentKindPhoto, models.ContentKindNote, models.ContentKindPost}
	wantScores := []float64{1, 0, -1}
	for i, row := range guest.Items {
		assertContentKeys(t, row)
		if row["id"] != wantIDs[i] || row["kind"] != wantKinds[i] {
			t.Fatalf("item %d = %v, want id %v kind %s", i, row, wantIDs[i], wantKinds[i])
		}
		if row["city_slug"] != "ashford" || row["neighborhood_slug"] != "market" || row["status"] != "visible" ||
			row["score"] != wantScores[i] || row["my_vote"] != float64(0) || row["depth"] != float64(0) ||
			row["parent_id"] != nil || row["root_id"] != nil || row["edited_at"] != nil {
			t.Fatalf("item %d fields = %v", i, row)
		}
		authorRow, ok := row["author"].(map[string]any)
		if !ok || len(authorRow) != 2 || authorRow["id"] != float64(author.ID) || authorRow["display_name"] != "Mina" {
			t.Fatalf("item %d author = %v", i, row["author"])
		}
		options, ok := row["option_ids"].([]any)
		if !ok {
			t.Fatalf("item %d option_ids = %v, want array", i, row["option_ids"])
		}
		if i == 1 {
			if len(options) != 2 || options[0] != float64(optA.ID) || options[1] != float64(optB.ID) {
				t.Fatalf("note option_ids = %v, want [%d,%d]", options, optA.ID, optB.ID)
			}
			if row["reply_count"] != float64(0) {
				t.Fatalf("note reply_count = %v, want 0", row["reply_count"])
			}
		} else {
			wantReplies := float64(0)
			if i == 0 {
				wantReplies = 1
			}
			if len(options) != 0 || row["reply_count"] != wantReplies {
				t.Fatalf("item %d option_ids = %v reply_count = %v, want %v", i, options, row["reply_count"], wantReplies)
			}
		}
	}

	authRec := send(handler, http.MethodGet, fmt.Sprintf("/api/users/%d/contents", author.ID), "", userSession(t, svc, viewer.ID))
	if authRec.Code != http.StatusOK {
		t.Fatalf("authenticated status = %d, body %q", authRec.Code, authRec.Body.String())
	}
	var authBody struct {
		Items []map[string]any `json:"items"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(authRec.Body.Bytes(), &authBody); err != nil {
		t.Fatalf("decode authenticated response: %v", err)
	}
	if authBody.Total != 3 || authBody.Items[0]["my_vote"] != float64(1) ||
		authBody.Items[1]["my_vote"] != float64(0) || authBody.Items[2]["my_vote"] != float64(-1) {
		t.Fatalf("my_vote = %v, %v, %v; want 1, 0, -1: %s",
			authBody.Items[0]["my_vote"], authBody.Items[1]["my_vote"], authBody.Items[2]["my_vote"], authRec.Body.String())
	}
}

func TestUserContents_Replies(t *testing.T) {
	handler, svc := authTest(t)
	author := userTestUser(t, svc)
	openArea := userTestPlace(t, svc, "open", "ashford", "market")
	lockedArea := userTestPlace(t, svc, "locked", "briar", "old-gate")

	root := userTestPost(t, svc, author.ID, openArea.ID, models.ContentKindPost, models.ContentStatusVisible, testNow.Add(-3*time.Hour))
	removedRoot := userTestPost(t, svc, author.ID, openArea.ID, models.ContentKindPost, models.ContentStatusRemoved, testNow.Add(-3*time.Hour))
	deletedRoot := userTestPost(t, svc, author.ID, openArea.ID, models.ContentKindPost, models.ContentStatusDeleted, testNow.Add(-3*time.Hour))
	lockedRoot := userTestPost(t, svc, author.ID, lockedArea.ID, models.ContentKindPost, models.ContentStatusVisible, testNow.Add(-3*time.Hour))

	older := userTestComment(t, svc, author.ID, openArea.ID, root.ID, models.ContentStatusVisible, testNow.Add(-2*time.Hour))
	newer := userTestComment(t, svc, author.ID, openArea.ID, root.ID, models.ContentStatusVisible, testNow.Add(-time.Hour))
	userTestComment(t, svc, author.ID, openArea.ID, removedRoot.ID, models.ContentStatusVisible, testNow)
	userTestComment(t, svc, author.ID, openArea.ID, deletedRoot.ID, models.ContentStatusVisible, testNow)
	userTestComment(t, svc, author.ID, openArea.ID, root.ID, models.ContentStatusRemoved, testNow)
	userTestComment(t, svc, author.ID, lockedArea.ID, lockedRoot.ID, models.ContentStatusVisible, testNow)
	userTestPost(t, svc, author.ID, openArea.ID, models.ContentKindPost, models.ContentStatusVisible, testNow)

	rec := send(handler, http.MethodGet, fmt.Sprintf("/api/users/%d/contents?kind=replies", author.ID), "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	var body struct {
		Items []map[string]any `json:"items"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Total != 2 || len(body.Items) != 2 {
		t.Fatalf("total = %d, items = %d; want 2: %v", body.Total, len(body.Items), body.Items)
	}
	for i, want := range []models.Content{newer, older} {
		row := body.Items[i]
		assertContentKeys(t, row)
		if row["id"] != float64(want.ID) || row["kind"] != "comment" ||
			row["parent_id"] != float64(root.ID) || row["root_id"] != float64(root.ID) ||
			row["depth"] != float64(1) || row["city_slug"] != "ashford" || row["neighborhood_slug"] != "market" ||
			row["reply_count"] != float64(0) {
			t.Fatalf("reply %d = %v, want id %d", i, row, want.ID)
		}
	}

	assertError(t, send(handler, http.MethodGet, fmt.Sprintf("/api/users/%d/contents?kind=unknown", author.ID), "", nil),
		http.StatusBadRequest, "invalid")
	assertError(t, send(handler, http.MethodGet, fmt.Sprintf("/api/users/%d/contents", author.ID+1000), "", nil),
		http.StatusNotFound, "not_found")
}

func TestUserContents_Pagination(t *testing.T) {
	handler, svc := authTest(t)
	author := userTestUser(t, svc)
	area := userTestPlace(t, svc, "open", "ashford", "market")

	posts := make([]models.Content, 101)
	for i := range posts {
		posts[i] = models.Content{
			Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: area.ID,
			Title: fmt.Sprintf("Post %d", i), Body: "Body",
			Status: models.ContentStatusVisible, CreatedAt: testNow.Add(-time.Duration(i) * time.Second),
		}
	}
	if err := svc.DB.Create(&posts).Error; err != nil {
		t.Fatalf("create posts: %v", err)
	}

	cases := []struct {
		query string
		want  []uint
		total int
	}{
		{"", []uint{posts[0].ID, posts[1].ID}, 101},
		{"?limit=2&offset=0", []uint{posts[0].ID, posts[1].ID}, 101},
		{"?limit=2&offset=2", []uint{posts[2].ID, posts[3].ID}, 101},
		{"?limit=3&offset=99", []uint{posts[99].ID, posts[100].ID}, 101},
		{"?limit=500", nil, 101},
	}
	for _, tc := range cases {
		rec := send(handler, http.MethodGet, fmt.Sprintf("/api/users/%d/contents%s", author.ID, tc.query), "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body %q", tc.query, rec.Code, rec.Body.String())
		}
		var body struct {
			Items []map[string]any `json:"items"`
			Total int              `json:"total"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s decode: %v", tc.query, err)
		}
		if body.Total != tc.total {
			t.Fatalf("%s total = %d, want %d", tc.query, body.Total, tc.total)
		}
		switch {
		case tc.query == "":
			if len(body.Items) != 20 {
				t.Fatalf("default limit = %d, want 20", len(body.Items))
			}
			for i := 0; i < 20; i++ {
				if body.Items[i]["id"] != float64(posts[i].ID) {
					t.Fatalf("default page item %d = %v, want id %d", i, body.Items[i]["id"], posts[i].ID)
				}
			}
		case tc.query == "?limit=500":
			if len(body.Items) != 100 || body.Items[0]["id"] != float64(posts[0].ID) || body.Items[99]["id"] != float64(posts[99].ID) {
				t.Fatalf("max limit = %d items, first = %v, last = %v; want 100", len(body.Items), body.Items[0]["id"], body.Items[len(body.Items)-1]["id"])
			}
		default:
			if len(body.Items) != len(tc.want) {
				t.Fatalf("%s got %d items, want %d", tc.query, len(body.Items), len(tc.want))
			}
			for i, id := range tc.want {
				if body.Items[i]["id"] != float64(id) {
					t.Fatalf("%s item %d = %v, want %d", tc.query, i, body.Items[i]["id"], id)
				}
			}
		}
	}
}
