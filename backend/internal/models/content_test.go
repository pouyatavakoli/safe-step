package models_test

import (
	"errors"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func contentTestPlace(t *testing.T, db *gorm.DB, suffix string) (*models.User, *models.Neighborhood, *models.Neighborhood) {
	t.Helper()
	user := newTestUser("content-" + suffix + "@example.test")
	mustCreate(t, db, user)
	city := &models.City{Name: "Content City " + suffix, Slug: "content-city-" + suffix}
	mustCreate(t, db, city)
	first := &models.Neighborhood{CityID: city.ID, Name: "First " + suffix, Slug: "first-" + suffix, Description: "Test neighborhood"}
	second := &models.Neighborhood{CityID: city.ID, Name: "Second " + suffix, Slug: "second-" + suffix, Description: "Test neighborhood"}
	mustCreate(t, db, first)
	mustCreate(t, db, second)
	return user, first, second
}

func TestContents_CommentNeedsParent(t *testing.T) {
	db := testutil.NewDB(t)
	user, neighborhood, _ := contentTestPlace(t, db, "comment-parent")
	parent := &models.Content{Kind: models.ContentKindReview, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, Title: "Parent", Body: "body"}
	mustCreate(t, db, parent)
	root := parent.ID
	for _, tc := range []struct {
		name         string
		parent, root *uint
	}{{"no-parent", nil, &root}, {"no-root", &parent.ID, nil}, {"neither", nil, nil}} {
		t.Run(tc.name, func(t *testing.T) {
			c := &models.Content{Kind: models.ContentKindComment, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, ParentID: tc.parent, RootID: tc.root, Body: "comment"}
			if err := db.Create(c).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
				t.Fatalf("expected comment parent/root check error, got %v", err)
			}
		})
	}
	valid := &models.Content{Kind: models.ContentKindComment, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, ParentID: &parent.ID, RootID: &root, Body: "valid comment"}
	mustCreate(t, db, valid)
	for _, flags := range []struct {
		name string
		p, r bool
	}{{"parent", true, false}, {"root", false, true}, {"both", true, true}} {
		t.Run("review/"+flags.name, func(t *testing.T) {
			c := &models.Content{Kind: models.ContentKindReview, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, Body: "non-comment"}
			if flags.p {
				c.ParentID = &parent.ID
			}
			if flags.r {
				c.RootID = &root
			}
			if err := db.Create(c).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
				t.Fatalf("expected non-comment parent/root check error, got %v", err)
			}
		})
	}
}

func TestContents_OldKindsAreGone(t *testing.T) {
	db := testutil.NewDB(t)
	user, neighborhood, _ := contentTestPlace(t, db, "old-kinds")
	for _, kind := range []string{"post", "tip", "note", "photo", ""} {
		c := &models.Content{Kind: kind, AuthorID: user.ID, NeighborhoodID: neighborhood.ID}
		if err := db.Create(c).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
			t.Errorf("kind %q: expected check error, got %v", kind, err)
		}
	}
}

func TestContents_ParentSameNeighbourhood(t *testing.T) {
	db := testutil.NewDB(t)
	user, n1, n2 := contentTestPlace(t, db, "same-neighborhood")
	p1 := &models.Content{Kind: models.ContentKindReview, AuthorID: user.ID, NeighborhoodID: n1.ID, Body: "first root"}
	p2 := &models.Content{Kind: models.ContentKindReview, AuthorID: user.ID, NeighborhoodID: n2.ID, Body: "other root"}
	mustCreate(t, db, p1)
	mustCreate(t, db, p2)
	root1, root2 := p1.ID, p2.ID
	controls := []*models.Content{{Kind: models.ContentKindComment, AuthorID: user.ID, NeighborhoodID: n1.ID, ParentID: &p1.ID, RootID: &root1, Body: "same"}}
	for _, c := range controls {
		mustCreate(t, db, c)
	}
	for _, c := range []*models.Content{
		{Kind: models.ContentKindComment, AuthorID: user.ID, NeighborhoodID: n1.ID, ParentID: &p2.ID, RootID: &root2, Body: "parent elsewhere"},
		{Kind: models.ContentKindComment, AuthorID: user.ID, NeighborhoodID: n1.ID, ParentID: &p1.ID, RootID: &root2, Body: "root elsewhere"},
	} {
		if err := db.Create(c).Error; !errors.Is(err, gorm.ErrForeignKeyViolated) {
			t.Fatalf("expected composite neighborhood foreign key error, got %v", err)
		}
	}
}

func TestVotes_ValueCheck(t *testing.T) {
	for _, value := range []int{-1, 0, 1, 2} {
		t.Run(string(rune('0'+value)), func(t *testing.T) {
			db := testutil.NewDB(t)
			user, neighborhood, _ := contentTestPlace(t, db, "vote"+string(rune('0'+value)))
			content := &models.Content{Kind: models.ContentKindReview, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, Body: "vote target"}
			mustCreate(t, db, content)
			vote := &models.ContentVote{UserID: user.ID, ContentID: content.ID, Value: value}
			err := db.Create(vote).Error
			if value == 0 || value == 2 {
				if !errors.Is(err, gorm.ErrCheckConstraintViolated) {
					t.Fatalf("expected vote check error, got %v", err)
				}
			} else if err != nil {
				t.Fatalf("valid vote %d failed: %v", value, err)
			}
		})
	}
}
