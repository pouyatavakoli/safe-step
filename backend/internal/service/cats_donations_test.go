package service

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

var catTestWeeklyPrices = map[string]int64{
	"lotus": 60000, "lion": 80000, "griffin": 90000, "immortal": 80000,
	"scribe": 50000, "ibex": 70000, "courier": 50000, "gardener": 60000,
}

var catTestPriceOrder = []string{
	"lotus", "lion", "griffin", "immortal", "scribe", "ibex", "courier", "gardener",
}

func seedCatTestPrices(t *testing.T, tx *gorm.DB) {
	t.Helper()
	for _, breed := range catTestPriceOrder {
		requireNoError(t, tx.Create(&models.CatPrice{
			Breed:       breed,
			WeeklyPrice: catTestWeeklyPrices[breed],
		}).Error)
	}
}

func catTestInt(value int) *int {
	return &value
}

func catTestTime(value time.Time) *time.Time {
	return &value
}

func catTestString(value string) *string {
	return &value
}

func createTestCat(t *testing.T, tx *gorm.DB, cat models.Cat) models.Cat {
	t.Helper()
	if cat.Breed == "" {
		cat.Breed = "lion"
	}
	if cat.Name == "" {
		cat.Name = "Milo"
	}
	if cat.Activity == "" {
		cat.Activity = "walk"
	}
	if cat.CreatedAt.IsZero() {
		cat.CreatedAt = testNow
	}
	if cat.UpdatedAt.IsZero() {
		cat.UpdatedAt = testNow
	}
	requireNoError(t, tx.Create(&cat).Error)
	return cat
}

func createTestDonation(t *testing.T, tx *gorm.DB, donation models.Donation) models.Donation {
	t.Helper()
	if donation.Kind == "" {
		donation.Kind = "gift"
	}
	if donation.Status == "" {
		donation.Status = "pending"
	}
	if donation.Amount == 0 {
		donation.Amount = 20000
	}
	if donation.CreatedAt.IsZero() {
		donation.CreatedAt = testNow
	}
	requireNoError(t, tx.Create(&donation).Error)
	return donation
}

func catTestRequest(citySlug, neighborhoodSlug string) StartDonationRequest {
	return StartDonationRequest{
		Kind:             "cat",
		Breed:            "lion",
		Name:             "Milo",
		CitySlug:         citySlug,
		NeighborhoodSlug: neighborhoodSlug,
		Activity:         "walk",
		Days:             7,
	}
}

func TestCatShop_FreePlaces(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	seedCatTestPrices(t, tx)

	owner := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")
	placeA := testutil.Neighborhood(t, tx, city)
	placeB := testutil.Neighborhood(t, tx, city)
	placeC := testutil.Neighborhood(t, tx, city)
	lockedPlace := testutil.Neighborhood(t, tx, city)
	requireNoError(t, tx.Model(&models.Neighborhood{}).
		Where("id = ?", lockedPlace.ID).Update("status", "locked").Error)
	lockedCity := testutil.City(t, tx, "locked")
	lockedCityPlace := testutil.Neighborhood(t, tx, lockedCity)

	liveEnd := testNow.Add(48 * time.Hour)
	expiredEnd := testNow.Add(-time.Hour)

	// Place A: two living cats (one hidden) and one held pending cat.
	createTestCat(t, tx, models.Cat{OwnerID: owner.ID, NeighborhoodID: placeA.ID, EndsAt: catTestTime(liveEnd)})
	createTestCat(t, tx, models.Cat{
		OwnerID: owner.ID, NeighborhoodID: placeA.ID,
		EndsAt: catTestTime(liveEnd), HiddenReason: catTestString("hidden"),
	})
	heldCat := createTestCat(t, tx, models.Cat{OwnerID: owner.ID, NeighborhoodID: placeA.ID, EndsAt: nil})
	createTestDonation(t, tx, models.Donation{
		UserID: owner.ID, Kind: "cat", Status: "pending", Amount: 80000,
		Days: catTestInt(7), CatID: &heldCat.ID, CreatedAt: testNow.Add(-5 * time.Minute),
	})
	createTestCat(t, tx, models.Cat{OwnerID: owner.ID, NeighborhoodID: placeA.ID, EndsAt: catTestTime(expiredEnd)})

	// Place B: expired and old or deleted pending donations take no place.
	createTestCat(t, tx, models.Cat{OwnerID: owner.ID, NeighborhoodID: placeB.ID, EndsAt: catTestTime(expiredEnd)})
	oldPendingCat := createTestCat(t, tx, models.Cat{OwnerID: owner.ID, NeighborhoodID: placeB.ID, EndsAt: nil})
	createTestDonation(t, tx, models.Donation{
		UserID: owner.ID, Kind: "cat", Status: "pending", Amount: 80000,
		Days: catTestInt(7), CatID: &oldPendingCat.ID, CreatedAt: testNow.Add(-15 * time.Minute),
	})
	deletedPendingCat := createTestCat(t, tx, models.Cat{OwnerID: owner.ID, NeighborhoodID: placeB.ID, EndsAt: nil})
	deletedAt := testNow.Add(-time.Minute)
	createTestDonation(t, tx, models.Donation{
		UserID: owner.ID, Kind: "cat", Status: "pending", Amount: 80000,
		Days: catTestInt(7), CatID: &deletedPendingCat.ID, CreatedAt: deletedAt,
		DeletedAt: &deletedAt, DeletedByID: &owner.ID, DeleteReason: catTestString("removed"),
	})
	// The locked and locked-city neighborhoods must not appear in the shop.
	createTestCat(t, tx, models.Cat{OwnerID: owner.ID, NeighborhoodID: lockedPlace.ID, EndsAt: catTestTime(liveEnd)})
	createTestCat(t, tx, models.Cat{OwnerID: owner.ID, NeighborhoodID: lockedCityPlace.ID, EndsAt: catTestTime(liveEnd)})

	// Place C: a living cat and its extension count once.
	extendedCat := createTestCat(t, tx, models.Cat{OwnerID: owner.ID, NeighborhoodID: placeC.ID, EndsAt: catTestTime(liveEnd)})
	createTestDonation(t, tx, models.Donation{
		UserID: owner.ID, Kind: "extend", Status: "pending", Amount: 180000,
		Days: catTestInt(30), CatID: &extendedCat.ID, CreatedAt: testNow.Add(-time.Minute),
	})

	shop, err := s.CatShop()
	requireNoError(t, err)

	if len(shop.Cats) != len(catTestWeeklyPrices) {
		t.Fatalf("shop prices = %d; want %d", len(shop.Cats), len(catTestWeeklyPrices))
	}
	for _, price := range shop.Cats {
		if catTestWeeklyPrices[price.Breed] != price.WeeklyPrice {
			t.Errorf("price %s = %d; want %d", price.Breed, price.WeeklyPrice, catTestWeeklyPrices[price.Breed])
		}
	}
	if len(shop.Stays) != 3 ||
		shop.Stays[0] != (CatStay{Days: 7, WeeksPaid: 1}) ||
		shop.Stays[1] != (CatStay{Days: 30, WeeksPaid: 3}) ||
		shop.Stays[2] != (CatStay{Days: 90, WeeksPaid: 7}) {
		t.Fatalf("unexpected stays: %+v", shop.Stays)
	}
	if shop.MinGift != 20000 || shop.MaxGift != 50000000 {
		t.Fatalf("gift limits = %d..%d; want 20000..50000000", shop.MinGift, shop.MaxGift)
	}

	freeByPlace := make(map[string]int, len(shop.Homes))
	for _, home := range shop.Homes {
		freeByPlace[home.CitySlug+"/"+home.NeighborhoodSlug] = home.Free
	}
	want := map[string]int{
		city.Slug + "/" + placeA.Slug: 0,
		city.Slug + "/" + placeB.Slug: 3,
		city.Slug + "/" + placeC.Slug: 2,
	}
	if len(freeByPlace) != len(want) {
		t.Fatalf("shop homes = %v; want %v", freeByPlace, want)
	}
	for place, free := range want {
		if freeByPlace[place] != free {
			t.Errorf("free places at %s = %d; want %d", place, freeByPlace[place], free)
		}
	}
}

