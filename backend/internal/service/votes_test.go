package service

import (
	"sync"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func voteFixture(t *testing.T, tx *gorm.DB, kind string) (models.User, models.User, models.Content) {
	t.Helper()
	author, voter := testutil.User(t, tx), testutil.User(t, tx)
	city := testutil.City(t, tx, "open")
	n := testutil.Neighborhood(t, tx, city)
	c := models.Content{Kind: kind, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "vote target", Body: "body", Status: models.ContentStatusVisible}
	c.UpdatedAt = time.Date(2020, time.January, 2, 3, 4, 5, 0, time.UTC)
	if kind == models.ContentKindComment {
		root := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "root", Body: "root body", Status: models.ContentStatusVisible}
		requireNoError(t, tx.Create(&root).Error)
		c.ParentID, c.RootID, c.Depth = &root.ID, &root.ID, 1
		c.Title = ""
	}
	requireNoError(t, tx.Create(&c).Error)
	return author, voter, c
}

func assertVoteState(t *testing.T, tx *gorm.DB, author models.User, c models.Content, up, down, score, postKarma, commentKarma int, voteCount int64, voterID uint) {
	t.Helper()
	var got models.Content
	requireNoError(t, tx.First(&got, c.ID).Error)
	if got.Upvotes != up || got.Downvotes != down || got.Score != score {
		t.Fatalf("content counters=(%d,%d,%d), want=(%d,%d,%d)", got.Upvotes, got.Downvotes, got.Score, up, down, score)
	}
	var user models.User
	requireNoError(t, tx.First(&user, author.ID).Error)
	if user.PostKarma != postKarma || user.CommentKarma != commentKarma {
		t.Fatalf("author karma=(%d,%d), want=(%d,%d)", user.PostKarma, user.CommentKarma, postKarma, commentKarma)
	}
	var count int64
	requireNoError(t, tx.Model(&models.ContentVote{}).Where("content_id = ?", c.ID).Count(&count).Error)
	if count != voteCount {
		t.Fatalf("vote count=%d, want %d", count, voteCount)
	}
	if voterID != 0 && voteCount == 1 {
		var vote models.ContentVote
		requireNoError(t, tx.Where("user_id = ? AND content_id = ?", voterID, c.ID).First(&vote).Error)
		if vote.Value != up-down {
			t.Fatalf("vote value=%d, expected %d", vote.Value, up-down)
		}
	}
}

func TestVote_UpThenDown(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, voter, c := voteFixture(t, tx, models.ContentKindPost)
	originalUpdatedAt := c.UpdatedAt
	requireNoError(t, s.Vote(voter.ID, c.ID, 1))
	assertVoteUpdatedAt(t, tx, c.ID, originalUpdatedAt)
	assertVoteState(t, tx, author, c, 1, 0, 1, 1, 0, 1, voter.ID)
	requireNoError(t, s.Vote(voter.ID, c.ID, -1))
	assertVoteUpdatedAt(t, tx, c.ID, originalUpdatedAt)
	assertVoteState(t, tx, author, c, 0, 1, -1, -1, 0, 1, voter.ID)
	requireNoError(t, s.Vote(voter.ID, c.ID, 1))
	assertVoteUpdatedAt(t, tx, c.ID, originalUpdatedAt)
	assertVoteState(t, tx, author, c, 1, 0, 1, 1, 0, 1, voter.ID)
}

func TestVote_Repeat(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, voter, c := voteFixture(t, tx, models.ContentKindPost)
	originalUpdatedAt := c.UpdatedAt
	requireNoError(t, s.Vote(voter.ID, c.ID, 1))
	requireNoError(t, s.Vote(voter.ID, c.ID, 1))
	assertVoteUpdatedAt(t, tx, c.ID, originalUpdatedAt)
	assertVoteState(t, tx, author, c, 1, 0, 1, 1, 0, 1, voter.ID)
	requireNoError(t, s.Vote(voter.ID, c.ID, -1))
	requireNoError(t, s.Vote(voter.ID, c.ID, -1))
	assertVoteUpdatedAt(t, tx, c.ID, originalUpdatedAt)
	assertVoteState(t, tx, author, c, 0, 1, -1, -1, 0, 1, voter.ID)
	requireNoError(t, s.Vote(voter.ID, c.ID, 0))
	requireNoError(t, s.Vote(voter.ID, c.ID, 0))
	assertVoteUpdatedAt(t, tx, c.ID, originalUpdatedAt)
	assertVoteState(t, tx, author, c, 0, 0, 0, 0, 0, 0, voter.ID)
}

