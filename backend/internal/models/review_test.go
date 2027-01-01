package models_test

import (
	"errors"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

// reviewTestRow creates a review and the default aspects.
func reviewTestRow(t *testing.T, db *gorm.DB) (models.Content, []models.Aspect) {
	t.Helper()
	user, neighborhood, _ := contentTestPlace(t, db, "review")
	review := models.Content{Kind: models.ContentKindReview, AuthorID: user.ID, NeighborhoodID: neighborhood.ID}
	mustCreate(t, db, &review)
	aspects := models.DefaultAspects()
	mustCreate(t, db, &aspects)
	return review, aspects
}

func TestAspects_KeyUnique(t *testing.T) {
	db := testutil.NewDB(t)
	reviewTestRow(t, db)
	if err := db.Create(&models.Aspect{Key: "night", Label: "Another"}).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate key error, got %v", err)
	}
}

func TestReviewAspects_StarsRange(t *testing.T) {
	db := testutil.NewDB(t)
	review, aspects := reviewTestRow(t, db)
	for i, stars := range []int{1, 5} {
		mustCreate(t, db, &models.ReviewAspect{ContentID: review.ID, AspectID: aspects[i].ID, Stars: stars})
	}
	for _, stars := range []int{0, 6, -1} {
		err := db.Create(&models.ReviewAspect{ContentID: review.ID, AspectID: aspects[2].ID, Stars: stars}).Error
		if !errors.Is(err, gorm.ErrCheckConstraintViolated) {
			t.Errorf("%d stars: expected check error, got %v", stars, err)
		}
	}
}

func TestReviewAspects_OnePerAspect(t *testing.T) {
	db := testutil.NewDB(t)
	review, aspects := reviewTestRow(t, db)
	mustCreate(t, db, &models.ReviewAspect{ContentID: review.ID, AspectID: aspects[0].ID, Stars: 4})
	err := db.Create(&models.ReviewAspect{ContentID: review.ID, AspectID: aspects[0].ID, Stars: 2}).Error
	if !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate key error, got %v", err)
	}
	// An aspect that a review uses must stay readable.
	if err := db.Delete(&aspects[0]).Error; err == nil {
		t.Fatal("an aspect that a review rates was deleted")
	}
}

func TestImages_OneSource(t *testing.T) {
	db := testutil.NewDB(t)
	review, _ := reviewTestRow(t, db)
	image := func(data []byte, url string) *models.Image {
		return &models.Image{UploaderID: review.AuthorID, ContentID: &review.ID, Data: data, URL: url}
	}
	mustCreate(t, db, image([]byte("x"), ""))
	mustCreate(t, db, image(nil, "https://example.test/a.jpg"))
	for name, bad := range map[string]*models.Image{"none": image(nil, ""), "both": image([]byte("x"), "https://example.test/a.jpg")} {
		if err := db.Create(bad).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
			t.Errorf("%s: expected check error, got %v", name, err)
		}
	}
}