func TestStartDonation_Gift(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)

	for _, test := range []struct {
		amount    int64
		anonymous bool
	}{
		{amount: 20000, anonymous: false},
		{amount: 50000000, anonymous: true},
	} {
		got, err := s.StartDonation(user.ID, StartDonationRequest{
			Kind: "gift", Amount: test.amount, Anonymous: test.anonymous,
		})
		requireNoError(t, err)
		if got.Kind != "gift" || got.Status != "pending" || got.Amount != test.amount ||
			got.Days != nil || got.Cat != nil || got.Anonymous != test.anonymous ||
			!got.CreatedAt.Equal(testNow) || got.PayURL == nil {
			t.Fatalf("unexpected gift donation: %+v", got)
		}
		if *got.PayURL != "/cats/pay/"+itoaTest(got.ID) {
			t.Fatalf("pay_url = %q; want /cats/pay/%d", *got.PayURL, got.ID)
		}
	}

	for _, amount := range []int64{19999, 50000001} {
		_, err := s.StartDonation(user.ID, StartDonationRequest{Kind: "gift", Amount: amount})
		requireErrorIs(t, err, ErrInvalid)
	}

	var count int64
	requireNoError(t, tx.Model(&models.Donation{}).Count(&count).Error)
	if count != 2 {
		t.Fatalf("stored donations = %d; want 2", count)
	}
}

func itoaTest(value uint) string {
	if value == 0 {
		return "0"
	}
	digits := []byte{}
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}

func TestStartDonation_CatPrice(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	seedCatTestPrices(t, tx)
	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")

	cases := []struct {
		days int
		name string
		want string
	}{
		{days: 7, name: "  Cat\u0301’s-1.  ", want: "Cat\u0301’s-1."},
		{days: 30, name: "  گربه\u200c2  ", want: "گربه\u200c2"},
		{days: 90, name: "Milo 3", want: "Milo 3"},
	}
	for _, test := range cases {
		place := testutil.Neighborhood(t, tx, city)
		request := catTestRequest(city.Slug, place.Slug)
		request.Name = test.name
		request.Days = test.days
		request.Amount = 777
		got, err := s.StartDonation(user.ID, request)
		requireNoError(t, err)

		weeks, _ := catStayWeeks(test.days)
		wantAmount := catTestWeeklyPrices["lion"] * int64(weeks)
		if got.Amount != wantAmount {
			t.Fatalf("days %d amount = %d; want %d", test.days, got.Amount, wantAmount)
		}
		if got.Kind != "cat" || got.Status != "pending" || got.Days == nil || *got.Days != test.days ||
			got.Cat == nil || got.PayURL == nil || !got.CreatedAt.Equal(testNow) {
			t.Fatalf("unexpected cat donation: %+v", got)
		}
		if got.Cat.Name != test.want || got.Cat.EndsAt != nil ||
			got.Cat.CitySlug != city.Slug || got.Cat.NeighborhoodSlug != place.Slug ||
			got.Cat.Breed != "lion" || got.Cat.Activity != "walk" {
			t.Fatalf("unexpected donation cat: %+v", got.Cat)
		}
		if got.Cat.Owner == nil || got.Cat.Owner.ID != user.ID || got.Cat.Owner.DisplayName != user.DisplayName {
			t.Fatalf("cat owner = %+v; want user %d", got.Cat.Owner, user.ID)
		}

		var storedCat models.Cat
		requireNoError(t, tx.First(&storedCat, got.Cat.ID).Error)
		if storedCat.Name != test.want || storedCat.EndsAt != nil || storedCat.NeighborhoodID != place.ID {
			t.Fatalf("stored cat = %+v; want name %q with empty ends_at in place %d", storedCat, test.want, place.ID)
		}
		var storedDonation models.Donation
		requireNoError(t, tx.First(&storedDonation, got.ID).Error)
		if storedDonation.Amount != wantAmount || storedDonation.Status != "pending" ||
			storedDonation.Kind != "cat" || storedDonation.CatID == nil || *storedDonation.CatID != storedCat.ID {
			t.Fatalf("stored donation = %+v", storedDonation)
		}
	}
}

func TestStartDonation_CatInvalid(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	seedCatTestPrices(t, tx)
	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")
	place := testutil.Neighborhood(t, tx, city)
	lockedPlace := testutil.Neighborhood(t, tx, city)
	requireNoError(t, tx.Model(&models.Neighborhood{}).
		Where("id = ?", lockedPlace.ID).Update("status", "locked").Error)
	lockedCity := testutil.City(t, tx, "locked")
	lockedCityPlace := testutil.Neighborhood(t, tx, lockedCity)

	cases := []struct {
		name   string
		mutate func(*StartDonationRequest)
		want   error
	}{
		{"invalid kind", func(r *StartDonationRequest) { r.Kind = "other" }, ErrInvalid},
		{"empty name", func(r *StartDonationRequest) { r.Name = "" }, ErrInvalid},
		{"blank name", func(r *StartDonationRequest) { r.Name = "   " }, ErrInvalid},
		{"long name", func(r *StartDonationRequest) { r.Name = strings.Repeat("a", 21) }, ErrInvalid},
		{"underscore name", func(r *StartDonationRequest) { r.Name = "Cat_1" }, ErrInvalid},
		{"slash name", func(r *StartDonationRequest) { r.Name = "Cat/1" }, ErrInvalid},
		{"newline name", func(r *StartDonationRequest) { r.Name = "Cat\n1" }, ErrInvalid},
		{"emoji name", func(r *StartDonationRequest) { r.Name = "🐱" }, ErrInvalid},
		{"empty breed", func(r *StartDonationRequest) { r.Breed = "" }, ErrInvalid},
		{"unknown breed", func(r *StartDonationRequest) { r.Breed = "dragon" }, ErrInvalid},
		{"empty activity", func(r *StartDonationRequest) { r.Activity = "" }, ErrInvalid},
		{"unknown activity", func(r *StartDonationRequest) { r.Activity = "fly" }, ErrInvalid},
		{"zero days", func(r *StartDonationRequest) { r.Days = 0 }, ErrInvalid},
		{"one day", func(r *StartDonationRequest) { r.Days = 1 }, ErrInvalid},
		{"fourteen days", func(r *StartDonationRequest) { r.Days = 14 }, ErrInvalid},
		{"one year", func(r *StartDonationRequest) { r.Days = 365 }, ErrInvalid},
		{"missing city", func(r *StartDonationRequest) { r.CitySlug = "" }, ErrInvalid},
		{"long city", func(r *StartDonationRequest) { r.CitySlug = strings.Repeat("c", 101) }, ErrInvalid},
		{"missing place", func(r *StartDonationRequest) { r.NeighborhoodSlug = "" }, ErrInvalid},
		{"long place", func(r *StartDonationRequest) { r.NeighborhoodSlug = strings.Repeat("n", 101) }, ErrInvalid},
		{"unknown city", func(r *StartDonationRequest) { r.CitySlug = "no-such-city" }, ErrNotFound},
		{"unknown place", func(r *StartDonationRequest) { r.NeighborhoodSlug = "no-such-place" }, ErrNotFound},
		{"locked place", func(r *StartDonationRequest) { r.NeighborhoodSlug = lockedPlace.Slug }, ErrNotFound},
		{"locked city", func(r *StartDonationRequest) {
			r.CitySlug = lockedCity.Slug
			r.NeighborhoodSlug = lockedCityPlace.Slug
		}, ErrNotFound},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			request := catTestRequest(city.Slug, place.Slug)
			test.mutate(&request)
			_, err := s.StartDonation(user.ID, request)
			requireErrorIs(t, err, test.want)
		})
	}

	var cats, donations int64
	requireNoError(t, tx.Model(&models.Cat{}).Count(&cats).Error)
	requireNoError(t, tx.Model(&models.Donation{}).Count(&donations).Error)
	if cats != 0 || donations != 0 {
		t.Fatalf("invalid requests created cats=%d donations=%d", cats, donations)
	}
}

