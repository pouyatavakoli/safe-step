package models_test

import (
	"errors"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func TestCat_Checks(t *testing.T) {
	db := testutil.NewDB(t)
	owner := newTestUser("cat-owner@example.test")
	mustCreate(t, db, owner)
	city := &models.City{Name: "Cat City", Slug: "cat-city", Status: "open"}
	mustCreate(t, db, city)
	neighborhood := &models.Neighborhood{CityID: city.ID, Name: "Cat District", Slug: "cat-district", Description: "Test area"}
	mustCreate(t, db, neighborhood)

	base := func() models.Cat {
		return models.Cat{OwnerID: owner.ID, Breed: "lotus", Name: "Mochi", NeighborhoodID: neighborhood.ID, Activity: "sleep"}
	}
	unknownBreed := base()
	unknownBreed.Breed = "unicorn"
	if err := db.Create(&unknownBreed).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
		t.Fatalf("unknown breed error = %v; want check constraint violation", err)
	}
	unknownActivity := base()
	unknownActivity.Activity = "dance"
	if err := db.Create(&unknownActivity).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
		t.Fatalf("unknown activity error = %v; want check constraint violation", err)
	}
	valid := base()
	if err := db.Create(&valid).Error; err != nil {
		t.Fatalf("insert valid cat: %v", err)
	}
	if valid.ID == 0 {
		t.Fatal("valid cat did not receive an ID")
	}
}

func TestDonation_Checks(t *testing.T) {
	db := testutil.NewDB(t)
	user := newTestUser("donor@example.test")
	mustCreate(t, db, user)
	city := &models.City{Name: "Donation City", Slug: "donation-city", Status: "open"}
	mustCreate(t, db, city)
	neighborhood := &models.Neighborhood{CityID: city.ID, Name: "Donation District", Slug: "donation-district", Description: "Test area"}
	mustCreate(t, db, neighborhood)
	cat := &models.Cat{OwnerID: user.ID, Breed: "lotus", Name: "Mochi", NeighborhoodID: neighborhood.ID, Activity: "sleep"}
	mustCreate(t, db, cat)

	days := 7
	deletedAt := time.Now().UTC()
	admin := newTestUser("donation-admin@example.test")
	mustCreate(t, db, admin)
	reason := "policy violation"
	base := func(kind, status string, amount int64) models.Donation {
		return models.Donation{UserID: user.ID, Kind: kind, Status: status, Amount: amount}
	}
	invalid := []struct {
		name string
		row  models.Donation
	}{
		{"kind", base("subscription", "pending", 20000)},
		{"status", base("gift", "refunded", 20000)},
		{"zero amount", base("gift", "pending", 0)},
		{"negative amount", base("gift", "pending", -1)},
		{"gift with days", func() models.Donation { d := base("gift", "pending", 20000); d.Days = &days; return d }()},
		{"gift with cat", func() models.Donation { d := base("gift", "pending", 20000); d.CatID = &cat.ID; return d }()},
		{"cat without days", base("cat", "pending", 60000)},
		{"extend with wrong days", func() models.Donation {
			d := base("extend", "pending", 60000)
			wrong := 14
			d.Days = &wrong
			d.CatID = &cat.ID
			return d
		}()},
		{"delete only timestamp", func() models.Donation { d := base("gift", "pending", 20000); d.DeletedAt = &deletedAt; return d }()},
		{"delete only actor", func() models.Donation { d := base("gift", "pending", 20000); d.DeletedByID = &admin.ID; return d }()},
		{"delete only reason", func() models.Donation { d := base("gift", "pending", 20000); d.DeleteReason = &reason; return d }()},
		{"delete partially filled", func() models.Donation {
			d := base("gift", "pending", 20000)
			d.DeletedAt, d.DeletedByID = &deletedAt, &admin.ID
			return d
		}()},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if err := db.Create(&tc.row).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
				t.Fatalf("invalid donation error = %v; want check constraint violation", err)
			}
		})
	}

	valid := []models.Donation{
		base("gift", "pending", 20000),
		func() models.Donation { d := base("cat", "paid", 60000); d.Days = &days; d.CatID = &cat.ID; return d }(),
		func() models.Donation {
			d := base("extend", "pending", 60000)
			d.Days = &days
			d.CatID = &cat.ID
			return d
		}(),
	}
	for i := range valid {
		if err := db.Create(&valid[i]).Error; err != nil {
			t.Fatalf("insert valid %s donation: %v", valid[i].Kind, err)
		}
		if valid[i].ID == 0 {
			t.Errorf("valid %s donation did not receive an ID", valid[i].Kind)
		}
	}
}

func TestReport_OneThing(t *testing.T) {
	db := testutil.NewDB(t)
	reporter, target := newTestUser("cat-reporter@example.test"), newTestUser("cat-target@example.test")
	mustCreate(t, db, reporter)
	mustCreate(t, db, target)
	city := &models.City{Name: "Report Cat City", Slug: "report-cat-city", Status: "open"}
	mustCreate(t, db, city)
	neighborhood := &models.Neighborhood{CityID: city.ID, Name: "Report Cat District", Slug: "report-cat-district", Description: "Test area"}
	mustCreate(t, db, neighborhood)
	cat := &models.Cat{OwnerID: target.ID, Breed: "lion", Name: "Pip", NeighborhoodID: neighborhood.ID, Activity: "walk"}
	mustCreate(t, db, cat)
	content := &models.Content{Kind: models.ContentKindReview, AuthorID: target.ID, NeighborhoodID: neighborhood.ID, Body: "Reported post"}
	mustCreate(t, db, content)

	base := func() models.Report {
		return models.Report{ReporterID: reporter.ID, Reason: "spam", Details: "test report", Status: "open", CreatedAt: time.Now().UTC()}
	}
	for _, tc := range []struct {
		name string
		fill func(*models.Report)
	}{
		{"zero targets", func(*models.Report) {}},
		{"two targets", func(r *models.Report) { r.ContentID, r.CatID = &content.ID, &cat.ID }},
		{"three targets", func(r *models.Report) { r.ContentID, r.TargetUserID, r.CatID = &content.ID, &target.ID, &cat.ID }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := base()
			tc.fill(&report)
			if err := db.Create(&report).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
				t.Fatalf("report insert error = %v; want check constraint violation", err)
			}
		})
	}

	catReport := base()
	catReport.CatID = &cat.ID
	if err := db.Create(&catReport).Error; err != nil {
		t.Fatalf("insert cat-only report: %v", err)
	}
	if err := db.Delete(&cat).Error; err != nil {
		t.Fatalf("delete reported cat: %v", err)
	}
	var reports int64
	if err := db.Model(&models.Report{}).Where("id = ?", catReport.ID).Count(&reports).Error; err != nil {
		t.Fatal(err)
	}
	if reports != 0 {
		t.Fatalf("cat report rows after cat deletion = %d; want 0", reports)
	}
}
