package service

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func contentPlace(t *testing.T, tx *gorm.DB, cityStatus string) (models.User, models.Neighborhood) {
	t.Helper()
	owner := testutil.User(t, tx)
	city := testutil.City(t, tx, cityStatus)
	n := testutil.Neighborhood(t, tx, city)
	return owner, n
}

func TestCreateContent_ValidationAndDefaults(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, n := contentPlace(t, tx, "open")
	input := models.Content{ID: 987, AuthorID: 987, Kind: models.ContentKindPost, NeighborhoodID: n.ID, Title: "  A post  ", Body: " body ", URL: " https://example.test/x ", Status: models.ContentStatusDeleted, ParentID: ptrUint(9), RootID: ptrUint(9), Depth: 50, Upvotes: 9, Downvotes: 8, Score: 1}
	requireNoError(t, s.CreateContent(author.ID, &input))
	if input.ID == 987 || input.AuthorID != author.ID || input.Status != models.ContentStatusVisible || input.Title != "A post" || input.Body != " body " || input.URL != "https://example.test/x" || input.ParentID != nil || input.RootID != nil || input.Depth != 0 || input.Upvotes != 0 || input.Downvotes != 0 || input.Score != 0 || input.CreatedAt.IsZero() || input.UpdatedAt.IsZero() {
		t.Fatalf("unexpected created content: %+v", input)
	}
	for _, kind := range []string{models.ContentKindComment, models.ContentKindNote, "unknown"} {
		c := models.Content{Kind: kind, NeighborhoodID: n.ID, Title: "valid title", Body: "valid body"}
		requireErrorIs(t, s.CreateContent(author.ID, &c), ErrInvalid)
	}
	for _, c := range []models.Content{
		{Kind: models.ContentKindPost, NeighborhoodID: n.ID, Body: "required", Title: " "},
		{Kind: models.ContentKindReview, NeighborhoodID: n.ID, Body: "ok"},
		{Kind: models.ContentKindTip, NeighborhoodID: n.ID, Body: "ok"},
		{Kind: models.ContentKindPost, NeighborhoodID: n.ID, Title: "x", Body: "NUL \x00"},
		{Kind: models.ContentKindReview, NeighborhoodID: n.ID, Title: "x", Body: "ok", URL: "ftp://example.test/a"},
		{Kind: models.ContentKindTip, NeighborhoodID: n.ID, Title: "x", Body: "ok", URL: "https://bad host/a"},
		{Kind: models.ContentKindReview, NeighborhoodID: n.ID, Body: "ok", Title: strings.Repeat("x", 201)},
		{Kind: models.ContentKindReview, NeighborhoodID: n.ID, Title: "x", Body: strings.Repeat("x", 10001)},
		{Kind: models.ContentKindReview, NeighborhoodID: n.ID, Title: "x", Body: "ok", URL: "https://example.test/" + strings.Repeat("x", 486)},
	} {
		requireErrorIs(t, s.CreateContent(author.ID, &c), ErrInvalid)
	}
	for _, kind := range []string{models.ContentKindPost, models.ContentKindReview, models.ContentKindTip} {
		c := models.Content{Kind: kind, NeighborhoodID: n.ID, Title: "ok"}
		requireNoError(t, s.CreateContent(author.ID, &c))
	}
	boundary := models.Content{Kind: models.ContentKindReview, NeighborhoodID: n.ID, Title: strings.Repeat("t", 200), Body: strings.Repeat("b", 10000), URL: "https://x.test/" + strings.Repeat("u", 485)}
	requireNoError(t, s.CreateContent(author.ID, &boundary))
	ordinary := testutil.User(t, tx)
	lockedOwner, lockedN := contentPlace(t, tx, "locked")
	_ = lockedOwner
	locked := models.Content{Kind: models.ContentKindPost, NeighborhoodID: lockedN.ID, Title: "locked", Body: "body"}
	requireErrorIs(t, s.CreateContent(ordinary.ID, &locked), ErrNotAllowed)
	missing := models.Content{Kind: models.ContentKindPost, NeighborhoodID: 999999999, Title: "missing", Body: "body"}
	requireErrorIs(t, s.CreateContent(author.ID, &missing), ErrNotFound)
	end := testNow.Add(time.Hour)
	banned := testutil.User(t, tx)
	testutil.Ban(t, tx, banned, &end)
	blocked := models.Content{Kind: models.ContentKindPost, NeighborhoodID: n.ID, Title: "blocked", Body: "body"}
	requireErrorIs(t, s.CreateContent(banned.ID, &blocked), ErrNotAllowed)
}