func TestStartDonation_Banned(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	seedCatTestPrices(t, tx)
	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")
	place := testutil.Neighborhood(t, tx, city)
	testutil.Ban(t, tx, user, nil)

	_, err := s.StartDonation(user.ID, StartDonationRequest{Kind: "gift", Amount: 20000})
	requireErrorIs(t, err, ErrNotAllowed)
	_, err = s.StartDonation(user.ID, catTestRequest(city.Slug, place.Slug))
	requireErrorIs(t, err, ErrNotAllowed)
	_, err = s.StartDonation(user.ID, StartDonationRequest{Kind: "extend", CatID: 123, Days: 7})
	requireErrorIs(t, err, ErrNotAllowed)

	var cats, donations int64
	requireNoError(t, tx.Model(&models.Cat{}).Count(&cats).Error)
	requireNoError(t, tx.Model(&models.Donation{}).Count(&donations).Error)
	if cats != 0 || donations != 0 {
		t.Fatalf("banned requests created cats=%d donations=%d", cats, donations)
	}
}

func TestStartDonation_LastPlace(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	seedCatTestPrices(t, db)
	city := testutil.City(t, db, "open")
	place := testutil.Neighborhood(t, db, city)
	owner := testutil.User(t, db)
	firstUser := testutil.User(t, db)
	secondUser := testutil.User(t, db)
	endsAt := testNow.Add(24 * time.Hour)
	createTestCat(t, db, models.Cat{OwnerID: owner.ID, NeighborhoodID: place.ID, Name: "Fill One", EndsAt: catTestTime(endsAt)})
	createTestCat(t, db, models.Cat{OwnerID: owner.ID, NeighborhoodID: place.ID, Name: "Fill Two", EndsAt: catTestTime(endsAt)})

	start := make(chan struct{})
	results := make(chan error, 2)
	run := func(userID uint, name string) {
		<-start
		request := catTestRequest(city.Slug, place.Slug)
		request.Name = name
		_, err := s.StartDonation(userID, request)
		results <- err
	}
	go run(firstUser.ID, "First")
	go run(secondUser.ID, "Second")
	close(start)

	successes, conflicts := 0, 0
	for i := 0; i < 2; i++ {
		err := <-results
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatalf("unexpected concurrent result: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("last-place results: successes=%d conflicts=%d; want 1 and 1", successes, conflicts)
	}

	var cats, donations int64
	requireNoError(t, db.Model(&models.Cat{}).Where("neighborhood_id = ?", place.ID).Count(&cats).Error)
	requireNoError(t, db.Model(&models.Donation{}).Where("kind = ? AND status = ?", "cat", "pending").Count(&donations).Error)
	if cats != 3 || donations != 1 {
		t.Fatalf("after last-place race: cats=%d donations=%d; want 3 and 1", cats, donations)
	}
}

func TestStartDonation_ConcurrentAccountDeletion(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	sqlDB, err := db.DB()
	requireNoError(t, err)
	sqlDB.SetMaxOpenConns(4)

	seedCatTestPrices(t, db)
	city := testutil.City(t, db, "open")
	place := testutil.Neighborhood(t, db, city)

	cases := []struct {
		name    string
		request StartDonationRequest
	}{
		{name: "gift", request: StartDonationRequest{Kind: "gift", Amount: 20000}},
		{name: "cat", request: catTestRequest(city.Slug, place.Slug)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			user := testutil.User(t, db)

			deleteTx := db.Begin()
			requireNoError(t, deleteTx.Error)
			requireNoError(t, repository.LockUserModeration(deleteTx, user.ID))

			result := make(chan error, 1)
			started := make(chan struct{})
			go func() {
				close(started)
				_, err := s.StartDonation(user.ID, tc.request)
				result <- err
			}()
			<-started

			select {
			case err := <-result:
				_ = deleteTx.Rollback()
				t.Fatalf("donation finished while deletion lock was held: %v", err)
			case <-time.After(150 * time.Millisecond):
			}

			requireNoError(t, repository.DeleteUser(deleteTx, user.ID, time.Now()))
			requireNoError(t, deleteTx.Commit().Error)

			select {
			case err := <-result:
				requireErrorIs(t, err, ErrNotFound)
			case <-time.After(5 * time.Second):
				t.Fatal("donation transaction did not finish")
			}

			var cats, donations int64
			requireNoError(t, db.Model(&models.Cat{}).
				Where("owner_id = ?", user.ID).Count(&cats).Error)
			requireNoError(t, db.Model(&models.Donation{}).
				Where("user_id = ?", user.ID).Count(&donations).Error)
			if cats != 0 || donations != 0 {
				t.Fatalf("after concurrent deletion: cats=%d donations=%d; want 0 and 0", cats, donations)
			}
		})
	}
}

func TestStartDonation_ConcurrentBan(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	sqlDB, err := db.DB()
	requireNoError(t, err)
	sqlDB.SetMaxOpenConns(4)

	seedCatTestPrices(t, db)
	city := testutil.City(t, db, "open")
	place := testutil.Neighborhood(t, db, city)

	cases := []struct {
		name    string
		request StartDonationRequest
	}{
		{name: "gift", request: StartDonationRequest{Kind: "gift", Amount: 20000}},
		{name: "cat", request: catTestRequest(city.Slug, place.Slug)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			user := testutil.User(t, db)

			banTx := db.Begin()
			requireNoError(t, banTx.Error)
			requireNoError(t, repository.LockUserModeration(banTx, user.ID))

			result := make(chan error, 1)
			started := make(chan struct{})
			go func() {
				close(started)
				_, err := s.StartDonation(user.ID, tc.request)
				result <- err
			}()
			<-started

			select {
			case err := <-result:
				_ = banTx.Rollback()
				t.Fatalf("donation finished while ban lock was held: %v", err)
			case <-time.After(150 * time.Millisecond):
			}

			testutil.Ban(t, banTx, user, nil)
			requireNoError(t, banTx.Commit().Error)

			select {
			case err := <-result:
				requireErrorIs(t, err, ErrNotAllowed)
			case <-time.After(5 * time.Second):
				t.Fatal("donation transaction did not finish")
			}

			var cats, donations int64
			requireNoError(t, db.Model(&models.Cat{}).
				Where("owner_id = ?", user.ID).Count(&cats).Error)
			requireNoError(t, db.Model(&models.Donation{}).
				Where("user_id = ?", user.ID).Count(&donations).Error)
			if cats != 0 || donations != 0 {
				t.Fatalf("after concurrent ban: cats=%d donations=%d; want 0 and 0", cats, donations)
			}
		})
	}
}

