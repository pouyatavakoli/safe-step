package models_test

import (
	"errors"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func TestSafetyValues_OnePerDimension(t *testing.T) {
	db := testutil.NewDB(t)
	user, neighborhood, _ := contentTestPlace(t, db, "safety-duplicate")
	content := &models.Content{Kind: models.ContentKindNote, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, Body: "safety note"}
	mustCreate(t, db, content)
	dimension := &models.SafetyDimension{Key: "lighting", Label: "Lighting", IsRequired: true, IsActive: true}
	mustCreate(t, db, dimension)
	option := &models.SafetyOption{DimensionID: dimension.ID, Key: "bright", Label: "Bright", IsActive: true}
	mustCreate(t, db, option)
	value := &models.SafetyNoteValue{ContentID: content.ID, DimensionID: dimension.ID, OptionID: option.ID}
	mustCreate(t, db, value)
	duplicate := &models.SafetyNoteValue{ContentID: content.ID, DimensionID: dimension.ID, OptionID: option.ID}
	if err := db.Create(duplicate).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate safety dimension value error, got %v", err)
	}
}

func TestSafetyValues_OptionMatchesDimension(t *testing.T) {
	db := testutil.NewDB(t)
	user, neighborhood, _ := contentTestPlace(t, db, "safety-option-dimension")
	content := &models.Content{Kind: models.ContentKindNote, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, Body: "safety note"}
	mustCreate(t, db, content)
	dimensionA := &models.SafetyDimension{Key: "lighting", Label: "Lighting", IsRequired: true, IsActive: true}
	dimensionB := &models.SafetyDimension{Key: "crowds", Label: "Crowds", IsRequired: false, IsActive: true}
	mustCreate(t, db, dimensionA)
	mustCreate(t, db, dimensionB)
	option := &models.SafetyOption{DimensionID: dimensionB.ID, Key: "busy", Label: "Busy", IsActive: true}
	mustCreate(t, db, option)
	value := &models.SafetyNoteValue{ContentID: content.ID, DimensionID: dimensionA.ID, OptionID: option.ID}
	if err := db.Create(value).Error; !errors.Is(err, gorm.ErrForeignKeyViolated) {
		t.Fatalf("expected option/dimension foreign key error, got %v", err)
	}
}