func TestCreateContent_Photo(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, n := contentPlace(t, tx, "open")
	// Anybody who may write may add a photo.
	author := testutil.User(t, tx)
	photo := models.Content{Kind: models.ContentKindPhoto, NeighborhoodID: n.ID, URL: " https://example.test/p "}
	requireNoError(t, s.CreateContent(author.ID, &photo))
	if photo.AuthorID != author.ID || photo.URL != "https://example.test/p" || photo.Title != "" || photo.Status != models.ContentStatusVisible {
		t.Fatalf("bad photo: %+v", photo)
	}
	requireNoError(t, s.Edit(author.ID, photo.ID, "The gate", "", photo.URL))
	requireErrorIs(t, s.Edit(testutil.User(t, tx).ID, photo.ID, "x", "", photo.URL), ErrNotAllowed)
	for _, url := range []string{"", "javascript:alert(1)", "https://"} {
		bad := models.Content{Kind: models.ContentKindPhoto, NeighborhoodID: n.ID, URL: url}
		requireErrorIs(t, s.CreateContent(author.ID, &bad), ErrInvalid)
	}
}

func TestLockedCity_BlocksWritesAndReads(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, n := contentPlace(t, tx, "locked")
	c := models.Content{Kind: models.ContentKindPost, AuthorID: owner.ID, NeighborhoodID: n.ID, Title: "locked", Body: "body", Status: models.ContentStatusVisible}
	requireNoError(t, tx.Create(&c).Error)
	newPost := models.Content{Kind: models.ContentKindPost, NeighborhoodID: n.ID, Title: "new", Body: "body"}
	requireErrorIs(t, s.CreateContent(owner.ID, &newPost), ErrNotAllowed)
	newPhoto := models.Content{Kind: models.ContentKindPhoto, NeighborhoodID: n.ID, URL: "https://example.test/photo"}
	requireErrorIs(t, s.CreateContent(owner.ID, &newPhoto), ErrNotAllowed)
	_, err := s.Reply(owner.ID, c.ID, "reply")
	requireErrorIs(t, err, ErrNotAllowed)
	requireErrorIs(t, s.Edit(owner.ID, c.ID, "edit", "body", ""), ErrNotAllowed)
	requireErrorIs(t, s.Delete(owner.ID, c.ID), ErrNotAllowed)
	_, _, err = s.ListContent(n.ID, 0, ContentQuery{})
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestReply_RootDepthAndRestrictions(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, n := contentPlace(t, tx, "open")
	root := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "root", Body: "body", Status: models.ContentStatusVisible}
	requireNoError(t, tx.Create(&root).Error)
	first, err := s.Reply(author.ID, root.ID, "first")
	requireNoError(t, err)
	if first.RootID == nil || *first.RootID != root.ID || first.ParentID == nil || *first.ParentID != root.ID || first.Depth != 1 || first.NeighborhoodID != n.ID {
		t.Fatalf("bad first reply: %+v", first)
	}
	second, err := s.Reply(author.ID, first.ID, "second")
	requireNoError(t, err)
	if second.RootID == nil || *second.RootID != root.ID || second.Depth != 2 {
		t.Fatalf("bad nested reply: %+v", second)
	}
	_, err = s.Reply(author.ID, 999999999, "missing")
	requireErrorIs(t, err, ErrNotFound)
	for _, body := range []string{" ", strings.Repeat("x", 10001)} {
		_, err = s.Reply(author.ID, root.ID, body)
		requireErrorIs(t, err, ErrInvalid)
	}
	for _, status := range []string{models.ContentStatusDeleted, models.ContentStatusRemoved} {
		p := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "hidden", Body: "body", Status: status}
		requireNoError(t, tx.Create(&p).Error)
		_, err = s.Reply(author.ID, p.ID, "no")
		requireErrorIs(t, err, ErrNotAllowed)
	}
	lockedOwner, lockedN := contentPlace(t, tx, "locked")
	lockedParent := models.Content{Kind: models.ContentKindPost, AuthorID: lockedOwner.ID, NeighborhoodID: lockedN.ID, Title: "locked", Body: "body"}
	requireNoError(t, tx.Create(&lockedParent).Error)
	_, err = s.Reply(lockedOwner.ID, lockedParent.ID, "no")
	requireErrorIs(t, err, ErrNotAllowed)
	_, err = s.Reply(author.ID, root.ID, strings.Repeat("d", 1))
	requireNoError(t, err)
}