func TestStartDonation_ExtendOwnLiving(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	seedCatTestPrices(t, tx)
	user := testutil.User(t, tx)
	other := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")
	place := testutil.Neighborhood(t, tx, city)
	liveEnd := testNow.Add(24 * time.Hour)
	expiredEnd := testNow.Add(-time.Hour)

	otherCat := createTestCat(t, tx, models.Cat{
		OwnerID: other.ID, NeighborhoodID: place.ID, Name: "Other Cat", EndsAt: catTestTime(liveEnd),
	})
	_, err := s.StartDonation(user.ID, StartDonationRequest{Kind: "extend", CatID: otherCat.ID, Days: 7})
	requireErrorIs(t, err, ErrNotFound)

	expiredCat := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: place.ID, Name: "Expired", EndsAt: catTestTime(expiredEnd),
	})
	_, err = s.StartDonation(user.ID, StartDonationRequest{Kind: "extend", CatID: expiredCat.ID, Days: 7})
	requireErrorIs(t, err, ErrNotFound)

	neverPaid := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: place.ID, Name: "Never Paid", EndsAt: nil,
	})
	_, err = s.StartDonation(user.ID, StartDonationRequest{Kind: "extend", CatID: neverPaid.ID, Days: 7})
	requireErrorIs(t, err, ErrNotFound)

	ownEnds := testNow.Add(36 * time.Hour)
	ownLiving := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: place.ID, Name: "Own Living",
		EndsAt: catTestTime(ownEnds), Anonymous: true,
	})
	got, err := s.StartDonation(user.ID, StartDonationRequest{
		Kind: "extend", CatID: ownLiving.ID, Days: 30, Anonymous: false, Amount: 999,
	})
	requireNoError(t, err)
	wantAmount := catTestWeeklyPrices["lion"] * 3
	if got.Kind != "extend" || got.Status != "pending" || got.Amount != wantAmount ||
		got.Days == nil || *got.Days != 30 || !got.Anonymous ||
		got.Cat == nil || got.Cat.ID != ownLiving.ID || got.PayURL == nil {
		t.Fatalf("unexpected extension donation: %+v", got)
	}

	var storedDonation models.Donation
	requireNoError(t, tx.First(&storedDonation, got.ID).Error)
	if storedDonation.Kind != "extend" || storedDonation.Amount != wantAmount ||
		!storedDonation.Anonymous || storedDonation.CatID == nil || *storedDonation.CatID != ownLiving.ID {
		t.Fatalf("stored extension = %+v", storedDonation)
	}
	var storedCat models.Cat
	requireNoError(t, tx.First(&storedCat, ownLiving.ID).Error)
	if storedCat.EndsAt == nil || !storedCat.EndsAt.Equal(ownEnds) {
		t.Fatalf("extension changed cat ends_at = %v; want %v", storedCat.EndsAt, ownEnds)
	}
}

func TestFinishPayment_PaidTwice(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	seedCatTestPrices(t, tx)
	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")
	place := testutil.Neighborhood(t, tx, city)

	started, err := s.StartDonation(user.ID, catTestRequest(city.Slug, place.Slug))
	requireNoError(t, err)
	requireNoError(t, tx.Model(&models.Cat{}).
		Where("id = ?", started.Cat.ID).Update("warned", true).Error)

	requireErrorIs(t, s.FinishPayment(started.ID, "refunded"), ErrInvalid)
	var pending models.Donation
	requireNoError(t, tx.First(&pending, started.ID).Error)
	if pending.Status != "pending" || pending.FinishedAt != nil {
		t.Fatalf("invalid result changed donation: %+v", pending)
	}

	requireNoError(t, s.FinishPayment(started.ID, "paid"))
	wantEnd := testNow.Add(7 * 24 * time.Hour)
	var paid models.Donation
	requireNoError(t, tx.First(&paid, started.ID).Error)
	if paid.Status != "paid" || paid.FinishedAt == nil || !paid.FinishedAt.Equal(testNow) {
		t.Fatalf("paid donation = %+v", paid)
	}
	var cat models.Cat
	requireNoError(t, tx.First(&cat, started.Cat.ID).Error)
	if cat.EndsAt == nil || !cat.EndsAt.Equal(wantEnd) || cat.Warned {
		t.Fatalf("cat after payment = %+v; want ends_at %v and warned false", cat, wantEnd)
	}
	finishedAt := *paid.FinishedAt

	requireErrorIs(t, s.FinishPayment(started.ID, "paid"), ErrConflict)
	requireErrorIs(t, s.FinishPayment(started.ID, "failed"), ErrConflict)

	var after models.Donation
	requireNoError(t, tx.First(&after, started.ID).Error)
	if after.Status != "paid" || after.FinishedAt == nil || !after.FinishedAt.Equal(finishedAt) {
		t.Fatalf("second finish changed donation: %+v", after)
	}
	var afterCat models.Cat
	requireNoError(t, tx.First(&afterCat, started.Cat.ID).Error)
	if afterCat.EndsAt == nil || !afterCat.EndsAt.Equal(wantEnd) {
		t.Fatalf("second finish changed cat ends_at = %v; want %v", afterCat.EndsAt, wantEnd)
	}
}

func TestFinishPayment_ConcurrentAccountDeletion(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	sqlDB, err := db.DB()
	requireNoError(t, err)
	sqlDB.SetMaxOpenConns(4)

	seedCatTestPrices(t, db)
	city := testutil.City(t, db, "open")
	place := testutil.Neighborhood(t, db, city)

	const password = "ConcurrentFinishPassword123!"
	for i := 0; i < 20; i++ {
		user, err := s.Register(
			fmt.Sprintf("finish-race-%d@example.test", i),
			password,
			fmt.Sprintf("Finish Race %d", i),
		)
		requireNoError(t, err)

		donation, err := s.StartDonation(user.ID, catTestRequest(city.Slug, place.Slug))
		requireNoError(t, err)

		type result struct {
			call string
			err  error
		}
		start := make(chan struct{})
		results := make(chan result, 2)

		go func() {
			<-start
			results <- result{"FinishPayment", s.FinishPayment(donation.ID, "paid")}
		}()
		go func() {
			<-start
			results <- result{"DeleteAccount", s.DeleteAccount(user.ID, password)}
		}()
		close(start)

		var finishErr, deleteErr error
		timeout := time.After(15 * time.Second)
		for received := 0; received < 2; received++ {
			select {
			case got := <-results:
				if got.call == "FinishPayment" {
					finishErr = got.err
				} else {
					deleteErr = got.err
				}
			case <-timeout:
				t.Fatalf("user %d: concurrent calls did not finish; FinishPayment=%v DeleteAccount=%v",
					i, finishErr, deleteErr)
			}
		}
		if finishErr != nil {
			t.Fatalf("user %d: FinishPayment returned %v; want nil", i, finishErr)
		}
		if deleteErr != nil {
			t.Fatalf("user %d: DeleteAccount returned %v; want nil", i, deleteErr)
		}

		var cats int64
		requireNoError(t, db.Model(&models.Cat{}).
			Where("owner_id = ?", user.ID).Count(&cats).Error)
		if cats != 0 {
			t.Fatalf("user %d: cats after concurrent calls = %d; want 0", i, cats)
		}

		var stored models.Donation
		requireNoError(t, db.First(&stored, donation.ID).Error)
		if stored.Status != "paid" || stored.FinishedAt == nil {
			t.Fatalf("user %d: donation after concurrent calls = %+v; want paid with finished_at", i, stored)
		}
	}
}

