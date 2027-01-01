package service

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ownerSeedPermissions = []string{
	PermNeighborhoodsManage,
	PermContentModerate,
	PermReportsReview,
	PermStatsView,
	PermCitiesManage,
	PermUsersView,
	PermUsersBan,
	PermSafetyManage,
	PermSettingsManage,
	PermAdminsManage,
}

func assertSeedPermissions(t *testing.T, tx *gorm.DB) {
	t.Helper()
	var permissions []models.Permission
	if err := tx.Model(&models.Permission{}).Order("key ASC").Find(&permissions).Error; err != nil {
		t.Fatalf("load permissions: %v", err)
	}
	if len(permissions) != len(ownerSeedPermissions) {
		t.Fatalf("permission rows = %d; want exactly %d", len(permissions), len(ownerSeedPermissions))
	}
	want := make(map[string]bool, len(ownerSeedPermissions))
	for _, key := range ownerSeedPermissions {
		want[key] = true
	}
	for _, permission := range permissions {
		if !want[permission.Key] {
			t.Errorf("unexpected permission %q", permission.Key)
		}
		delete(want, permission.Key)
	}
	if len(want) != 0 {
		t.Errorf("missing permissions: %v", want)
	}
}

func TestSeedOwner_CreatesOwner(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	password := "OwnerSeedPassword123!"

	owner, err := s.SeedOwner("owner@example.test", password)
	requireNoError(t, err)
	if owner.ID == 0 || !owner.IsAdmin || owner.IsOwner == nil || !*owner.IsOwner ||
		!owner.IsVerified || owner.AppointedAt == nil {
		t.Fatalf("owner fields not initialized: %+v", owner)
	}
	if owner.PasswordHash != "" {
		t.Fatal("SeedOwner returned a password hash")
	}
	loggedIn, err := s.Authenticate(owner.Email, password)
	requireNoError(t, err)
	if loggedIn.ID != owner.ID || loggedIn.PasswordHash != "" {
		t.Fatalf("Authenticate returned unexpected owner: %+v", loggedIn)
	}

	var stored models.User
	requireNoError(t, tx.First(&stored, owner.ID).Error)
	if stored.PasswordHash == "" || stored.PasswordHash == password {
		t.Fatal("stored password is empty or plaintext")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)); err != nil {
		t.Fatalf("stored password is not a matching bcrypt hash: %v", err)
	}
	assertSeedPermissions(t, tx)
}

func TestSeedOwner_Twice(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	firstPassword := "FirstOwnerPassword123!"
	secondPassword := "DifferentOwnerPassword456!"

	first, err := s.SeedOwner("owner@example.test", firstPassword)
	requireNoError(t, err)
	var before models.User
	requireNoError(t, tx.First(&before, first.ID).Error)
	var usersBefore, permissionsBefore int64
	requireNoError(t, tx.Model(&models.User{}).Count(&usersBefore).Error)
	requireNoError(t, tx.Model(&models.Permission{}).Count(&permissionsBefore).Error)

	second, err := s.SeedOwner("owner@example.test", secondPassword)
	requireNoError(t, err)
	if second.ID != first.ID || second.PasswordHash != "" {
		t.Fatalf("second seed result = %+v; want same owner and blank hash", second)
	}
	var after models.User
	requireNoError(t, tx.First(&after, first.ID).Error)
	var usersAfter, permissionsAfter int64
	requireNoError(t, tx.Model(&models.User{}).Count(&usersAfter).Error)
	requireNoError(t, tx.Model(&models.Permission{}).Count(&permissionsAfter).Error)
	if usersAfter != usersBefore || permissionsAfter != permissionsBefore {
		t.Fatalf("counts changed: users %d->%d, permissions %d->%d", usersBefore, usersAfter, permissionsBefore, permissionsAfter)
	}
	if after.PasswordHash != before.PasswordHash || after.IsAdmin != before.IsAdmin ||
		after.IsOwner == nil || before.IsOwner == nil || *after.IsOwner != *before.IsOwner ||
		after.IsVerified != before.IsVerified || after.AppointedAt == nil || before.AppointedAt == nil ||
		!after.AppointedAt.Equal(*before.AppointedAt) {
		t.Fatalf("second seed changed owner fields: before=%+v after=%+v", before, after)
	}
	if _, err := s.Authenticate("owner@example.test", secondPassword); err == nil {
		t.Fatal("second seed replaced the existing owner's password")
	}
	assertSeedPermissions(t, tx)

	// The email in the settings no longer matters once an owner exists.
	other, err := s.SeedOwner("another-owner@example.test", "AnotherValidPassword123!")
	requireNoError(t, err)
	if other.ID != first.ID || other.Email != "owner@example.test" {
		t.Fatalf("seed with another email returned %+v; want the existing owner", other)
	}
}