func TestReply_MaximumDepth(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, n := contentPlace(t, tx, "open")
	p := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "root", Body: "body"}
	requireNoError(t, tx.Create(&p).Error)
	for depth := 1; depth <= 50; depth++ {
		next, err := s.Reply(author.ID, p.ID, "reply")
		requireNoError(t, err)
		p = *next
		if p.Depth != depth {
			t.Fatalf("depth=%d want %d", p.Depth, depth)
		}
	}
	_, err := s.Reply(author.ID, p.ID, "too deep")
	requireErrorIs(t, err, ErrInvalid)
}

func TestEditDelete_OwnershipAndPreservation(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, n := contentPlace(t, tx, "open")
	other := testutil.User(t, tx)
	c := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "old", Body: "old body", URL: "https://example.test", Upvotes: 4, Downvotes: 1, Score: 3}
	requireNoError(t, tx.Create(&c).Error)
	reply, err := s.Reply(author.ID, c.ID, "reply")
	requireNoError(t, err)
	requireErrorIs(t, s.Edit(other.ID, c.ID, "x", "y", ""), ErrNotAllowed)
	requireErrorIs(t, s.Delete(other.ID, c.ID), ErrNotAllowed)
	requireErrorIs(t, s.Edit(author.ID, 999999999, "x", "y", ""), ErrNotFound)
	requireErrorIs(t, s.Delete(author.ID, 999999999), ErrNotFound)
	requireNoError(t, s.Edit(author.ID, c.ID, " changed ", "new body", ""))
	var edited models.Content
	requireNoError(t, tx.First(&edited, c.ID).Error)
	if edited.Title != "changed" || edited.Body != "new body" || edited.EditedAt == nil || edited.Score != 3 || edited.Upvotes != 4 {
		t.Fatalf("bad edit: %+v", edited)
	}
	requireNoError(t, s.Delete(author.ID, c.ID))
	var deleted models.Content
	requireNoError(t, tx.First(&deleted, c.ID).Error)
	if deleted.Status != models.ContentStatusDeleted || deleted.Title != "" || deleted.Body != "" || deleted.URL != "" || deleted.Score != 3 || deleted.Upvotes != 4 || deleted.EditedAt == nil {
		t.Fatalf("bad delete: %+v", deleted)
	}
	thread, err := s.Thread(c.ID, 0)
	requireNoError(t, err)
	if len(thread) != 1 || thread[0].Content.ID != reply.ID {
		t.Fatalf("replies not retained after delete: %#v", thread)
	}
}

func TestEditDelete_ConcurrentLeavesDeletedRow(t *testing.T) {
	db := testutil.NewDB(t)
	author := testutil.User(t, db)
	city := testutil.City(t, db, "open")
	n := testutil.Neighborhood(t, db, city)
	c := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "before", Body: "before body", Status: models.ContentStatusVisible}
	requireNoError(t, db.Create(&c).Error)
	s := New(db)
	start := make(chan struct{})
	var wg sync.WaitGroup
	var editErr, deleteErr error
	wg.Add(2)
	go func() { defer wg.Done(); <-start; editErr = s.Edit(author.ID, c.ID, "racing edit", "racing body", "") }()
	go func() { defer wg.Done(); <-start; deleteErr = s.Delete(author.ID, c.ID) }()
	close(start)
	wg.Wait()
	if deleteErr != nil {
		t.Fatalf("Delete failed: %v", deleteErr)
	}
	if editErr != nil && !errors.Is(editErr, ErrNotAllowed) {
		t.Fatalf("Edit returned unexpected error: %v", editErr)
	}
	var got models.Content
	requireNoError(t, db.First(&got, c.ID).Error)
	if got.Status != models.ContentStatusDeleted || got.Title != "" || got.Body != "" || got.URL != "" {
		t.Fatalf("race left content undeleted or revived: %+v", got)
	}
}