func TestFinishPayment_ExtendAddsAfterLastDay(t *testing.T) {
	t.Run("before last day", func(t *testing.T) {
		tx := testDB(t)
		s := testService(tx)
		seedCatTestPrices(t, tx)
		user := testutil.User(t, tx)
		city := testutil.City(t, tx, "open")
		place := testutil.Neighborhood(t, tx, city)
		oldEnd := testNow.Add(10 * 24 * time.Hour)
		cat := createTestCat(t, tx, models.Cat{
			OwnerID: user.ID, NeighborhoodID: place.ID, Name: "Extend Me", EndsAt: catTestTime(oldEnd),
		})

		started, err := s.StartDonation(user.ID, StartDonationRequest{Kind: "extend", CatID: cat.ID, Days: 30})
		requireNoError(t, err)
		requireNoError(t, s.FinishPayment(started.ID, "paid"))

		var stored models.Cat
		requireNoError(t, tx.First(&stored, cat.ID).Error)
		want := oldEnd.Add(30 * 24 * time.Hour)
		if stored.EndsAt == nil || !stored.EndsAt.Equal(want) {
			t.Fatalf("ends_at = %v; want %v", stored.EndsAt, want)
		}
	})

	t.Run("after last day", func(t *testing.T) {
		tx := testDB(t)
		s := testService(tx)
		seedCatTestPrices(t, tx)
		user := testutil.User(t, tx)
		city := testutil.City(t, tx, "open")
		place := testutil.Neighborhood(t, tx, city)
		oldEnd := testNow.Add(2 * 24 * time.Hour)
		cat := createTestCat(t, tx, models.Cat{
			OwnerID: user.ID, NeighborhoodID: place.ID, Name: "Late Extend", EndsAt: catTestTime(oldEnd),
		})

		started, err := s.StartDonation(user.ID, StartDonationRequest{Kind: "extend", CatID: cat.ID, Days: 7})
		requireNoError(t, err)
		later := testNow.Add(5 * 24 * time.Hour)
		s.Now = func() time.Time { return later }
		requireNoError(t, s.FinishPayment(started.ID, "paid"))

		var stored models.Cat
		requireNoError(t, tx.First(&stored, cat.ID).Error)
		want := later.Add(7 * 24 * time.Hour)
		if stored.EndsAt == nil || !stored.EndsAt.Equal(want) {
			t.Fatalf("ends_at = %v; want %v", stored.EndsAt, want)
		}
	})
}

func TestFinishPayment_LateOrDeleted(t *testing.T) {
	t.Run("late payment fills a filled place", func(t *testing.T) {
		tx := testDB(t)
		s := testService(tx)
		seedCatTestPrices(t, tx)
		user := testutil.User(t, tx)
		city := testutil.City(t, tx, "open")
		place := testutil.Neighborhood(t, tx, city)

		started, err := s.StartDonation(user.ID, catTestRequest(city.Slug, place.Slug))
		requireNoError(t, err)
		later := testNow.Add(20 * time.Minute)
		s.Now = func() time.Time { return later }
		future := later.Add(24 * time.Hour)
		for i := 0; i < 3; i++ {
			createTestCat(t, tx, models.Cat{
				OwnerID: user.ID, NeighborhoodID: place.ID,
				Name: "Filler", EndsAt: catTestTime(future),
			})
		}

		requireNoError(t, s.FinishPayment(started.ID, "paid"))
		var cat models.Cat
		requireNoError(t, tx.First(&cat, started.Cat.ID).Error)
		want := later.Add(7 * 24 * time.Hour)
		if cat.EndsAt == nil || !cat.EndsAt.Equal(want) {
			t.Fatalf("late payment ends_at = %v; want %v", cat.EndsAt, want)
		}
		var donation models.Donation
		requireNoError(t, tx.First(&donation, started.ID).Error)
		if donation.Status != "paid" || donation.FinishedAt == nil || !donation.FinishedAt.Equal(later) {
			t.Fatalf("late donation = %+v", donation)
		}
	})

	t.Run("deleted pending donation only stores result", func(t *testing.T) {
		tx := testDB(t)
		s := testService(tx)
		seedCatTestPrices(t, tx)
		user := testutil.User(t, tx)
		admin := testutil.User(t, tx)
		city := testutil.City(t, tx, "open")
		place := testutil.Neighborhood(t, tx, city)

		started, err := s.StartDonation(user.ID, catTestRequest(city.Slug, place.Slug))
		requireNoError(t, err)
		deletedAt := testNow.Add(time.Minute)
		reason := "admin removed it"
		requireNoError(t, tx.Model(&models.Donation{}).Where("id = ?", started.ID).Updates(map[string]any{
			"deleted_at":    deletedAt,
			"deleted_by_id": admin.ID,
			"delete_reason": reason,
		}).Error)

		requireNoError(t, s.FinishPayment(started.ID, "paid"))
		var donation models.Donation
		requireNoError(t, tx.First(&donation, started.ID).Error)
		if donation.Status != "paid" || donation.FinishedAt == nil ||
			donation.DeletedAt == nil || !donation.DeletedAt.Equal(deletedAt) ||
			donation.DeleteReason == nil || *donation.DeleteReason != reason {
			t.Fatalf("deleted donation after finish = %+v", donation)
		}
		var cat models.Cat
		requireNoError(t, tx.First(&cat, started.Cat.ID).Error)
		if cat.EndsAt != nil {
			t.Fatalf("deleted donation gave days: ends_at = %v", cat.EndsAt)
		}
	})

	t.Run("cat gone with account only stores result", func(t *testing.T) {
		tx := testDB(t)
		s := testService(tx)
		seedCatTestPrices(t, tx)
		user, err := s.Register("late-cat@example.test", "LatePaymentPassword123!", "Late Cat User")
		requireNoError(t, err)
		city := testutil.City(t, tx, "open")
		place := testutil.Neighborhood(t, tx, city)

		started, err := s.StartDonation(user.ID, catTestRequest(city.Slug, place.Slug))
		requireNoError(t, err)
		requireNoError(t, s.DeleteAccount(user.ID, "LatePaymentPassword123!"))

		requireNoError(t, s.FinishPayment(started.ID, "paid"))
		var donation models.Donation
		requireNoError(t, tx.First(&donation, started.ID).Error)
		if donation.Status != "paid" || donation.FinishedAt == nil || donation.CatID != nil {
			t.Fatalf("donation after account deletion = %+v", donation)
		}
		var cats int64
		requireNoError(t, tx.Model(&models.Cat{}).Count(&cats).Error)
		if cats != 0 {
			t.Fatalf("cats left after account deletion = %d", cats)
		}
	})
}

