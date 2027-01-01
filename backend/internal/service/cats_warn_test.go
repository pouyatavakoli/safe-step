package service

import (
	"sync"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func TestWarnLeavingCats_Once(t *testing.T) {
	db := testutil.NewDB(t)
	svc := New(db)
	now := time.Now().UTC().Truncate(time.Second)
	svc.Now = func() time.Time { return now }
	owner := testutil.User(t, db)
	city := testutil.City(t, db, "open")
	area := testutil.Neighborhood(t, db, city)
	if err := db.Model(&city).Updates(map[string]any{"name": "Ashford", "slug": "ashford"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&area).Updates(map[string]any{"name": "Market", "slug": "market"}).Error; err != nil {
		t.Fatal(err)
	}
	ends := now.Add(2 * 24 * time.Hour)
	hiddenReason := "needs review"
	cat := models.Cat{
		OwnerID: owner.ID, Breed: "lion", Name: "Milo", NeighborhoodID: area.ID,
		Activity: "walk", EndsAt: &ends, HiddenReason: &hiddenReason,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := db.Create(&cat).Error; err != nil {
		t.Fatal(err)
	}
	otherEnd := now.Add(24 * time.Hour)
	warned := models.Cat{
		OwnerID: owner.ID, Breed: "lion", Name: "Already Told", NeighborhoodID: area.ID,
		Activity: "sleep", EndsAt: &otherEnd, Warned: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := db.Create(&warned).Error; err != nil {
		t.Fatal(err)
	}

	warnConcurrently := func() {
		t.Helper()
		const callers = 8
		var wg sync.WaitGroup
		errs := make(chan error, callers)
		for i := 0; i < callers; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); errs <- svc.WarnLeavingCats() }()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Errorf("WarnLeavingCats(): %v", err)
			}
		}
	}

	warnConcurrently()
	assertLeavingNotice := func(want int64) {
		t.Helper()
		var rows []models.Notification
		if err := db.Where("user_id = ? AND kind = ?", owner.ID, "cat_leaving").Order("id").Find(&rows).Error; err != nil {
			t.Fatal(err)
		}
		if int64(len(rows)) != want {
			t.Fatalf("cat_leaving notifications = %d, want %d", len(rows), want)
		}
		if len(rows) == 0 {
			return
		}
		last := rows[len(rows)-1]
		if last.Text != "Milo" {
			t.Fatalf("notification text = %q, want cat name Milo", last.Text)
		}
		if last.NeighborhoodID == nil || *last.NeighborhoodID != area.ID {
			t.Fatalf("notification neighborhood = %v, want %d", last.NeighborhoodID, area.ID)
		}
	}
	assertLeavingNotice(1)

	// A paid extension starts another stay window for warning purposes.
	days := 7
	donation := models.Donation{UserID: owner.ID, Kind: "extend", Status: "pending", Amount: 80000, Days: &days, CatID: &cat.ID, CreatedAt: now}
	if err := db.Create(&donation).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.FinishPayment(donation.ID, "paid"); err != nil {
		t.Fatalf("FinishPayment: %v", err)
	}
	var refreshed models.Cat
	if err := db.First(&refreshed, cat.ID).Error; err != nil {
		t.Fatal(err)
	}
	if refreshed.Warned {
		t.Fatal("paid extension did not reset warned")
	}
	now = now.Add(6 * 24 * time.Hour)
	warnConcurrently()
	assertLeavingNotice(2)
}

// Two servers warn many owners at the same moment. Nobody waits for the other
// in a circle, and everybody hears about each of their cats once.
func TestWarnLeavingCats_ManyOwners(t *testing.T) {
	db := testutil.NewDB(t)
	svc := New(db)
	now := time.Now().UTC().Truncate(time.Second)
	svc.Now = func() time.Time { return now }
	area := testutil.Neighborhood(t, db, testutil.City(t, db, "open"))
	ends := now.Add(24 * time.Hour)
	owners := make([]models.User, 6)
	for i := range owners {
		owners[i] = testutil.User(t, db)
	}
	// The cats are not in the order of their owners.
	for round := range 2 {
		for i := range owners {
			owner := owners[(i*5+round*3)%len(owners)]
			cat := models.Cat{
				OwnerID: owner.ID, Breed: "lion", Name: "Milo", NeighborhoodID: area.ID, Activity: "walk",
				EndsAt: &ends, CreatedAt: now, UpdatedAt: now,
			}
			if err := db.Create(&cat).Error; err != nil {
				t.Fatal(err)
			}
		}
	}

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if err := svc.WarnLeavingCats(); err != nil {
				t.Errorf("WarnLeavingCats(): %v", err)
			}
		})
	}
	wg.Wait()

	for _, owner := range owners {
		var count int64
		if err := db.Model(&models.Notification{}).Where("user_id = ? AND kind = ?", owner.ID, "cat_leaving").Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 2 {
			t.Errorf("owner %d got %d warnings; want 2", owner.ID, count)
		}
	}
}