func TestListContent_SortingFilteringAndPagination(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, n := contentPlace(t, tx, "open")
	now := testNow
	rows := []models.Content{{Kind: models.ContentKindPost, Title: "older", Body: "b", Score: 2, CreatedAt: now.Add(-time.Hour)}, {Kind: models.ContentKindReview, Title: "newer", Body: "b", Score: 2, CreatedAt: now}, {Kind: models.ContentKindTip, Title: "top", Body: "b", Score: 9, CreatedAt: now.Add(-2 * time.Hour)}, {Kind: models.ContentKindPost, Title: "hidden", Body: "b", Status: models.ContentStatusRemoved, CreatedAt: now.Add(time.Hour)}, {Kind: models.ContentKindReview, Title: "same time tie", Body: "b", Score: 2, CreatedAt: now}}
	for i := range rows {
		rows[i].AuthorID = author.ID
		rows[i].NeighborhoodID = n.ID
		if rows[i].Status == "" {
			rows[i].Status = models.ContentStatusVisible
		}
		requireNoError(t, tx.Create(&rows[i]).Error)
	}
	newest, _, err := s.ListContent(n.ID, 0, ContentQuery{Sort: "new"})
	requireNoError(t, err)
	if len(newest) != 4 || newest[0].Content.ID != rows[4].ID || newest[1].Content.ID != rows[1].ID || newest[2].Content.ID != rows[0].ID || newest[3].Content.ID != rows[2].ID {
		t.Fatalf("new order/visible filter: %#v", newest)
	}
	top, _, err := s.ListContent(n.ID, 0, ContentQuery{Sort: "top", Limit: 2, Offset: 1})
	requireNoError(t, err)
	if len(top) != 2 || top[0].Content.ID != rows[4].ID || top[1].Content.ID != rows[1].ID {
		t.Fatalf("top pagination: %#v", top)
	}
	topAll, _, err := s.ListContent(n.ID, 0, ContentQuery{Sort: "top"})
	requireNoError(t, err)
	if len(topAll) != 4 || topAll[0].Content.ID != rows[2].ID || topAll[1].Content.ID != rows[4].ID || topAll[2].Content.ID != rows[1].ID || topAll[3].Content.ID != rows[0].ID {
		t.Fatalf("top order/tie-break: %#v", topAll)
	}
	filtered, _, err := s.ListContent(n.ID, 0, ContentQuery{Kind: models.ContentKindPost, Sort: "new"})
	requireNoError(t, err)
	if len(filtered) != 1 || filtered[0].Content.ID != rows[0].ID {
		t.Fatalf("kind filter returned %#v", filtered)
	}
	hot, _, err := s.ListContent(n.ID, 0, ContentQuery{Sort: "hot"})
	requireNoError(t, err)
	if len(hot) != 4 || hot[0].Content.ID != rows[2].ID || hot[1].Content.ID != rows[4].ID || hot[2].Content.ID != rows[1].ID || hot[3].Content.ID != rows[0].ID {
		t.Fatalf("hot sort returned %#v", hot)
	}
	_, _, err = s.ListContent(n.ID, 0, ContentQuery{Kind: models.ContentKindComment})
	requireErrorIs(t, err, ErrInvalid)
	_, _, err = s.ListContent(999999999, 0, ContentQuery{})
	requireErrorIs(t, err, ErrNotFound)
	_, _, err = s.ListContent(n.ID, 0, ContentQuery{Kind: "bad", Sort: "new"})
	requireErrorIs(t, err, ErrInvalid)
	_, _, err = s.ListContent(n.ID, 0, ContentQuery{Sort: "bad"})
	requireErrorIs(t, err, ErrInvalid)
	_, _, err = s.ListContent(n.ID, 0, ContentQuery{Sort: "new", Limit: 1, Offset: -1})
	requireErrorIs(t, err, ErrInvalid)
	locked := testutil.City(t, tx, "locked")
	lockedN := testutil.Neighborhood(t, tx, locked)
	_, _, err = s.ListContent(lockedN.ID, 0, ContentQuery{})
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestListContent_HotSortZeroAndNegativeScores(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, n := contentPlace(t, tx, "open")
	rows := []models.Content{
		{Kind: models.ContentKindPost, Title: "positive", Body: "b", Score: 5},
		{Kind: models.ContentKindPost, Title: "zero", Body: "b", Score: 0},
		{Kind: models.ContentKindPost, Title: "negative", Body: "b", Score: -5},
	}
	for i := range rows {
		rows[i].AuthorID, rows[i].NeighborhoodID, rows[i].CreatedAt = author.ID, n.ID, testNow
		requireNoError(t, tx.Create(&rows[i]).Error)
	}
	got, _, err := s.ListContent(n.ID, 0, ContentQuery{Sort: "hot"})
	requireNoError(t, err)
	if len(got) != 3 || got[0].Content.ID != rows[0].ID || got[1].Content.ID != rows[1].ID || got[2].Content.ID != rows[2].ID {
		t.Fatalf("hot zero/negative order = %#v", got)
	}
}

func TestContentByUser_VisibleNewestAndUnknown(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, n := contentPlace(t, tx, "open")
	older := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "old", Body: "b", CreatedAt: testNow.Add(-time.Hour)}
	newer := models.Content{Kind: models.ContentKindPhoto, AuthorID: author.ID, NeighborhoodID: n.ID, URL: "https://example.test/p", CreatedAt: testNow}
	hidden := models.Content{Kind: models.ContentKindTip, AuthorID: author.ID, NeighborhoodID: n.ID, Body: "hidden", Status: models.ContentStatusDeleted}
	for _, c := range []*models.Content{&older, &newer, &hidden} {
		requireNoError(t, tx.Create(c).Error)
	}
	got, total, err := s.ContentByUser(author.ID, 0, "posts", 0, 0)
	requireNoError(t, err)
	if total != 2 || len(got) != 2 || got[0].Content.ID != newer.ID || got[1].Content.ID != older.ID {
		t.Fatalf("ContentByUser=%#v total=%d", got, total)
	}
	_, _, err = s.ContentByUser(999999999, 0, "posts", 0, 0)
	requireErrorIs(t, err, ErrNotFound)
}