func TestUpdateCat_ConcurrentBan(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)

	user := testutil.User(t, db)
	city := testutil.City(t, db, "open")
	source := testutil.Neighborhood(t, db, city)
	dest := testutil.Neighborhood(t, db, city)
	endsAt := testNow.Add(24 * time.Hour)

	cat := models.Cat{
		OwnerID:        user.ID,
		Breed:          "lion",
		Name:           "Kitty",
		NeighborhoodID: source.ID,
		Activity:       "walk",
		Anonymous:      false,
		EndsAt:         &endsAt,
		CreatedAt:      testNow,
		UpdatedAt:      testNow,
	}
	requireNoError(t, db.Create(&cat).Error)

	banTx := db.Begin()
	requireNoError(t, banTx.Error)
	requireNoError(t, repository.LockUserModeration(banTx, user.ID))

	result := make(chan error, 1)
	started := make(chan struct{})
	go func() {
		close(started)
		_, err := s.UpdateCat(user.ID, cat.ID, UpdateCatRequest{
			Name:             "Renamed",
			CitySlug:         city.Slug,
			NeighborhoodSlug: dest.Slug,
			Activity:         "play",
			Anonymous:        true,
		})
		result <- err
	}()
	<-started

	select {
	case err := <-result:
		_ = banTx.Rollback()
		t.Fatalf("update finished while ban lock was held: %v", err)
	case <-time.After(150 * time.Millisecond):
	}

	testutil.Ban(t, banTx, user, nil)
	requireNoError(t, banTx.Commit().Error)

	select {
	case err := <-result:
		requireErrorIs(t, err, ErrNotAllowed)
	case <-time.After(5 * time.Second):
		t.Fatal("update transaction did not finish")
	}

	var got models.Cat
	requireNoError(t, db.First(&got, cat.ID).Error)
	if got.Name != "Kitty" || got.Activity != "walk" ||
		got.NeighborhoodID != source.ID || got.Anonymous {
		t.Fatalf("cat changed after ban: name=%q activity=%q neighborhood=%d anonymous=%v; want Kitty, walk, %d, false",
			got.Name, got.Activity, got.NeighborhoodID, got.Anonymous, source.ID)
	}
	if got.EndsAt == nil || !got.EndsAt.Equal(endsAt) {
		t.Fatalf("cat ends_at = %v; want %v", got.EndsAt, endsAt)
	}
}

