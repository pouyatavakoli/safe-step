package models_test

import (
	"errors"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func TestCities_StatusCheck(t *testing.T) {
	db := testutil.NewDB(t)

	city := &models.City{
		Name:   "Invalid Status City",
		Slug:   "invalid-status-city",
		Status: "closed",
	}
	err := db.Create(city).Error
	if err == nil {
		t.Fatal("expected invalid city status to be rejected, got nil error")
	}
	if !errors.Is(err, gorm.ErrCheckConstraintViolated) {
		t.Fatalf("expected check constraint error, got %v", err)
	}
}

func TestNeighborhoods_NameUniquePerCity(t *testing.T) {
	db := testutil.NewDB(t)

	cityA := &models.City{Name: "Alpha City", Slug: "alpha-city"}
	cityB := &models.City{Name: "Beta City", Slug: "beta-city"}
	mustCreate(t, db, cityA)
	mustCreate(t, db, cityB)

	mustCreate(t, db, &models.Neighborhood{
		CityID:      cityA.ID,
		Name:        "Old Town",
		Slug:        "old-town",
		Description: "Historic center",
	})

	duplicate := &models.Neighborhood{
		CityID:      cityA.ID,
		Name:        "Old Town",
		Slug:        "old-town-second",
		Description: "Duplicate name in the same city",
	}
	err := db.Create(duplicate).Error
	if err == nil {
		t.Fatal("expected duplicate neighborhood name in the same city to fail, got nil error")
	}
	if !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate key error, got %v", err)
	}

	mustCreate(t, db, &models.Neighborhood{
		CityID:      cityB.ID,
		Name:        "Old Town",
		Slug:        "old-town",
		Description: "Same name in another city",
	})
}

func TestNeighborhoods_RequireCity(t *testing.T) {
	db := testutil.NewDB(t)

	neighborhood := &models.Neighborhood{
		CityID:      999999999,
		Name:        "Nowhere",
		Slug:        "nowhere",
		Description: "References a missing city",
	}
	err := db.Create(neighborhood).Error
	if err == nil {
		t.Fatal("expected neighborhood with missing city to fail, got nil error")
	}
	if !errors.Is(err, gorm.ErrForeignKeyViolated) {
		t.Fatalf("expected foreign key error, got %v", err)
	}
}
