package service

import (
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func TestSeed_CatPrices(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, err := s.Seed("cat-price-owner@example.test", "OwnerSeedPassword123!")
	requireNoError(t, err)
	want := map[string]int64{
		"lotus": 60000, "lion": 80000, "griffin": 90000, "immortal": 80000,
		"scribe": 50000, "ibex": 70000, "courier": 50000, "gardener": 60000,
	}
	var prices []models.CatPrice
	requireNoError(t, tx.Order("breed").Find(&prices).Error)
	assertCatPrices(t, prices, want)

	changed := models.CatPrice{Breed: "lotus", WeeklyPrice: 123456}
	requireNoError(t, tx.Save(&changed).Error)
	_, err = s.Seed("cat-price-owner@example.test", "OwnerSeedPassword123!")
	requireNoError(t, err)
	var after []models.CatPrice
	requireNoError(t, tx.Order("breed").Find(&after).Error)
	want["lotus"] = changed.WeeklyPrice
	assertCatPrices(t, after, want)
	var cats, donations int64
	requireNoError(t, tx.Model(&models.Cat{}).Count(&cats).Error)
	requireNoError(t, tx.Model(&models.Donation{}).Count(&donations).Error)
	if cats != 0 || donations != 0 {
		t.Fatalf("seed created cats or donations: cats=%d donations=%d", cats, donations)
	}
}

func assertCatPrices(t *testing.T, got []models.CatPrice, want map[string]int64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("cat price count = %d; want %d: %+v", len(got), len(want), got)
	}
	seen := make(map[string]bool, len(got))
	for _, price := range got {
		wantPrice, known := want[price.Breed]
		if !known || wantPrice != price.WeeklyPrice {
			t.Errorf("price %s = %d; want %d", price.Breed, price.WeeklyPrice, want[price.Breed])
		}
		seen[price.Breed] = true
	}
	for breed := range want {
		if !seen[breed] {
			t.Errorf("missing cat price: %s", breed)
		}
	}
}

func TestDeleteAccount_TakesCats(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user, err := s.Register("cat-account-owner@example.test", "AccountPassword123!", "Cat Owner")
	requireNoError(t, err)
	admin := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	cat := models.Cat{OwnerID: user.ID, Breed: "courier", Name: "Pip", NeighborhoodID: neighborhood.ID, Activity: "walk"}
	requireNoError(t, tx.Create(&cat).Error)
	event := models.CatEvent{CatID: cat.ID, What: "changed", ByID: admin.ID, Text: "Name updated"}
	requireNoError(t, tx.Create(&event).Error)
	days := 7
	donation := models.Donation{UserID: user.ID, Kind: "cat", Status: "paid", Amount: 50000, Days: &days, CatID: &cat.ID}
	requireNoError(t, tx.Create(&donation).Error)

	requireNoError(t, s.DeleteAccount(user.ID, "AccountPassword123!"))
	var cats, events int64
	requireNoError(t, tx.Model(&models.Cat{}).Where("id = ?", cat.ID).Count(&cats).Error)
	requireNoError(t, tx.Model(&models.CatEvent{}).Where("id = ?", event.ID).Count(&events).Error)
	if cats != 0 || events != 0 {
		t.Fatalf("account deletion left cat/history rows: cats=%d events=%d", cats, events)
	}
	var stored models.Donation
	requireNoError(t, tx.First(&stored, donation.ID).Error)
	if stored.CatID != nil {
		t.Fatalf("donation cat_id = %v; want NULL", stored.CatID)
	}
}