func TestUpdateCat_Move(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)
	other := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")
	placeA := testutil.Neighborhood(t, tx, city)
	placeB := testutil.Neighborhood(t, tx, city)
	placeC := testutil.Neighborhood(t, tx, city)
	lockedPlace := testutil.Neighborhood(t, tx, city)
	requireNoError(t, tx.Model(&models.Neighborhood{}).
		Where("id = ?", lockedPlace.ID).Update("status", "locked").Error)
	placeE := testutil.Neighborhood(t, tx, city)
	placeF := testutil.Neighborhood(t, tx, city)

	liveEnd := testNow.Add(72 * time.Hour)
	catA := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: placeA.ID, Name: "Alpha", EndsAt: catTestTime(liveEnd),
	})
	createTestCat(t, tx, models.Cat{OwnerID: other.ID, NeighborhoodID: placeA.ID, Name: "Fill A1", EndsAt: catTestTime(liveEnd)})
	createTestCat(t, tx, models.Cat{OwnerID: other.ID, NeighborhoodID: placeA.ID, Name: "Fill A2", EndsAt: catTestTime(liveEnd)})
	for i := 0; i < 3; i++ {
		createTestCat(t, tx, models.Cat{OwnerID: other.ID, NeighborhoodID: placeC.ID, Name: "Fill C", EndsAt: catTestTime(liveEnd)})
	}

	updated, err := s.UpdateCat(user.ID, catA.ID, UpdateCatRequest{
		Name: "  Alpha Two  ", CitySlug: city.Slug, NeighborhoodSlug: placeA.Slug,
		Activity: "play", Anonymous: true,
	})
	requireNoError(t, err)
	if updated.Name != "Alpha Two" || updated.Activity != "play" || !updated.Anonymous ||
		updated.Owner != nil || updated.NeighborhoodSlug != placeA.Slug ||
		updated.EndsAt == nil || !updated.EndsAt.Equal(liveEnd) {
		t.Fatalf("update in full place = %+v", updated)
	}

	requireNoError(t, tx.Model(&models.Neighborhood{}).
		Where("id = ?", placeA.ID).Update("status", "locked").Error)
	updated, err = s.UpdateCat(user.ID, catA.ID, UpdateCatRequest{
		Name: "Alpha Three", CitySlug: city.Slug, NeighborhoodSlug: placeA.Slug,
		Activity: "sleep", Anonymous: false,
	})
	requireNoError(t, err)
	if updated.Name != "Alpha Three" || updated.Activity != "sleep" || updated.Anonymous ||
		updated.NeighborhoodSlug != placeA.Slug || updated.Owner == nil ||
		updated.Owner.ID != user.ID || updated.EndsAt == nil || !updated.EndsAt.Equal(liveEnd) {
		t.Fatalf("update in locked same place = %+v", updated)
	}

	moverEnd := testNow.Add(47 * time.Hour)
	mover := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: placeE.ID, Name: "Mover", Activity: "guard", EndsAt: catTestTime(moverEnd),
	})
	updated, err = s.UpdateCat(user.ID, mover.ID, UpdateCatRequest{
		Name: "Moved", CitySlug: city.Slug, NeighborhoodSlug: placeB.Slug,
		Activity: "groom", Anonymous: false,
	})
	requireNoError(t, err)
	if updated.Name != "Moved" || updated.NeighborhoodSlug != placeB.Slug ||
		updated.CitySlug != city.Slug || updated.Activity != "groom" ||
		updated.EndsAt == nil || !updated.EndsAt.Equal(moverEnd) {
		t.Fatalf("move to free place = %+v", updated)
	}
	var storedMover models.Cat
	requireNoError(t, tx.First(&storedMover, mover.ID).Error)
	if storedMover.NeighborhoodID != placeB.ID || storedMover.EndsAt == nil || !storedMover.EndsAt.Equal(moverEnd) {
		t.Fatalf("stored moved cat = %+v", storedMover)
	}

	blockedEnd := testNow.Add(30 * time.Hour)
	blocked := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: placeF.ID, Name: "Blocked", Activity: "walk", EndsAt: catTestTime(blockedEnd),
	})
	_, err = s.UpdateCat(user.ID, blocked.ID, UpdateCatRequest{
		Name: "Should Not Change", CitySlug: city.Slug, NeighborhoodSlug: placeC.Slug,
		Activity: "play", Anonymous: true,
	})
	requireErrorIs(t, err, ErrConflict)
	var afterBlocked models.Cat
	requireNoError(t, tx.First(&afterBlocked, blocked.ID).Error)
	if afterBlocked.Name != "Blocked" || afterBlocked.NeighborhoodID != placeF.ID ||
		afterBlocked.Activity != "walk" || afterBlocked.Anonymous ||
		afterBlocked.EndsAt == nil || !afterBlocked.EndsAt.Equal(blockedEnd) {
		t.Fatalf("failed move changed cat: %+v", afterBlocked)
	}

	_, err = s.UpdateCat(user.ID, blocked.ID, UpdateCatRequest{
		Name: "Locked Move", CitySlug: city.Slug, NeighborhoodSlug: lockedPlace.Slug,
		Activity: "walk", Anonymous: false,
	})
	requireErrorIs(t, err, ErrNotFound)
	requireNoError(t, tx.First(&afterBlocked, blocked.ID).Error)
	if afterBlocked.NeighborhoodID != placeF.ID {
		t.Fatalf("failed locked move changed cat: %+v", afterBlocked)
	}

	_, err = s.UpdateCat(user.ID, blocked.ID, UpdateCatRequest{
		Name: "_", CitySlug: city.Slug, NeighborhoodSlug: placeF.Slug, Activity: "walk",
	})
	requireErrorIs(t, err, ErrInvalid)
	_, err = s.UpdateCat(user.ID, blocked.ID, UpdateCatRequest{
		Name: "Valid", CitySlug: city.Slug, NeighborhoodSlug: placeF.Slug, Activity: "fly",
	})
	requireErrorIs(t, err, ErrInvalid)

	expiredCat := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: placeE.ID, Name: "Expired", EndsAt: catTestTime(testNow.Add(-time.Hour)),
	})
	_, err = s.UpdateCat(user.ID, expiredCat.ID, UpdateCatRequest{
		Name: "Still Expired", CitySlug: city.Slug, NeighborhoodSlug: placeE.Slug, Activity: "walk",
	})
	requireErrorIs(t, err, ErrNotFound)

	_, err = s.UpdateCat(user.ID, afterBlocked.ID+9999, UpdateCatRequest{
		Name: "Missing", CitySlug: city.Slug, NeighborhoodSlug: placeB.Slug, Activity: "walk",
	})
	requireErrorIs(t, err, ErrNotFound)

	otherCat := createTestCat(t, tx, models.Cat{
		OwnerID: other.ID, NeighborhoodID: placeE.ID, Name: "Other", EndsAt: catTestTime(liveEnd),
	})
	_, err = s.UpdateCat(user.ID, otherCat.ID, UpdateCatRequest{
		Name: "Hijack", CitySlug: city.Slug, NeighborhoodSlug: placeB.Slug, Activity: "walk",
	})
	requireErrorIs(t, err, ErrNotFound)

	testutil.Ban(t, tx, user, nil)
	_, err = s.UpdateCat(user.ID, blocked.ID, UpdateCatRequest{
		Name: "Banned", CitySlug: city.Slug, NeighborhoodSlug: placeF.Slug, Activity: "walk",
	})
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestCatFriends_Unnamed(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	named := testutil.User(t, tx)
	namedTwo := testutil.User(t, tx)
	anonymousGiver := testutil.User(t, tx)
	pendingGiver := testutil.User(t, tx)
	cancelledGiver := testutil.User(t, tx)
	deletedDonationGiver := testutil.User(t, tx)
	deletedAccount := testutil.User(t, tx)

	createTestDonation(t, tx, models.Donation{UserID: named.ID, Kind: "gift", Status: "paid", Amount: 20000})
	createTestDonation(t, tx, models.Donation{UserID: named.ID, Kind: "gift", Status: "paid", Amount: 30000})
	createTestDonation(t, tx, models.Donation{UserID: namedTwo.ID, Kind: "gift", Status: "paid", Amount: 40000})
	createTestDonation(t, tx, models.Donation{
		UserID: anonymousGiver.ID, Kind: "gift", Status: "paid", Amount: 20000, Anonymous: true,
	})
	createTestDonation(t, tx, models.Donation{
		UserID: pendingGiver.ID, Kind: "gift", Status: "pending", Amount: 20000,
	})
	createTestDonation(t, tx, models.Donation{
		UserID: cancelledGiver.ID, Kind: "gift", Status: "cancelled", Amount: 20000,
	})
	deletedAt := testNow
	createTestDonation(t, tx, models.Donation{
		UserID: deletedDonationGiver.ID, Kind: "gift", Status: "paid", Amount: 20000,
		DeletedAt: &deletedAt, DeletedByID: &named.ID, DeleteReason: catTestString("wrong"),
	})
	createTestDonation(t, tx, models.Donation{
		UserID: deletedAccount.ID, Kind: "gift", Status: "paid", Amount: 20000,
	})
	requireNoError(t, tx.Model(&models.User{}).
		Where("id = ?", deletedAccount.ID).Update("deleted_at", testNow).Error)

	city := testutil.City(t, tx, "open")
	place := testutil.Neighborhood(t, tx, city)
	lockedPlace := testutil.Neighborhood(t, tx, city)
	requireNoError(t, tx.Model(&models.Neighborhood{}).
		Where("id = ?", lockedPlace.ID).Update("status", "locked").Error)
	lockedCity := testutil.City(t, tx, "locked")
	lockedCityPlace := testutil.Neighborhood(t, tx, lockedCity)

	shownOld := createTestCat(t, tx, models.Cat{
		OwnerID: named.ID, NeighborhoodID: place.ID, Name: "Old Shown",
		EndsAt: catTestTime(testNow.Add(24 * time.Hour)),
	})
	shownNew := createTestCat(t, tx, models.Cat{
		OwnerID: anonymousGiver.ID, NeighborhoodID: place.ID, Name: "New Shown",
		Anonymous: true, EndsAt: catTestTime(testNow.Add(48 * time.Hour)),
	})
	createTestCat(t, tx, models.Cat{
		OwnerID: named.ID, NeighborhoodID: place.ID, Name: "Hidden",
		EndsAt: catTestTime(testNow.Add(24 * time.Hour)), HiddenReason: catTestString("hidden"),
	})
	createTestCat(t, tx, models.Cat{
		OwnerID: named.ID, NeighborhoodID: place.ID, Name: "Expired",
		EndsAt: catTestTime(testNow.Add(-time.Hour)),
	})
	createTestCat(t, tx, models.Cat{OwnerID: named.ID, NeighborhoodID: place.ID, Name: "No End", EndsAt: nil})
	createTestCat(t, tx, models.Cat{
		OwnerID: named.ID, NeighborhoodID: lockedPlace.ID, Name: "Locked Place",
		EndsAt: catTestTime(testNow.Add(24 * time.Hour)),
	})
	createTestCat(t, tx, models.Cat{
		OwnerID: named.ID, NeighborhoodID: lockedCityPlace.ID, Name: "Locked City",
		EndsAt: catTestTime(testNow.Add(24 * time.Hour)),
	})

	friends, err := s.CatFriends()
	requireNoError(t, err)

	if len(friends.Cats) != 2 || friends.Cats[0].ID != shownNew.ID || friends.Cats[1].ID != shownOld.ID {
		t.Fatalf("friends cats = %+v; want newest shown cat %d then %d", friends.Cats, shownNew.ID, shownOld.ID)
	}
	if friends.Cats[0].Owner != nil {
		t.Fatalf("anonymous cat owner = %+v; want nil", friends.Cats[0].Owner)
	}
	if friends.Cats[1].Owner == nil || friends.Cats[1].Owner.ID != named.ID || friends.Cats[1].Owner.DisplayName != named.DisplayName {
		t.Fatalf("named cat owner = %+v; want %d/%q", friends.Cats[1].Owner, named.ID, named.DisplayName)
	}

	if len(friends.People) != 2 {
		t.Fatalf("friends people = %+v; want only the two named givers", friends.People)
	}
	seen := map[uint]int{}
	for _, person := range friends.People {
		seen[person.ID]++
	}
	for _, wantID := range []uint{named.ID, namedTwo.ID} {
		if seen[wantID] != 1 {
			t.Fatalf("named giver %d appears %d times in %+v", wantID, seen[wantID], friends.People)
		}
	}
	for _, excluded := range []uint{anonymousGiver.ID, pendingGiver.ID, cancelledGiver.ID, deletedDonationGiver.ID, deletedAccount.ID} {
		if seen[excluded] != 0 {
			t.Fatalf("excluded giver %d appears in %+v", excluded, friends.People)
		}
	}
}