func TestContentByUser_LeavesOutLockedCities(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, open := contentPlace(t, tx, "open")
	city := testutil.City(t, tx, "open")
	n := testutil.Neighborhood(t, tx, city)
	kept := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: open.ID, Title: "kept", Body: "b"}
	other := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "other", Body: "b"}
	requireNoError(t, tx.Create(&kept).Error)
	requireNoError(t, tx.Create(&other).Error)
	got, _, err := s.ContentByUser(author.ID, 0, "posts", 0, 0)
	requireNoError(t, err)
	if len(got) != 2 {
		t.Fatalf("open cities: got %d rows, want 2", len(got))
	}
	requireNoError(t, tx.Model(&city).Update("status", "locked").Error)
	got, _, err = s.ContentByUser(author.ID, 0, "posts", 0, 0)
	requireNoError(t, err)
	if len(got) != 1 || got[0].Content.ID != kept.ID || got[0].Content.Title != "kept" {
		t.Fatalf("locked city content must be left out: %+v", got)
	}
}

func TestThread_DepthFirstOrderingAndRedaction(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, n := contentPlace(t, tx, "open")
	root := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "root", Body: "body", CreatedAt: testNow}
	requireNoError(t, tx.Create(&root).Error)
	a := models.Content{Kind: models.ContentKindComment, AuthorID: author.ID, NeighborhoodID: n.ID, Body: "a", ParentID: ptrUint(root.ID), RootID: ptrUint(root.ID), Depth: 1, Score: 2, CreatedAt: testNow.Add(-time.Minute)}
	b := models.Content{Kind: models.ContentKindComment, AuthorID: author.ID, NeighborhoodID: n.ID, Body: "b", ParentID: ptrUint(root.ID), RootID: ptrUint(root.ID), Depth: 1, Score: 3, CreatedAt: testNow}
	aOld := models.Content{Kind: models.ContentKindComment, AuthorID: author.ID, NeighborhoodID: n.ID, Body: "a old", ParentID: ptrUint(root.ID), RootID: ptrUint(root.ID), Depth: 1, Score: 3, CreatedAt: testNow.Add(-2 * time.Minute)}
	requireNoError(t, tx.Create(&a).Error)
	requireNoError(t, tx.Create(&b).Error)
	requireNoError(t, tx.Create(&aOld).Error)
	bTie := models.Content{Kind: models.ContentKindComment, AuthorID: author.ID, NeighborhoodID: n.ID, Body: "b tie", ParentID: ptrUint(root.ID), RootID: ptrUint(root.ID), Depth: 1, Score: 3, CreatedAt: testNow}
	requireNoError(t, tx.Create(&bTie).Error)
	child := models.Content{Kind: models.ContentKindComment, AuthorID: author.ID, NeighborhoodID: n.ID, Body: "child", ParentID: ptrUint(a.ID), RootID: ptrUint(root.ID), Depth: 2, Score: 10, CreatedAt: testNow}
	removed := models.Content{Kind: models.ContentKindComment, AuthorID: author.ID, NeighborhoodID: n.ID, Body: "secret", Title: "secret", URL: "https://secret.test", Status: models.ContentStatusRemoved, ParentID: ptrUint(root.ID), RootID: ptrUint(root.ID), Depth: 1, CreatedAt: testNow}
	requireNoError(t, tx.Create(&child).Error)
	requireNoError(t, tx.Create(&removed).Error)
	// This one is hidden too, but somebody answered it.
	answered := removed
	answered.ID, answered.Score = 0, -1
	requireNoError(t, tx.Create(&answered).Error)
	answer := models.Content{Kind: models.ContentKindComment, AuthorID: author.ID, NeighborhoodID: n.ID, Body: "answer", ParentID: ptrUint(answered.ID), RootID: ptrUint(root.ID), Depth: 2, CreatedAt: testNow}
	requireNoError(t, tx.Create(&answer).Error)

	thread, err := s.Thread(root.ID, 0)
	requireNoError(t, err)
	want := []uint{aOld.ID, bTie.ID, b.ID, a.ID, child.ID, answered.ID, answer.ID}
	if len(thread) != len(want) {
		t.Fatalf("thread has %d rows, want %d: %+v", len(thread), len(want), thread)
	}
	for i, id := range want {
		if thread[i].Content.ID != id {
			t.Fatalf("thread[%d] = %d, want %d", i, thread[i].Content.ID, id)
		}
	}
	hidden := thread[5]
	if hidden.Content.Title != "" || hidden.Content.Body != "" || hidden.Content.URL != "" || hidden.Content.AuthorID != 0 || hidden.AuthorName != "" {
		t.Fatalf("hidden reply is not redacted: %+v", hidden)
	}
	// Only a post has a thread.
	_, err = s.Thread(b.ID, 0)
	requireErrorIs(t, err, ErrNotFound)
	_, err = s.Thread(999999999, 0)
	requireErrorIs(t, err, ErrNotFound)
	locked := testutil.City(t, tx, "locked")
	lockedN := testutil.Neighborhood(t, tx, locked)
	lockedRoot := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: lockedN.ID, Title: "locked", Body: "body"}
	requireNoError(t, tx.Create(&lockedRoot).Error)
	_, err = s.Thread(lockedRoot.ID, 0)
	requireErrorIs(t, err, ErrNotAllowed)
}