func TestSeedOwner_InvalidPassword(t *testing.T) {
	for i, password := range []string{"", "short7!", strings.Repeat("x", 73)} {
		t.Run([]string{"empty", "too_short", "too_long"}[i], func(t *testing.T) {
			tx := testDB(t)
			s := testService(tx)
			_, err := s.SeedOwner("owner@example.test", password)
			requireErrorIs(t, err, ErrInvalid)
			if password != "" && err != nil && strings.Contains(err.Error(), password) {
				t.Fatal("error text exposed the password")
			}
			var users, permissions int64
			requireNoError(t, tx.Model(&models.User{}).Count(&users).Error)
			requireNoError(t, tx.Model(&models.Permission{}).Count(&permissions).Error)
			if users != 0 || permissions != 0 {
				t.Fatalf("invalid seed left rows: users=%d permissions=%d", users, permissions)
			}
		})
	}
}

func TestSeedOwner_InvalidEmail(t *testing.T) {
	for i, email := range []string{"", "   ", "not-an-email"} {
		t.Run([]string{"missing", "blank", "malformed"}[i], func(t *testing.T) {
			tx := testDB(t)
			s := testService(tx)
			password := "OwnerSeedPassword123!"
			_, err := s.SeedOwner(email, password)
			requireErrorIs(t, err, ErrInvalid)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), "email") {
				t.Fatalf("error = %v; want a clear email validation message", err)
			}
			if strings.Contains(err.Error(), password) {
				t.Fatal("error text exposed the password")
			}
			var users, permissions int64
			requireNoError(t, tx.Model(&models.User{}).Count(&users).Error)
			requireNoError(t, tx.Model(&models.Permission{}).Count(&permissions).Error)
			if users != 0 || permissions != 0 {
				t.Fatalf("invalid email seed left rows: users=%d permissions=%d", users, permissions)
			}
		})
	}
}

func TestSeedOwner_EmailTaken(t *testing.T) {
	t.Run("ordinary user", func(t *testing.T) {
		tx := testDB(t)
		s := testService(tx)
		existing := testutil.User(t, tx)
		existing.Email = "taken@example.test"
		requireNoError(t, tx.Save(&existing).Error)
		before := existing
		var permissionsBefore int64
		requireNoError(t, tx.Model(&models.Permission{}).Count(&permissionsBefore).Error)

		password := "OwnerSeedPassword123!"
		_, err := s.SeedOwner(existing.Email, password)
		requireErrorIs(t, err, ErrConflict)
		if err != nil && strings.Contains(err.Error(), password) {
			t.Fatal("error text exposed the password")
		}
		var after models.User
		requireNoError(t, tx.First(&after, existing.ID).Error)
		var permissionsAfter int64
		requireNoError(t, tx.Model(&models.Permission{}).Count(&permissionsAfter).Error)
		if after.Email != before.Email || after.PasswordHash != before.PasswordHash || after.IsAdmin != before.IsAdmin ||
			after.IsOwner != nil || after.IsVerified != before.IsVerified || permissionsAfter != permissionsBefore {
			t.Fatalf("existing user or permissions changed: before=%+v after=%+v permissions=%d->%d", before, after, permissionsBefore, permissionsAfter)
		}
	})
}

var seededTables = []any{
	&models.User{},
	&models.Permission{},
	&models.ScoringSetting{},
	&models.City{},
	&models.Neighborhood{},
	&models.SafetyDimension{},
	&models.SafetyOption{},
	&models.CatPrice{},
}

func seedCounts(t *testing.T, tx *gorm.DB) []int64 {
	t.Helper()
	counts := make([]int64, len(seededTables))
	for i, table := range seededTables {
		requireNoError(t, tx.Model(table).Count(&counts[i]).Error)
	}
	return counts
}