func TestOwnCatsDonationsAndCityLists(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)
	other := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")
	place := testutil.Neighborhood(t, tx, city)
	lockedPlace := testutil.Neighborhood(t, tx, city)
	requireNoError(t, tx.Model(&models.Neighborhood{}).
		Where("id = ?", lockedPlace.ID).Update("status", "locked").Error)
	lockedCity := testutil.City(t, tx, "locked")
	lockedCityPlace := testutil.Neighborhood(t, tx, lockedCity)

	cat1 := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: place.ID, Name: "Main",
		EndsAt: catTestTime(testNow.Add(10 * 24 * time.Hour)),
	})
	catHidden := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: place.ID, Name: "Hidden",
		EndsAt: catTestTime(testNow.Add(8 * 24 * time.Hour)), HiddenReason: catTestString("hidden"),
	})
	catLockedPlace := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: lockedPlace.ID, Name: "Locked Place",
		EndsAt: catTestTime(testNow.Add(6 * 24 * time.Hour)),
	})
	catLockedCity := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: lockedCityPlace.ID, Name: "Locked City",
		EndsAt: catTestTime(testNow.Add(4 * 24 * time.Hour)),
	})
	catExpired := createTestCat(t, tx, models.Cat{
		OwnerID: user.ID, NeighborhoodID: place.ID, Name: "Expired",
		EndsAt: catTestTime(testNow.Add(-time.Hour)), HiddenReason: catTestString("old hidden"),
	})
	createTestCat(t, tx, models.Cat{OwnerID: user.ID, NeighborhoodID: place.ID, Name: "Never Paid", EndsAt: nil})
	otherCat := createTestCat(t, tx, models.Cat{
		OwnerID: other.ID, NeighborhoodID: place.ID, Name: "Other Main",
		EndsAt: catTestTime(testNow.Add(12 * 24 * time.Hour)),
	})

	myCats, err := s.MyCats(user.ID)
	requireNoError(t, err)
	wantCatOrder := []uint{cat1.ID, catHidden.ID, catLockedPlace.ID, catLockedCity.ID, catExpired.ID}
	if len(myCats) != len(wantCatOrder) {
		t.Fatalf("my cats = %+v; want %d ordered cats", myCats, len(wantCatOrder))
	}
	for i, id := range wantCatOrder {
		if myCats[i].ID != id {
			t.Fatalf("my cats[%d].id = %d; want %d (%+v)", i, myCats[i].ID, id, myCats)
		}
	}
	if myCats[1].HiddenReason == nil || *myCats[1].HiddenReason != "hidden" {
		t.Fatalf("hidden reason not returned in my cats: %+v", myCats[1])
	}

	deletedAt := testNow.Add(-2 * time.Hour)
	dOldGift := createTestDonation(t, tx, models.Donation{
		UserID: user.ID, Kind: "gift", Status: "paid", Amount: 21000, CreatedAt: testNow.Add(-3 * time.Hour),
	})
	dCat := createTestDonation(t, tx, models.Donation{
		UserID: user.ID, Kind: "cat", Status: "paid", Amount: 560000,
		Days: catTestInt(7), CatID: &cat1.ID, CreatedAt: testNow.Add(-time.Hour),
	})
	dPendingNew := createTestDonation(t, tx, models.Donation{
		UserID: user.ID, Kind: "gift", Status: "pending", Amount: 22000,
		Anonymous: true, CreatedAt: testNow.Add(-5 * time.Minute),
	})
	dPendingOld := createTestDonation(t, tx, models.Donation{
		UserID: user.ID, Kind: "gift", Status: "pending", Amount: 23000,
		CreatedAt: testNow.Add(-20 * time.Minute),
	})
	dDeleted := createTestDonation(t, tx, models.Donation{
		UserID: user.ID, Kind: "gift", Status: "paid", Amount: 24000,
		CreatedAt: testNow.Add(-2 * time.Hour),
		DeletedAt: &deletedAt, DeletedByID: &other.ID, DeleteReason: catTestString("gone"),
	})
	dOther := createTestDonation(t, tx, models.Donation{
		UserID: other.ID, Kind: "gift", Status: "paid", Amount: 25000, CreatedAt: testNow,
	})

	items, total, err := s.MyDonations(user.ID, 10, 0)
	requireNoError(t, err)
	if total != 5 || len(items) != 5 {
		t.Fatalf("my donations total=%d len=%d; want 5", total, len(items))
	}
	wantDonationOrder := []uint{dPendingNew.ID, dPendingOld.ID, dCat.ID, dDeleted.ID, dOldGift.ID}
	for i, id := range wantDonationOrder {
		if items[i].ID != id {
			t.Fatalf("my donations[%d].id = %d; want %d", i, items[i].ID, id)
		}
	}
	if items[0].PayURL == nil || *items[0].PayURL != "/cats/pay/"+itoaTest(dPendingNew.ID) {
		t.Fatalf("new pending pay_url = %v", items[0].PayURL)
	}
	if items[1].PayURL != nil {
		t.Fatalf("old pending pay_url = %v; want nil", items[1].PayURL)
	}
	if items[2].Cat == nil || items[2].Cat.ID != cat1.ID || items[2].PayURL != nil {
		t.Fatalf("paid cat donation = %+v", items[2])
	}
	if items[3].DeletedReason == nil || *items[3].DeletedReason != "gone" {
		t.Fatalf("deleted reason = %v; want gone", items[3].DeletedReason)
	}

	page, pageTotal, err := s.MyDonations(user.ID, 2, 2)
	requireNoError(t, err)
	if pageTotal != 5 || len(page) != 2 || page[0].ID != dCat.ID || page[1].ID != dDeleted.ID {
		t.Fatalf("donation page = %+v total=%d; want [%d,%d]", page, pageTotal, dCat.ID, dDeleted.ID)
	}
	lastPage, lastTotal, err := s.MyDonations(user.ID, 2, 4)
	requireNoError(t, err)
	if lastTotal != 5 || len(lastPage) != 1 || lastPage[0].ID != dOldGift.ID {
		t.Fatalf("last donation page = %+v total=%d; want [%d]", lastPage, lastTotal, dOldGift.ID)
	}
	_, _, err = s.MyDonations(user.ID, 10, -1)
	requireErrorIs(t, err, ErrInvalid)

	own, err := s.Donation(user.ID, dPendingNew.ID)
	requireNoError(t, err)
	if own.ID != dPendingNew.ID || own.PayURL == nil {
		t.Fatalf("own donation = %+v", own)
	}
	_, err = s.Donation(user.ID, dOther.ID)
	requireErrorIs(t, err, ErrNotFound)
	_, err = s.Donation(user.ID, 99999999)
	requireErrorIs(t, err, ErrNotFound)

	cityCats, err := s.CityCats(city.Slug)
	requireNoError(t, err)
	if len(cityCats) != 2 || cityCats[0].ID != cat1.ID || cityCats[1].ID != otherCat.ID {
		t.Fatalf("city cats = %+v; want [%d,%d]", cityCats, cat1.ID, otherCat.ID)
	}
	_, err = s.CityCats("missing-city")
	requireErrorIs(t, err, ErrNotFound)
	_, err = s.CityCats(lockedCity.Slug)
	requireErrorIs(t, err, ErrNotFound)
}
