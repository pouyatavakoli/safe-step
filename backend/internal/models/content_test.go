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

func validRating(userID, neighborhoodID uint) *models.Rating {
	return &models.Rating{UserID: userID, NeighborhoodID: neighborhoodID, Overall: 3, DaySafety: 3, NightSafety: 3, TheftRisk: 3, SoloComfort: 3, Familiarity: 2}
}

func TestRatings_Range(t *testing.T) {
	fields := []struct {
		name string
		set  func(*models.Rating, int)
	}{{"Overall", func(r *models.Rating, v int) { r.Overall = v }}, {"DaySafety", func(r *models.Rating, v int) { r.DaySafety = v }}, {"NightSafety", func(r *models.Rating, v int) { r.NightSafety = v }}, {"TheftRisk", func(r *models.Rating, v int) { r.TheftRisk = v }}, {"SoloComfort", func(r *models.Rating, v int) { r.SoloComfort = v }}}
	for _, field := range fields {
		for _, value := range []int{0, 6} {
			t.Run(field.name+"/"+string(rune('0'+value)), func(t *testing.T) {
				db := testutil.NewDB(t)
				user, neighborhood, _ := contentTestPlace(t, db, field.name+string(rune('0'+value)))
				rating := validRating(user.ID, neighborhood.ID)
				field.set(rating, value)
				err := db.Create(rating).Error
				if !errors.Is(err, gorm.ErrCheckConstraintViolated) {
					t.Fatalf("expected rating range check error, got %v", err)
				}
			})
		}
	}
}

func TestRatings_Familiarity(t *testing.T) {
	for _, value := range []int{0, 4} {
		t.Run(string(rune('0'+value)), func(t *testing.T) {
			db := testutil.NewDB(t)
			user, neighborhood, _ := contentTestPlace(t, db, "familiarity"+string(rune('0'+value)))
			rating := validRating(user.ID, neighborhood.ID)
			rating.Familiarity = value
			if err := db.Create(rating).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
				t.Fatalf("expected familiarity check error, got %v", err)
			}
		})
	}
}

func TestRatings_OnePerUserAndNeighbourhood(t *testing.T) {
	db := testutil.NewDB(t)
	user, neighborhood, _ := contentTestPlace(t, db, "duplicate-rating")
	mustCreate(t, db, validRating(user.ID, neighborhood.ID))
	if err := db.Create(validRating(user.ID, neighborhood.ID)).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate rating error, got %v", err)
	}
}

func TestContents_CommentNeedsParent(t *testing.T) {
	db := testutil.NewDB(t)
	user, neighborhood, _ := contentTestPlace(t, db, "comment-parent")
	parent := &models.Content{Kind: models.ContentKindPost, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, Title: "Parent", Body: "body"}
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
	for i, kind := range []string{models.ContentKindPost, models.ContentKindReview, models.ContentKindTip, models.ContentKindNote, models.ContentKindPhoto} {
		for _, flags := range []struct {
			name string
			p, r bool
		}{{"parent", true, false}, {"root", false, true}, {"both", true, true}} {
			t.Run(kind+"/"+flags.name, func(t *testing.T) {
				c := &models.Content{Kind: kind, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, Body: "non-comment"}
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
		_ = i
	}
}

func TestContents_ParentSameNeighbourhood(t *testing.T) {
	db := testutil.NewDB(t)
	user, n1, n2 := contentTestPlace(t, db, "same-neighborhood")
	p1 := &models.Content{Kind: models.ContentKindPost, AuthorID: user.ID, NeighborhoodID: n1.ID, Body: "first root"}
	p2 := &models.Content{Kind: models.ContentKindPost, AuthorID: user.ID, NeighborhoodID: n2.ID, Body: "other root"}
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
			content := &models.Content{Kind: models.ContentKindPost, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, Body: "vote target"}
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