func TestVote_Withdraw(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, voter, c := voteFixture(t, tx, models.ContentKindPost)
	originalUpdatedAt := c.UpdatedAt
	requireNoError(t, s.Vote(voter.ID, c.ID, 1))
	assertVoteUpdatedAt(t, tx, c.ID, originalUpdatedAt)
	requireNoError(t, s.Vote(voter.ID, c.ID, 0))
	assertVoteUpdatedAt(t, tx, c.ID, originalUpdatedAt)
	assertVoteState(t, tx, author, c, 0, 0, 0, 0, 0, 0, voter.ID)
	requireNoError(t, s.Vote(voter.ID, c.ID, -1))
	assertVoteUpdatedAt(t, tx, c.ID, originalUpdatedAt)
	requireNoError(t, s.Vote(voter.ID, c.ID, 0))
	assertVoteUpdatedAt(t, tx, c.ID, originalUpdatedAt)
	assertVoteState(t, tx, author, c, 0, 0, 0, 0, 0, 0, voter.ID)
	requireNoError(t, s.Vote(voter.ID, c.ID, 0))
}

func assertVoteUpdatedAt(t *testing.T, tx *gorm.DB, contentID uint, want time.Time) {
	t.Helper()
	var got models.Content
	requireNoError(t, tx.First(&got, contentID).Error)
	if !got.UpdatedAt.Equal(want) {
		t.Fatalf("vote changed content.updated_at: got %s, want %s", got.UpdatedAt, want)
	}
}

func TestVote_Self(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")
	n := testutil.Neighborhood(t, tx, city)
	c := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "own", Body: "body", Status: models.ContentStatusVisible}
	requireNoError(t, tx.Create(&c).Error)
	for _, value := range []int{1, -1, 0} {
		requireErrorIs(t, s.Vote(author.ID, c.ID, value), ErrNotAllowed)
	}
	assertVoteState(t, tx, author, c, 0, 0, 0, 0, 0, 0, 0)
}

func TestVote_Banned(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, voter, c := voteFixture(t, tx, models.ContentKindPost)
	ends := testNow.Add(time.Hour)
	testutil.Ban(t, tx, voter, &ends)
	requireErrorIs(t, s.Vote(voter.ID, c.ID, 1), ErrNotAllowed)
	assertVoteState(t, tx, author, c, 0, 0, 0, 0, 0, 0, 0)
}

func TestVote_CommentKarma(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	commentAuthor, voter, comment := voteFixture(t, tx, models.ContentKindComment)
	requireNoError(t, s.Vote(voter.ID, comment.ID, 1))
	assertVoteState(t, tx, commentAuthor, comment, 1, 0, 1, 0, 1, 1, voter.ID)
	requireNoError(t, s.Vote(voter.ID, comment.ID, -1))
	assertVoteState(t, tx, commentAuthor, comment, 0, 1, -1, 0, -1, 1, voter.ID)
	requireNoError(t, s.Vote(voter.ID, comment.ID, 0))
	assertVoteState(t, tx, commentAuthor, comment, 0, 0, 0, 0, 0, 0, voter.ID)
	root := models.Content{Kind: models.ContentKindPost, AuthorID: commentAuthor.ID, NeighborhoodID: comment.NeighborhoodID, Title: "root", Body: "body", Status: models.ContentStatusVisible}
	requireNoError(t, tx.Create(&root).Error)
	requireNoError(t, s.Vote(voter.ID, root.ID, 1))
	assertVoteState(t, tx, commentAuthor, root, 1, 0, 1, 1, 0, 1, voter.ID)
}