func TestSeed_InitialData(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, err := s.Seed("owner@example.test", "OwnerSeedPassword123!")
	requireNoError(t, err)

	if got, want := seedCounts(t, tx), []int64{1, 10, 7, 3, 689, 4, 15, 8}; !slices.Equal(got, want) {
		t.Fatalf("row counts = %v; want %v", got, want)
	}

	wantSettings := map[string]float64{
		"trust_max": 3, "half_life_days": 180, "min_ratings": 3, "min_confirmations": 3,
		"ban_base_days": 1, "max_timed_bans": 5, "min_karma_to_apply": 100,
	}
	var settings []models.ScoringSetting
	requireNoError(t, tx.Find(&settings).Error)
	for _, setting := range settings {
		want, known := wantSettings[setting.Key]
		if !known || setting.Value != want || setting.Description == "" {
			t.Errorf("unexpected setting %+v; want value %v", setting, want)
		}
	}

	dimensions, err := s.Dimensions()
	requireNoError(t, err)
	var got []string
	for i, dimension := range dimensions {
		if dimension.SortOrder != i+1 {
			t.Errorf("sort order of %s = %d; want %d", dimension.Key, dimension.SortOrder, i+1)
		}
		got = append(got, fmt.Sprintf("%s|%s|%t", dimension.Key, dimension.Label, dimension.IsRequired))
		for j, option := range dimension.Options {
			if option.SortOrder != j+1 {
				t.Errorf("sort order of %s = %d; want %d", option.Key, option.SortOrder, j+1)
			}
			got = append(got, "- "+option.Key+"|"+option.Label)
		}
	}
	want := []string{
		"what|What is the problem?|true",
		"- theft|Theft or pickpocketing",
		"- robbery|Robbery or threats",
		"- harassment|Harassment",
		"- disorder|Fights or disorder",
		"- poor_lighting|Poor lighting",
		"- traffic|Dangerous traffic",
		"who|Who is most at risk?|false",
		"- women|Women",
		"- alone|People on their own",
		"- visitors|Visitors and tourists",
		"- children|Children and teenagers",
		"when|When does it happen?|false",
		"- day|Daytime",
		"- night|After dark",
		"level|How serious is it?|true",
		"- low|Be aware",
		"- medium|Take care",
		"- high|Avoid if possible",
	}
	if !slices.Equal(got, want) {
		t.Errorf("safety options:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestSeed_Twice(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	password := "OwnerSeedPassword123!"
	owner, err := s.Seed("owner@example.test", password)
	requireNoError(t, err)
	before := seedCounts(t, tx)

	// Changes an admin could make between the two runs.
	requireNoError(t, s.SaveSetting(owner.ID, "min_ratings", 5))

	areas, err := s.MapAreas("")
	requireNoError(t, err)
	area := areas[0].Neighborhood
	area.Name, area.Description = "Renamed Place", "Changed by an admin"
	requireNoError(t, s.SaveNeighborhood(owner.ID, &area))

	var city models.City
	requireNoError(t, tx.First(&city, area.CityID).Error)
	city.Name, city.Status = "Renamed City", "locked"
	requireNoError(t, s.SaveCity(owner.ID, &city))

	dimensions, err := s.Dimensions()
	requireNoError(t, err)
	option := dimensions[0].Options[0]
	option.Label, option.IsActive = "Changed label", false
	requireNoError(t, s.SaveOption(owner.ID, &option))

	again, err := s.Seed("owner@example.test", password)
	requireNoError(t, err)
	if again.ID != owner.ID {
		t.Errorf("owner id = %d; want %d", again.ID, owner.ID)
	}
	if after := seedCounts(t, tx); !slices.Equal(after, before) {
		t.Fatalf("row counts changed: %v -> %v", before, after)
	}

	value, err := s.setting(tx, "min_ratings")
	requireNoError(t, err)
	if value != 5 {
		t.Errorf("min_ratings = %v; want the changed value 5", value)
	}
	var storedArea models.Neighborhood
	requireNoError(t, tx.First(&storedArea, area.ID).Error)
	if storedArea.Description != area.Description || storedArea.Name != area.Name {
		t.Errorf("neighborhood = %q, %q; want the changed name and description", storedArea.Name, storedArea.Description)
	}
	var storedCity models.City
	requireNoError(t, tx.First(&storedCity, city.ID).Error)
	if storedCity.Name != city.Name || storedCity.Status != city.Status {
		t.Errorf("city = %+v; want the changed name and status", storedCity)
	}
	var storedOption models.SafetyOption
	requireNoError(t, tx.First(&storedOption, option.ID).Error)
	if storedOption.Label != option.Label || storedOption.IsActive {
		t.Errorf("option = %+v; want the changed label, inactive", storedOption)
	}
}

func TestSeed_AddsMissing(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	password := "OwnerSeedPassword123!"
	_, err := s.Seed("owner@example.test", password)
	requireNoError(t, err)
	before := seedCounts(t, tx)

	requireNoError(t, tx.Where("key = ?", "trust_max").Delete(&models.ScoringSetting{}).Error)
	requireNoError(t, tx.Where("key = ?", "theft").Delete(&models.SafetyOption{}).Error)

	_, err = s.Seed("owner@example.test", password)
	requireNoError(t, err)
	if after := seedCounts(t, tx); !slices.Equal(after, before) {
		t.Fatalf("row counts = %v; want the missing rows back: %v", after, before)
	}
}

func TestSeed_FailureLeavesNothing(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	// The options are created last, so everything before them must be undone.
	requireNoError(t, tx.Exec("ALTER TABLE safety_options RENAME TO safety_options_hidden").Error)

	if _, err := s.Seed("owner@example.test", "OwnerSeedPassword123!"); err == nil {
		t.Fatal("Seed succeeded without the safety_options table")
	}

	requireNoError(t, tx.Exec("ALTER TABLE safety_options_hidden RENAME TO safety_options").Error)
	if got := seedCounts(t, tx); !slices.Equal(got, make([]int64, len(seededTables))) {
		t.Fatalf("failed seed left rows: %v", got)
	}
}

func TestSeed_RealCities(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, err := s.Seed("owner@example.test", "OwnerSeedPassword123!")
	requireNoError(t, err)

	for _, want := range []struct {
		slug, name  string
		lat, lng    float64
		total, open int64
	}{
		{"tehran", "Tehran", 35.7, 51.389, 372, 40},
		{"hamedan", "Hamedan", 34.798, 48.515, 122, 30},
		{"shiraz", "Shiraz", 29.61, 52.531, 195, 35},
	} {
		var city models.City
		requireNoError(t, tx.Where("slug = ?", want.slug).First(&city).Error)
		if city.Name != want.name || city.Status != statusOpen || city.CenterLat == nil || *city.CenterLat != want.lat ||
			city.CenterLng == nil || *city.CenterLng != want.lng {
			t.Errorf("city %s = %+v; want %+v", want.slug, city, want)
		}
		var total, open int64
		requireNoError(t, tx.Model(&models.Neighborhood{}).Where("city_id = ?", city.ID).Count(&total).Error)
		requireNoError(t, tx.Model(&models.Neighborhood{}).Where("city_id = ? AND status = ?", city.ID, statusOpen).Count(&open).Error)
		if total != want.total || open != want.open {
			t.Errorf("%s has %d places, %d open; want %d and %d", want.slug, total, open, want.total, want.open)
		}
	}

	// Two places share this name, so both carry their district.
	for slug, want := range map[string]string{"aghdasieh-1": "Aghdasieh (District 1)", "aghdasieh-20": "Aghdasieh (District 20)", "bazaar": "Bazaar"} {
		var place models.Neighborhood
		requireNoError(t, tx.Where("slug = ?", slug).First(&place).Error)
		if place.Name != want {
			t.Errorf("name of %s = %q; want %q", slug, place.Name, want)
		}
	}
}

func TestSeed_KeepsDeletedNeighborhoods(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, err := s.Seed("owner@example.test", "OwnerSeedPassword123!")
	requireNoError(t, err)
	var place models.Neighborhood
	requireNoError(t, tx.Where("slug = ?", "tajrish").First(&place).Error)
	requireNoError(t, s.DeleteNeighborhood(owner.ID, place.ID))

	_, err = s.Seed("owner@example.test", "OwnerSeedPassword123!")
	requireNoError(t, err)
	var count int64
	requireNoError(t, tx.Model(&models.Neighborhood{}).Where("slug = ?", "tajrish").Count(&count).Error)
	if count != 0 {
		t.Error("a deleted neighborhood came back")
	}
}

func TestSeed_FillsEmptyCity(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	requireNoError(t, tx.Create(&models.City{Name: "Tehran", Slug: "tehran", Status: statusLocked}).Error)
	_, err := s.Seed("owner@example.test", "OwnerSeedPassword123!")
	requireNoError(t, err)
	var city models.City
	requireNoError(t, tx.Where("slug = ?", "tehran").First(&city).Error)
	var places int64
	requireNoError(t, tx.Model(&models.Neighborhood{}).Where("city_id = ?", city.ID).Count(&places).Error)
	if places != 372 || city.Status != statusLocked {
		t.Errorf("city has %d places and is %s; want 372 and still locked", places, city.Status)
	}
}

func TestSeed_OwnerChangedEmail(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	password := "OwnerSeedPassword123!"
	owner, err := s.Seed("owner@example.test", password)
	requireNoError(t, err)
	requireNoError(t, tx.Model(&models.User{}).Where("id = ?", owner.ID).Update("email", "moved@example.test").Error)

	again, err := s.Seed("owner@example.test", password)
	requireNoError(t, err)
	if again.ID != owner.ID || again.Email != "moved@example.test" {
		t.Errorf("owner = %+v; want the same one with the new email", again)
	}
	if got := seedCounts(t, tx)[0]; got != 1 {
		t.Errorf("users = %d; want 1", got)
	}
}