func ptrUint(v uint) *uint { return &v }
func TestReply_NotifiesParentAndTop(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	rootAuthor, area := contentPlace(t, db, "open")
	parentAuthor := testutil.User(t, db)
	replier := testutil.User(t, db)

	root := models.Content{
		Kind:           models.ContentKindPost,
		AuthorID:       rootAuthor.ID,
		NeighborhoodID: area.ID,
		Title:          "Root",
		Body:           "Body",
		Status:         models.ContentStatusVisible,
	}
	requireNoError(t, db.Create(&root).Error)

	parent, err := s.Reply(parentAuthor.ID, root.ID, "Parent reply")
	requireNoError(t, err)

	_, err = s.Reply(replier.ID, parent.ID, "Nested reply")
	requireNoError(t, err)

	var notifications []models.Notification
	requireNoError(t, db.
		Where("content_id = ? AND actor_id = ? AND kind = ?", root.ID, replier.ID, "reply").
		Order("user_id").
		Find(&notifications).Error)

	if len(notifications) != 2 {
		t.Fatalf("notifications = %d, want 2", len(notifications))
	}

	for i, recipientID := range []uint{rootAuthor.ID, parentAuthor.ID} {
		n := notifications[i]

		if n.UserID != recipientID ||
			n.Kind != "reply" ||
			n.ActorID == nil ||
			*n.ActorID != replier.ID ||
			n.ContentID == nil ||
			*n.ContentID != root.ID ||
			n.NeighborhoodID == nil ||
			*n.NeighborhoodID != area.ID ||
			n.Text != "Nested reply" {
			t.Fatalf("notification %d = %+v", i, n)
		}
	}

	_, err = s.Reply(rootAuthor.ID, root.ID, "Self reply")
	requireNoError(t, err)

	var count int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("content_id = ? AND actor_id = ? AND kind = ?", root.ID, rootAuthor.ID, "reply").
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("self-reply notifications = %d, want 0", count)
	}
}
func TestReply_NotificationFailureRollsBack(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	owner, area := contentPlace(t, db, "open")
	replier := testutil.User(t, db)

	root := models.Content{
		Kind:           models.ContentKindPost,
		AuthorID:       owner.ID,
		NeighborhoodID: area.ID,
		Title:          "Root",
		Body:           "Body",
		Status:         models.ContentStatusVisible,
	}
	requireNoError(t, db.Create(&root).Error)

	requireNoError(t, db.Exec(`
		CREATE FUNCTION reject_reply_notification() RETURNS trigger AS $$
		BEGIN
			IF NEW.kind = 'reply' THEN
				RAISE EXCEPTION 'reject reply notification';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql
	`).Error)

	requireNoError(t, db.Exec(`
		CREATE TRIGGER reject_reply_notification
		BEFORE INSERT ON notifications
		FOR EACH ROW
		EXECUTE FUNCTION reject_reply_notification()
	`).Error)

	_, err := s.Reply(replier.ID, root.ID, "Should roll back")
	if err == nil {
		t.Fatal("Reply succeeded despite notification failure")
	}

	var replyCount int64
	requireNoError(t, db.Model(&models.Content{}).
		Where("parent_id = ? AND body = ?", root.ID, "Should roll back").
		Count(&replyCount).Error)

	if replyCount != 0 {
		t.Fatalf("reply count = %d, want 0", replyCount)
	}
}
func TestReply_NotificationText(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"short", "Thanks for sharing"},
		{"long", strings.Repeat("a", 160)},
		{"persian", strings.Repeat("سلام", 40)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testDB(t)
			s := testService(db)

			author, area := contentPlace(t, db, "open")
			replier := testutil.User(t, db)

			post := models.Content{
				Kind:           models.ContentKindPost,
				NeighborhoodID: area.ID,
				Title:          "Post",
				Body:           "Body",
			}
			requireNoError(t, s.CreateContent(author.ID, &post))

			_, err := s.Reply(replier.ID, post.ID, tc.body)
			requireNoError(t, err)

			var notification models.Notification
			requireNoError(t, db.Where("user_id = ? AND content_id = ?", author.ID, post.ID).
				First(&notification).Error)
			runes := []rune(tc.body)
			if len(runes) > 140 {
				runes = runes[:140]
			}

			if notification.Text != string(runes) {
				t.Fatalf("notification text = %q, want %q", notification.Text, string(runes))
			}
		})
	}
}
func TestReply_DeduplicatesRecipients(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	author, area := contentPlace(t, db, "open")
	replier := testutil.User(t, db)

	post := models.Content{
		Kind:           models.ContentKindPost,
		AuthorID:       author.ID,
		NeighborhoodID: area.ID,
		Title:          "Post",
		Body:           "Body",
		Status:         models.ContentStatusVisible,
	}
	requireNoError(t, db.Create(&post).Error)

	parent, err := s.Reply(author.ID, post.ID, "My comment")
	requireNoError(t, err)

	_, err = s.Reply(replier.ID, parent.ID, "Nested reply")
	requireNoError(t, err)

	var notifications []models.Notification
	requireNoError(t, db.Where(
		"user_id = ? AND actor_id = ? AND content_id = ? AND kind = ?",
		author.ID, replier.ID, post.ID, "reply",
	).Find(&notifications).Error)

	if len(notifications) != 1 {
		t.Fatalf("notifications = %d, want 1", len(notifications))
	}

	if notifications[0].Text != "Nested reply" {
		t.Fatalf("notification text = %q, want Nested reply", notifications[0].Text)
	}
}
func TestReply_NoSelfNotify(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	author, area := contentPlace(t, db, "open")

	post := models.Content{
		Kind:           models.ContentKindPost,
		AuthorID:       author.ID,
		NeighborhoodID: area.ID,
		Title:          "Post",
		Body:           "Body",
		Status:         models.ContentStatusVisible,
	}
	requireNoError(t, db.Create(&post).Error)

	_, err := s.Reply(author.ID, post.ID, "My own reply")
	requireNoError(t, err)

	var count int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ? AND kind = ?", author.ID, "reply").
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("self-reply notifications = %d, want 0", count)
	}
}
