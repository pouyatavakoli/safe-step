package service

import (
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

const day = 24 * time.Hour

// catDesk is an admin who looks after cats, and a person who gives. Its clock
// stands still until a test moves it.
type catDesk struct {
	*Service
	now          time.Time
	owner, admin models.User
	giver        models.User
	city         models.City
	area         models.Neighborhood
}

func newCatDesk(t *testing.T) *catDesk {
	t.Helper()
	db := testutil.NewDB(t)
	d := &catDesk{Service: testService(db), now: testNow}
	d.Now = func() time.Time { return d.now }
	d.owner = testutil.Owner(t, db)
	d.admin = testutil.Admin(t, db, testutil.AdminGrantSpec{PermissionKey: PermDonationsManage, GrantedByID: d.owner.ID})
	d.giver = testutil.User(t, db)
	d.city = testutil.City(t, db, "open")
	d.area = d.place(t)
	requireNoError(t, db.Create(&models.CatPrice{Breed: "lion", WeeklyPrice: 80_000}).Error)
	return d
}

func (d *catDesk) place(t *testing.T) models.Neighborhood {
	t.Helper()
	return testutil.Neighborhood(t, d.DB, d.city)
}

// give starts a donation and pays it.
func (d *catDesk) give(t *testing.T, user models.User, request StartDonationRequest) Donation {
	t.Helper()
	donation, err := d.StartDonation(user.ID, request)
	requireNoError(t, err)
	requireNoError(t, d.FinishPayment(donation.ID, "paid"))
	return donation
}

func (d *catDesk) catRequest(name string, anonymous bool) StartDonationRequest {
	return StartDonationRequest{
		Kind: "cat", Breed: "lion", Name: name, CitySlug: d.city.Slug, NeighborhoodSlug: d.area.Slug,
		Activity: "walk", Days: 7, Anonymous: anonymous,
	}
}

func (d *catDesk) cat(t *testing.T, name string) (cat models.Cat, donationID uint) {
	t.Helper()
	donation := d.give(t, d.giver, d.catRequest(name, false))
	return d.stored(t, donation.Cat.ID), donation.ID
}

func (d *catDesk) stored(t *testing.T, id uint) models.Cat {
	t.Helper()
	var cat models.Cat
	requireNoError(t, d.DB.First(&cat, id).Error)
	return cat
}

func (d *catDesk) notices(t *testing.T, userID uint, kind string) []models.Notification {
	t.Helper()
	var found []models.Notification
	requireNoError(t, d.DB.Where("user_id = ? AND kind = ?", userID, kind).Order("id").Find(&found).Error)
	return found
}

func (d *catDesk) catEvents(t *testing.T, catID uint) []string {
	t.Helper()
	var events []models.CatEvent
	requireNoError(t, d.DB.Where("cat_id = ?", catID).Order("id").Find(&events).Error)
	list := []string{}
	for _, event := range events {
		list = append(list, event.What+":"+event.Text)
	}
	return list
}

func (d *catDesk) hide(t *testing.T, catID uint, hidden bool, reason string) AdminCat {
	t.Helper()
	cat, err := d.AdminUpdateCat(d.admin.ID, catID, AdminCatChange{Hidden: &hidden, Reason: reason})
	requireNoError(t, err)
	return cat
}

func ptr[T any](value T) *T { return &value }

func TestAdminCats_List(t *testing.T) {
	d := newCatDesk(t)
	gone, _ := d.cat(t, "Gone")
	d.now = d.now.Add(8 * day)
	hidden, _ := d.cat(t, "Hidden")
	d.hide(t, hidden.ID, true, "Unkind name")
	d.now = d.now.Add(time.Hour)
	other := testutil.User(t, d.DB)
	unnamed := d.give(t, other, d.catRequest("Quiet", true))
	d.give(t, other, StartDonationRequest{Kind: "extend", CatID: unnamed.Cat.ID, Days: 7})
	_, err := d.StartDonation(other.ID, d.catRequest("Unpaid", false))
	requireNoError(t, err)

	names := func(search string, limit, offset int) ([]string, int) {
		t.Helper()
		cats, total, err := d.AdminCats(d.admin.ID, search, limit, offset)
		requireNoError(t, err)
		list := []string{}
		for _, cat := range cats {
			list = append(list, cat.Name)
		}
		return list, total
	}
	for _, tc := range []struct {
		search        string
		limit, offset int
		want          []string
		total         int
	}{
		{"", 0, 0, []string{"Quiet", "Hidden", "Gone"}, 3},
		{"", 1, 1, []string{"Hidden"}, 3},
		{"", 5, 9, []string{}, 3},
		{" quIET ", 0, 0, []string{"Quiet"}, 1},
		{other.DisplayName, 0, 0, []string{"Quiet"}, 1},
		{d.area.Name, 0, 0, []string{"Quiet", "Hidden", "Gone"}, 3},
		{d.city.Name, 0, 0, []string{"Quiet", "Hidden", "Gone"}, 3},
		{"%", 0, 0, []string{}, 0},
	} {
		if got, total := names(tc.search, tc.limit, tc.offset); !slices.Equal(got, tc.want) || total != tc.total {
			t.Errorf("%q: cats = %v of %d; want %v of %d", tc.search, got, total, tc.want, tc.total)
		}
	}

	cats, _, err := d.AdminCats(d.admin.ID, "", 0, 0)
	requireNoError(t, err)
	quiet, second, last := cats[0], cats[1], cats[2]
	if !quiet.Anonymous || quiet.Owner == nil || quiet.Owner.ID != other.ID || quiet.Owner.DisplayName != other.DisplayName ||
		quiet.Paid != 160_000 || quiet.DonationID == nil || *quiet.DonationID != unnamed.ID {
		t.Errorf("unnamed cat = %+v", quiet)
	}
	if second.HiddenReason == nil || *second.HiddenReason != "Unkind name" {
		t.Errorf("hidden cat = %+v", second)
	}
	if last.ID != gone.ID || last.Paid != 80_000 {
		t.Errorf("cat that left = %+v", last)
	}
	if _, _, err := d.AdminCats(d.admin.ID, "\x00", 0, 0); !errors.Is(err, ErrInvalid) {
		t.Errorf("NUL in the search: %v", err)
	}

	// Nobody paid for this one here.
	old := models.Cat{OwnerID: other.ID, Breed: "lion", Name: "Old", NeighborhoodID: d.area.ID, Activity: "walk", EndsAt: ptr(d.now.Add(90 * day))}
	requireNoError(t, d.DB.Create(&old).Error)
	cats, _, err = d.AdminCats(d.admin.ID, "Old", 0, 0)
	requireNoError(t, err)
	if cats[0].DonationID != nil || cats[0].Paid != 0 {
		t.Errorf("cat without a donation = %+v", cats[0])
	}
}

func TestAdminCats_Change(t *testing.T) {
	d := newCatDesk(t)
	cat, _ := d.cat(t, "Milo")
	requireNoError(t, d.DB.Model(&cat).UpdateColumn("warned", true).Error)
	target := d.place(t)
	change := func(change AdminCatChange) error {
		_, err := d.AdminUpdateCat(d.admin.ID, cat.ID, change)
		return err
	}

	// What is missing stays.
	requireNoError(t, change(AdminCatChange{Name: ptr(" Felix ")}))
	got := d.stored(t, cat.ID)
	if got.Name != "Felix" || got.Activity != "walk" || got.NeighborhoodID != d.area.ID || !got.EndsAt.Equal(*cat.EndsAt) || !got.Warned {
		t.Fatalf("after a new name: %+v", got)
	}

	// An earlier last day gives no new warning, and a later one does.
	requireNoError(t, change(AdminCatChange{Name: ptr("Felix"), EndsAt: ptr(d.now.Add(5 * day))}))
	if !d.stored(t, cat.ID).Warned {
		t.Fatal("an earlier last day took the warning back")
	}
	later := d.now.Add(730 * day)
	changed, err := d.AdminUpdateCat(d.admin.ID, cat.ID, AdminCatChange{
		Name: ptr("Leo"), Activity: ptr("sleep"), CitySlug: &d.city.Slug, NeighborhoodSlug: &target.Slug, EndsAt: &later,
	})
	requireNoError(t, err)
	got = d.stored(t, cat.ID)
	if got.Name != "Leo" || got.Activity != "sleep" || got.NeighborhoodID != target.ID || !got.EndsAt.Equal(later) || got.Warned ||
		changed.Name != "Leo" || changed.NeighborhoodSlug != target.Slug || !changed.EndsAt.Equal(later) {
		t.Fatalf("after the change: %+v, %+v", got, changed)
	}
	if events := d.catEvents(t, cat.ID); !slices.Equal(events, []string{"changed:Felix", "changed:Felix", "changed:Leo"}) {
		t.Fatalf("events = %v", events)
	}
	told := d.notices(t, d.giver.ID, "cat_changed")
	if len(told) != 3 || told[2].Text != "Leo" || *told[2].NeighborhoodID != target.ID || told[2].ActorID != nil {
		t.Fatalf("notifications = %+v", told)
	}

	// A last day far ahead stays allowed while it does not change.
	requireNoError(t, d.DB.Model(&cat).UpdateColumn("ends_at", d.now.Add(900*day)).Error)
	requireNoError(t, change(AdminCatChange{Name: ptr("Leo"), EndsAt: ptr(d.now.Add(900 * day))}))

	full := d.place(t)
	for range catsPerNeighborhood {
		requireNoError(t, d.DB.Create(&models.Cat{OwnerID: d.owner.ID, Breed: "lion", Name: "Full", NeighborhoodID: full.ID, Activity: "walk", EndsAt: &later}).Error)
	}
	locked := d.place(t)
	requireNoError(t, d.DB.Model(&locked).Update("status", "locked").Error)
	before := len(d.notices(t, d.giver.ID, "cat_changed"))
	for name, tc := range map[string]struct {
		change AdminCatChange
		want   error
	}{
		"nothing":               {AdminCatChange{}, ErrInvalid},
		"no name":               {AdminCatChange{Activity: ptr("sleep")}, ErrInvalid},
		"empty name":            {AdminCatChange{Name: ptr(" ")}, ErrInvalid},
		"activity":              {AdminCatChange{Name: ptr("Leo"), Activity: ptr("dance")}, ErrInvalid},
		"half a place":          {AdminCatChange{Name: ptr("Leo"), CitySlug: &d.city.Slug}, ErrInvalid},
		"full place":            {AdminCatChange{Name: ptr("Leo"), CitySlug: &d.city.Slug, NeighborhoodSlug: &full.Slug}, ErrConflict},
		"locked place":          {AdminCatChange{Name: ptr("Leo"), CitySlug: &d.city.Slug, NeighborhoodSlug: &locked.Slug}, ErrNotFound},
		"now":                   {AdminCatChange{Name: ptr("Leo"), EndsAt: &d.now}, ErrInvalid},
		"too late":              {AdminCatChange{Name: ptr("Leo"), EndsAt: ptr(later.Add(time.Second))}, ErrInvalid},
		"change fails to hide":  {AdminCatChange{Name: ptr("Max"), Hidden: ptr(true)}, ErrInvalid},
		"change fails to show":  {AdminCatChange{Name: ptr("Max"), Hidden: ptr(false)}, ErrConflict},
		"reason without hiding": {AdminCatChange{Reason: "why"}, ErrInvalid},
	} {
		if err := change(tc.change); !errors.Is(err, tc.want) {
			t.Errorf("%s: error = %v; want %v", name, err, tc.want)
		}
	}
	if d.stored(t, cat.ID).Name != "Leo" || len(d.notices(t, d.giver.ID, "cat_changed")) != before {
		t.Error("a refused change left something behind")
	}

	// Both at once.
	requireNoError(t, change(AdminCatChange{Name: ptr("Max"), Hidden: ptr(true), Reason: "Why"}))
	if got := d.stored(t, cat.ID); got.Name != "Max" || got.HiddenReason == nil {
		t.Errorf("after both: %+v", got)
	}

	d.now = d.now.Add(1000 * day)
	requireErrorIs(t, change(AdminCatChange{Name: ptr("Leo")}), ErrNotFound)
	unpaid, err := d.StartDonation(d.giver.ID, d.catRequest("Unpaid", false))
	requireNoError(t, err)
	for _, id := range []uint{unpaid.Cat.ID, 999_999} {
		_, err := d.AdminUpdateCat(d.admin.ID, id, AdminCatChange{Hidden: ptr(true), Reason: "Why"})
		requireErrorIs(t, err, ErrNotFound)
	}
}

func TestAdminCats_HideShow(t *testing.T) {
	d := newCatDesk(t)
	cat, _ := d.cat(t, "Milo")
	set := func(hidden bool, reason string) error {
		_, err := d.AdminUpdateCat(d.admin.ID, cat.ID, AdminCatChange{Hidden: &hidden, Reason: reason})
		return err
	}
	requireErrorIs(t, set(false, ""), ErrConflict)
	requireErrorIs(t, set(true, "  "), ErrInvalid)
	requireErrorIs(t, set(true, string(make([]rune, 301))), ErrInvalid)

	if shown := d.hide(t, cat.ID, true, " Unkind name "); shown.HiddenReason == nil || *shown.HiddenReason != "Unkind name" {
		t.Fatalf("hidden cat = %+v", shown)
	}
	requireErrorIs(t, set(true, "Again"), ErrConflict)
	told := d.notices(t, d.giver.ID, "cat_hidden")
	if len(told) != 1 || told[0].Text != "Unkind name" || *told[0].NeighborhoodID != d.area.ID {
		t.Fatalf("notifications = %+v", told)
	}
	if got := d.stored(t, cat.ID); !got.EndsAt.Equal(*cat.EndsAt) {
		t.Fatal("hiding changed the last day")
	}

	if shown := d.hide(t, cat.ID, false, ""); shown.HiddenReason != nil {
		t.Fatalf("shown cat = %+v", shown)
	}
	if events := d.catEvents(t, cat.ID); !slices.Equal(events, []string{"hidden:Unkind name", "shown:"}) {
		t.Fatalf("events = %v", events)
	}
	var notices int64
	requireNoError(t, d.DB.Model(&models.Notification{}).Count(&notices).Error)
	if notices != 1 {
		t.Fatalf("notifications = %d; showing sends none", notices)
	}
	// A cat that has left can still be hidden.
	d.now = d.now.Add(30 * day)
	requireNoError(t, set(true, "Late"))
}

func TestAdminCats_Price(t *testing.T) {
	d := newCatDesk(t)
	started, err := d.StartDonation(d.giver.ID, d.catRequest("Milo", false))
	requireNoError(t, err)
	for _, price := range []int64{1_000, 50_000_000, 90_000} {
		requireNoError(t, d.SetCatPrice(d.admin.ID, "lion", price))
	}
	requireNoError(t, d.SetCatPrice(d.admin.ID, "lotus", 70_000))
	for _, price := range []int64{0, -1, 999, 50_000_001} {
		requireErrorIs(t, d.SetCatPrice(d.admin.ID, "lion", price), ErrInvalid)
	}
	requireErrorIs(t, d.SetCatPrice(d.admin.ID, "unicorn", 70_000), ErrInvalid)

	shop, err := d.CatShop()
	requireNoError(t, err)
	if !slices.Equal(shop.Cats, []CatPriceItem{{"lion", 90_000}, {"lotus", 70_000}}) {
		t.Fatalf("prices = %v", shop.Cats)
	}
	stored, err := d.Donation(d.giver.ID, started.ID)
	requireNoError(t, err)
	if stored.Amount != 80_000 {
		t.Fatalf("amount of a started donation = %d", stored.Amount)
	}
}

func TestAdminDonations_List(t *testing.T) {
	d := newCatDesk(t)
	gift := StartDonationRequest{Kind: "gift", Amount: 30_000, Anonymous: true}
	finish := func(result string) uint {
		d.now = d.now.Add(time.Minute)
		donation, err := d.StartDonation(d.giver.ID, gift)
		requireNoError(t, err)
		if result != "" {
			requireNoError(t, d.FinishPayment(donation.ID, result))
		}
		return donation.ID
	}
	_, cat := d.cat(t, "Milo")
	pending, paid, cancelled, failed, deleted := finish(""), finish("paid"), finish("cancelled"), finish("failed"), finish("paid")
	_, err := d.DeleteDonation(d.admin.ID, deleted, "Mistake")
	requireNoError(t, err)

	for _, tc := range []struct {
		search, status string
		limit, offset  int
		want           []uint
		total          int
	}{
		{"", "", 0, 0, []uint{deleted, failed, cancelled, paid, pending, cat}, 6},
		{"", "", 2, 1, []uint{failed, cancelled}, 6},
		{"", "pending", 0, 0, []uint{pending}, 1},
		{"", "paid", 0, 0, []uint{paid, cat}, 2},
		{"", "cancelled", 0, 0, []uint{cancelled}, 1},
		{"", "failed", 0, 0, []uint{failed}, 1},
		{"", "deleted", 0, 0, []uint{deleted}, 1},
		{strconv.Itoa(int(failed)), "failed", 0, 0, []uint{failed}, 1},
		{strconv.Itoa(int(failed)), "paid", 0, 0, []uint{}, 0},
		{"milo", "", 0, 0, []uint{cat}, 1},
		{d.area.Name, "", 0, 0, []uint{cat}, 1},
		{d.city.Name, "", 0, 0, []uint{cat}, 1},
		{d.giver.DisplayName, "paid", 0, 0, []uint{paid, cat}, 2},
	} {
		rows, total, err := d.AdminDonations(d.admin.ID, tc.search, tc.status, tc.limit, tc.offset)
		requireNoError(t, err)
		ids := []uint{}
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		if !slices.Equal(ids, tc.want) || total != tc.total {
			t.Errorf("%q %q: donations = %v of %d; want %v of %d", tc.search, tc.status, ids, total, tc.want, tc.total)
		}
	}
	_, _, err = d.AdminDonations(d.admin.ID, "", "refunded", 0, 0)
	requireErrorIs(t, err, ErrInvalid)

	rows, _, err := d.AdminDonations(d.admin.ID, "", "deleted", 0, 0)
	requireNoError(t, err)
	if row := rows[0]; row.Person == nil || row.Person.ID != d.giver.ID || !row.Anonymous || row.Cat != nil ||
		row.Deleted == nil || row.Deleted.Reason != "Mistake" || row.Deleted.By != d.admin.DisplayName || row.Status != "paid" {
		t.Errorf("deleted donation = %+v", row)
	}

	// The record stays when the account goes.
	setPassword(t, d.DB, d.giver.ID)
	requireNoError(t, d.DeleteAccount(d.giver.ID, accountPassword))
	detail, err := d.AdminDonation(d.admin.ID, cat)
	requireNoError(t, err)
	if detail.Person != nil || detail.Cat != nil || detail.Amount != 80_000 {
		t.Errorf("donation of a deleted account = %+v", detail)
	}
}

func TestAdminDonations_Events(t *testing.T) {
	d := newCatDesk(t)
	started, err := d.StartDonation(d.giver.ID, d.catRequest("Milo", false))
	requireNoError(t, err)
	events := func(id uint) []string {
		t.Helper()
		detail, err := d.AdminDonation(d.admin.ID, id)
		requireNoError(t, err)
		list := []string{}
		for _, event := range detail.Events {
			by := "-"
			if event.By != nil {
				by = *event.By
			}
			list = append(list, event.What+"|"+by+"|"+event.Text+"|"+event.At.UTC().Format("15:04"))
		}
		return list
	}
	clock := func() string { return d.now.UTC().Format("15:04") }
	begin := "started|-||" + clock()
	if got := events(started.ID); !slices.Equal(got, []string{begin}) {
		t.Fatalf("events of a pending donation = %v", got)
	}

	admin := d.admin.DisplayName
	want := []string{begin}
	step := func(what, by, text string) {
		want = append(want, what+"|"+by+"|"+text+"|"+clock())
		d.now = d.now.Add(time.Minute)
	}
	d.now = d.now.Add(time.Minute)
	requireNoError(t, d.FinishPayment(started.ID, "paid"))
	step("paid", "-", "")
	_, err = d.AdminUpdateCat(d.admin.ID, started.Cat.ID, AdminCatChange{Name: ptr("Leo")})
	requireNoError(t, err)
	step("changed", admin, "Leo")
	d.hide(t, started.Cat.ID, true, "Why")
	step("hidden", admin, "Why")
	d.hide(t, started.Cat.ID, false, "")
	step("shown", admin, "")
	_, err = d.DeleteDonation(d.admin.ID, started.ID, "Mistake")
	requireNoError(t, err)
	step("deleted", admin, "Mistake")
	if got := events(started.ID); !slices.Equal(got, want) {
		t.Fatalf("events = %v; want %v", got, want)
	}

	gift := d.give(t, d.giver, StartDonationRequest{Kind: "gift", Amount: 30_000})
	if got := events(gift.ID); !slices.Equal(got, []string{"started|-||" + clock(), "paid|-||" + clock()}) {
		t.Fatalf("events of a gift = %v", got)
	}
	_, err = d.AdminDonation(d.admin.ID, 999_999)
	requireErrorIs(t, err, ErrNotFound)
}

func TestAdminDonations_Delete(t *testing.T) {
	d := newCatDesk(t)
	remove := func(id uint) AdminDonationDetail {
		t.Helper()
		detail, err := d.DeleteDonation(d.admin.ID, id, " Mistake ")
		requireNoError(t, err)
		if detail.Deleted == nil || detail.Deleted.Reason != "Mistake" {
			t.Fatalf("donation = %+v", detail)
		}
		return detail
	}
	cat, first := d.cat(t, "Milo")
	extend := d.give(t, d.giver, StartDonationRequest{Kind: "extend", CatID: cat.ID, Days: 30})
	gift := d.give(t, d.giver, StartDonationRequest{Kind: "gift", Amount: 30_000})
	unpaid, err := d.StartDonation(d.giver.ID, StartDonationRequest{Kind: "extend", CatID: cat.ID, Days: 90})
	requireNoError(t, err)
	d.now = d.now.Add(day)

	_, err = d.DeleteDonation(d.admin.ID, extend.ID, "")
	requireErrorIs(t, err, ErrInvalid)
	remove(extend.ID)
	if got := d.stored(t, cat.ID); !got.EndsAt.Equal(*cat.EndsAt) {
		t.Fatalf("last day = %v; want %v without the added days", got.EndsAt, cat.EndsAt)
	}
	_, err = d.DeleteDonation(d.admin.ID, extend.ID, "Again")
	requireErrorIs(t, err, ErrConflict)

	remove(unpaid.ID)
	requireNoError(t, d.FinishPayment(unpaid.ID, "paid"))
	if got := d.stored(t, cat.ID); !got.EndsAt.Equal(*cat.EndsAt) {
		t.Fatal("a donation that was never paid, or paid after it was deleted, changed the last day")
	}

	if detail := remove(first); !detail.Cat.EndsAt.Equal(d.now) {
		t.Fatalf("last day = %v; want now", detail.Cat.EndsAt)
	}
	remove(gift.ID)
	told := d.notices(t, d.giver.ID, "donation_deleted")
	if len(told) != 4 || told[0].Text != "Mistake" || *told[0].NeighborhoodID != d.area.ID || told[3].NeighborhoodID != nil {
		t.Fatalf("notifications = %+v", told)
	}
	friends, err := d.CatFriends()
	requireNoError(t, err)
	if len(friends.People) != 0 {
		t.Fatalf("still thanked for deleted donations: %+v", friends.People)
	}

	// A cat that has left does not come back, or leave later.
	old, oldID := d.cat(t, "Old")
	d.now = d.now.Add(30 * day)
	remove(oldID)
	if got := d.stored(t, old.ID); !got.EndsAt.Equal(*old.EndsAt) {
		t.Fatalf("last day moved from %v to %v", old.EndsAt, got.EndsAt)
	}
	_, err = d.DeleteDonation(d.admin.ID, 999_999, "Why")
	requireErrorIs(t, err, ErrNotFound)
}

// The giver adds time while two admins delete the donation that brought the cat.
func TestAdminDonations_DeleteConcurrently(t *testing.T) {
	d := newCatDesk(t)
	for range 8 {
		user := testutil.User(t, d.DB)
		donation := d.give(t, user, d.catRequest("Milo", false))
		extend, err := d.StartDonation(user.ID, StartDonationRequest{Kind: "extend", CatID: donation.Cat.ID, Days: 7})
		requireNoError(t, err)
		remove := func(s *Service) error { _, err := s.DeleteDonation(d.admin.ID, donation.ID, "Mistake"); return err }
		errs := together(t, d.DB, remove, remove,
			func(s *Service) error { return s.FinishPayment(extend.ID, "paid") },
			func(s *Service) error {
				_, err := s.AdminUpdateCat(d.owner.ID, donation.Cat.ID, AdminCatChange{Hidden: ptr(true), Reason: "Why"})
				return err
			})
		if (errs[0] == nil) == (errs[1] == nil) || !errors.Is(errors.Join(errs[0], errs[1]), ErrConflict) {
			t.Fatalf("two deletions = %v, %v; want one conflict", errs[0], errs[1])
		}
		requireNoError(t, errs[2])
		requireNoError(t, errs[3])
		requireNoError(t, d.DB.Exec("UPDATE cats SET ends_at = now() - interval '9 years'").Error)
	}
}

func TestAdminIncome(t *testing.T) {
	d := newCatDesk(t)
	d.now = time.Date(2026, 11, 30, 23, 59, 0, 0, time.UTC)
	gift := func(amount int64) uint {
		return d.give(t, d.giver, StartDonationRequest{Kind: "gift", Amount: amount}).ID
	}
	gift(20_000)
	// Started in November and paid in December.
	late, err := d.StartDonation(d.giver.ID, StartDonationRequest{Kind: "gift", Amount: 30_000})
	requireNoError(t, err)
	d.now = d.now.Add(time.Minute)
	requireNoError(t, d.FinishPayment(late.ID, "paid"))
	cat, catDonation := d.cat(t, "Milo")
	d.hide(t, cat.ID, true, "Why")
	_, err = d.StartDonation(d.giver.ID, StartDonationRequest{Kind: "gift", Amount: 40_000})
	requireNoError(t, err)

	want := Income{ThisMonth: 110_000, Total: 130_000, Gifts: 50_000, Cats: 1}
	income, err := d.Income(d.admin.ID)
	requireNoError(t, err)
	if income != want {
		t.Fatalf("income = %+v; want %+v", income, want)
	}
	_, err = d.DeleteDonation(d.admin.ID, catDonation, "Mistake")
	requireNoError(t, err)
	want.Cats = 0
	if income, err = d.Income(d.admin.ID); err != nil || income != want {
		t.Fatalf("income after deleting = %+v, %v; want %+v", income, err, want)
	}
}

func (d *catDesk) report(t *testing.T, user models.User, catID uint) models.Report {
	t.Helper()
	requireNoError(t, d.ReportCat(user.ID, catID, "Unkind name", ""))
	var report models.Report
	requireNoError(t, d.DB.Where("reporter_id = ? AND cat_id = ?", user.ID, catID).First(&report).Error)
	return report
}

func TestResolve_CatReport(t *testing.T) {
	d := newCatDesk(t)
	elsewhere := testutil.City(t, d.DB, "open")
	reviewer := testutil.Admin(t, d.DB, testutil.AdminGrantSpec{PermissionKey: PermReportsReview, GrantedByID: d.owner.ID, CityID: &d.city.ID})
	stranger := testutil.Admin(t, d.DB,
		testutil.AdminGrantSpec{PermissionKey: PermReportsReview, GrantedByID: d.owner.ID, CityID: &elsewhere.ID},
		testutil.AdminGrantSpec{PermissionKey: PermDonationsManage, GrantedByID: d.owner.ID})
	cat, _ := d.cat(t, "Milo")
	other, _ := d.cat(t, "Leo")
	a, b := testutil.User(t, d.DB), testutil.User(t, d.DB)
	first, second, unrelated := d.report(t, a, cat.ID), d.report(t, b, cat.ID), d.report(t, a, other.ID)
	status := func(id uint) string {
		var report models.Report
		requireNoError(t, d.DB.First(&report, id).Error)
		return report.Status
	}

	items, total, err := d.Reports(reviewer.ID, ReportQuery{Kind: "cat", Search: "milo"})
	requireNoError(t, err)
	if total != 2 || items[0].Cat == nil || items[0].Cat.ID != cat.ID || items[0].OpenReports != 2 || items[0].User != nil || items[0].Content != nil {
		t.Fatalf("reports = %d, %+v", total, items)
	}
	if _, total, err = d.Reports(stranger.ID, ReportQuery{}); err != nil || total != 0 {
		t.Fatalf("reports in another city = %d, %v", total, err)
	}

	requireErrorIs(t, d.Resolve(stranger.ID, first.ID, true), ErrNotAllowed)
	requireNoError(t, d.Resolve(reviewer.ID, first.ID, true))
	if got := d.stored(t, cat.ID); got.HiddenReason == nil || *got.HiddenReason != "Unkind name" {
		t.Fatalf("cat = %+v; want it hidden", got)
	}
	if status(second.ID) != "upheld" || status(unrelated.ID) != "open" || d.stored(t, other.ID).HiddenReason != nil {
		t.Fatal("the decision must answer the reports about this cat, and no others")
	}
	if told := d.notices(t, d.giver.ID, "cat_hidden"); len(told) != 1 || told[0].Text != "Unkind name" {
		t.Fatalf("the owner heard %+v", told)
	}
	for _, user := range []models.User{a, b} {
		if told := d.notices(t, user.ID, "report_upheld"); len(told) != 1 || told[0].Text != "Milo" || *told[0].NeighborhoodID != d.area.ID {
			t.Fatalf("a reporter heard %+v", told)
		}
	}

	requireNoError(t, d.Resolve(reviewer.ID, first.ID, false))
	if d.stored(t, cat.ID).HiddenReason != nil {
		t.Fatal("the cat is still hidden")
	}
	if len(d.notices(t, a.ID, "report_dismissed")) != 1 || len(d.notices(t, b.ID, "report_dismissed")) != 0 {
		t.Fatal("a changed decision tells only the person of that report")
	}
	if events := d.catEvents(t, cat.ID); !slices.Equal(events, []string{"hidden:Unkind name", "shown:"}) {
		t.Fatalf("events = %v", events)
	}

	// A cat that is hidden already keeps its reason.
	d.hide(t, other.ID, true, "First reason")
	requireNoError(t, d.Resolve(reviewer.ID, unrelated.ID, true))
	if got := d.stored(t, other.ID); *got.HiddenReason != "First reason" || len(d.catEvents(t, other.ID)) != 1 {
		t.Fatalf("cat = %+v", got)
	}

	// Nobody but the owner of the site decides about their own cat, or sees who reported it.
	mine := d.give(t, reviewer, d.catRequest("Mine", true))
	own := d.report(t, a, mine.Cat.ID)
	if _, total, err := d.Reports(reviewer.ID, ReportQuery{}); err != nil || total != 0 {
		t.Fatalf("reports about their own cat = %d, %v", total, err)
	}
	requireErrorIs(t, d.Resolve(reviewer.ID, own.ID, false), ErrNotAllowed)
	city, err := d.Stats(d.owner.ID, &d.city.ID)
	requireNoError(t, err)
	if city.OpenReports != 1 {
		t.Fatalf("open reports of the city = %d; want 1", city.OpenReports)
	}
	requireNoError(t, d.Resolve(d.owner.ID, own.ID, false))
}

func TestActivity_Cats(t *testing.T) {
	d := newCatDesk(t)
	cat, donation := d.cat(t, "Milo")
	_, err := d.AdminUpdateCat(d.admin.ID, cat.ID, AdminCatChange{Name: ptr("Leo")})
	requireNoError(t, err)
	d.hide(t, cat.ID, true, "Secret reason")
	d.hide(t, cat.ID, false, "")
	report := d.report(t, testutil.User(t, d.DB), cat.ID)
	requireNoError(t, d.Resolve(d.owner.ID, report.ID, true))
	requireNoError(t, d.Resolve(d.owner.ID, report.ID, false))
	_, err = d.DeleteDonation(d.admin.ID, donation, "Mistake")
	requireNoError(t, err)

	rows, err := d.Activity(d.owner.ID)
	requireNoError(t, err)
	got := []string{}
	for _, row := range rows {
		if row.CitySlug != nil || row.NeighborhoodSlug != nil {
			t.Errorf("%s has a place", row.Action)
		}
		got = append(got, row.Action+":"+row.Target+":"+row.Actor)
	}
	admin, owner := d.admin.DisplayName, d.owner.DisplayName
	want := []string{
		"deleted_donation:" + strconv.Itoa(int(donation)) + ":" + admin, "dismissed:Leo:" + owner, "hidden:Leo:" + owner,
		"shown:Leo:" + admin, "hidden:Leo:" + admin, "changed:Leo:" + admin,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("activity = %v; want %v", got, want)
	}
}

// A failure at the end leaves nothing behind.
func TestAdminCats_RollBack(t *testing.T) {
	d := newCatDesk(t)
	cat, donation := d.cat(t, "Milo")
	requireNoError(t, d.DB.Callback().Create().Before("gorm:create").Register("fail_log", func(tx *gorm.DB) {
		if tx.Statement.Table == "moderation_actions" {
			_ = tx.AddError(errors.New("no log"))
		}
	}))
	if _, err := d.AdminUpdateCat(d.admin.ID, cat.ID, AdminCatChange{Name: ptr("Leo")}); err == nil {
		t.Error("the change did not fail")
	}
	if _, err := d.DeleteDonation(d.admin.ID, donation, "Why"); err == nil {
		t.Error("the deletion did not fail")
	}
	detail, err := d.AdminDonation(d.admin.ID, donation)
	requireNoError(t, err)
	if detail.Deleted != nil || detail.Cat.Name != "Milo" || !detail.Cat.EndsAt.Equal(*cat.EndsAt) || len(detail.Events) != 2 {
		t.Errorf("donation = %+v", detail)
	}
}