func TestVote_ValidationAndRestrictions(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, voter, c := voteFixture(t, tx, models.ContentKindPost)
	for _, value := range []int{-2, 2} {
		requireErrorIs(t, s.Vote(voter.ID, c.ID, value), ErrInvalid)
	}
	requireErrorIs(t, s.Vote(999999999, c.ID, 1), ErrNotFound)
	requireErrorIs(t, s.Vote(voter.ID, 999999999, 1), ErrNotFound)
	assertVoteState(t, tx, author, c, 0, 0, 0, 0, 0, 0, 0)
	for _, status := range []string{models.ContentStatusRemoved, models.ContentStatusDeleted} {
		hidden := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: c.NeighborhoodID, Title: "hidden", Body: "body", Status: status}
		requireNoError(t, tx.Create(&hidden).Error)
		for _, value := range []int{1, 0} {
			requireErrorIs(t, s.Vote(voter.ID, hidden.ID, value), ErrNotAllowed)
		}
		assertVoteState(t, tx, author, hidden, 0, 0, 0, 0, 0, 0, 0)
	}
	locked := testutil.City(t, tx, "locked")
	ln := testutil.Neighborhood(t, tx, locked)
	lockedContent := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: ln.ID, Title: "locked", Body: "body", Status: models.ContentStatusVisible}
	requireNoError(t, tx.Create(&lockedContent).Error)
	for _, value := range []int{1, -1, 0} {
		requireErrorIs(t, s.Vote(voter.ID, lockedContent.ID, value), ErrNotAllowed)
	}
	assertVoteState(t, tx, author, lockedContent, 0, 0, 0, 0, 0, 0, 0)
	postKarma := 0
	for _, kind := range []string{models.ContentKindReview, models.ContentKindTip, models.ContentKindPhoto, models.ContentKindNote} {
		other := models.Content{Kind: kind, AuthorID: author.ID, NeighborhoodID: c.NeighborhoodID, Title: "other", Body: "body", URL: "https://example.test/p", Status: models.ContentStatusVisible}
		if kind == models.ContentKindNote || kind == models.ContentKindPhoto {
			other.Title, other.Body = "", ""
		}
		requireNoError(t, tx.Create(&other).Error)
		requireNoError(t, s.Vote(voter.ID, other.ID, 1))
		postKarma++
		assertVoteState(t, tx, author, other, 1, 0, 1, postKarma, 0, 1, voter.ID)
	}
}

func TestVote_Concurrent(t *testing.T) {
	db := testutil.NewDB(t)
	author := testutil.User(t, db)
	city := testutil.City(t, db, "open")
	n := testutil.Neighborhood(t, db, city)
	c := models.Content{Kind: models.ContentKindPost, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "concurrent", Body: "body", Status: models.ContentStatusVisible}
	requireNoError(t, db.Create(&c).Error)
	voters := make([]models.User, 20)
	for i := range voters {
		voters[i] = testutil.User(t, db)
	}
	s := New(db)
	start := make(chan struct{})
	errs := make(chan error, len(voters))
	var wg sync.WaitGroup
	for _, voter := range voters {
		wg.Add(1)
		go func(id uint) { defer wg.Done(); <-start; errs <- s.Vote(id, c.ID, 1) }(voter.ID)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		requireNoError(t, err)
	}
	var got models.Content
	requireNoError(t, db.First(&got, c.ID).Error)
	var user models.User
	requireNoError(t, db.First(&user, author.ID).Error)
	if got.Upvotes != 20 || got.Downvotes != 0 || got.Score != 20 || user.PostKarma != 20 || user.CommentKarma != 0 {
		t.Fatalf("concurrent state content=%+v user karma=(%d,%d)", got, user.PostKarma, user.CommentKarma)
	}
	var count int64
	requireNoError(t, db.Model(&models.ContentVote{}).Where("content_id = ?", c.ID).Count(&count).Error)
	if count != 20 {
		t.Fatalf("vote rows=%d, want 20", count)
	}
}
