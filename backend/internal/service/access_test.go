package service

import (
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func TestRole_Each(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx)
	user := testutil.User(t, tx)

	cases := []struct {
		name   string
		userID uint
		want   Role
	}{
		{"owner", owner.ID, RoleOwner},
		{"admin", admin.ID, RoleAdmin},
		{"user", user.ID, RoleUser},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			access, err := s.Access(tc.userID)
			requireNoError(t, err)
			if access.Role != tc.want {
				t.Fatalf("role = %q; want %q", access.Role, tc.want)
			}
		})
	}

	// Guest is represented by no session; Access requires a known user.
	_, err := s.Access(0)
	requireErrorIs(t, err, ErrInvalid)
}

func TestAccess_BannedOrRemovedAdmin(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")

	banned := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermContentModerate,
		GrantedByID:   owner.ID,
		CityID:        &city.ID,
	})
	testutil.Ban(t, tx, banned, nil)

	removed := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermReportsReview,
		GrantedByID:   owner.ID,
	})
	removedAt := testNow.Add(-time.Hour)
	if err := tx.Model(&models.User{}).Where("id = ?", removed.ID).Update("removed_at", removedAt).Error; err != nil {
		t.Fatalf("remove admin: %v", err)
	}

	t.Run("banned admin has no permissions", func(t *testing.T) {
		access, err := s.Access(banned.ID)
		requireNoError(t, err)
		if access.Role != RoleAdmin {
			t.Fatalf("role = %q; want admin", access.Role)
		}
		if len(access.Permissions) != 0 {
			t.Fatalf("permissions = %+v; want none", access.Permissions)
		}
	})

	t.Run("removed admin has no permissions", func(t *testing.T) {
		access, err := s.Access(removed.ID)
		requireNoError(t, err)
		if access.Role != RoleUser {
			t.Fatalf("role = %q; want user (removed admin)", access.Role)
		}
		if len(access.Permissions) != 0 {
			t.Fatalf("permissions = %+v; want none", access.Permissions)
		}
	})
}

func TestAccess_RevokedGrantAppliesImmediately(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermContentModerate,
		GrantedByID:   owner.ID,
	})

	before, err := s.Access(admin.ID)
	requireNoError(t, err)
	if !before.HasPermission(PermContentModerate) {
		t.Fatalf("expected global content.moderate before revoke, got %+v", before.Permissions)
	}

	// Revoke the grant directly (simulating another request/process) and ensure
	// the next Access() call sees the change immediately (no cache).
	now := s.Now()
	res := tx.Model(&models.AdminGrant{}).
		Where("admin_id = ? AND revoked_at IS NULL", admin.ID).
		Update("revoked_at", now)
	requireNoError(t, res.Error)
	if res.RowsAffected == 0 {
		t.Fatal("no grant revoked")
	}

	after, err := s.Access(admin.ID)
	requireNoError(t, err)
	if after.HasPermission(PermContentModerate) {
		t.Fatalf("permission still present after revoke: %+v", after.Permissions)
	}
	if len(after.Permissions) != 0 {
		t.Fatalf("permissions = %+v; want none", after.Permissions)
	}
}

func TestAccess_OwnerHasAllPermissions(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)

	access, err := s.Access(owner.ID)
	requireNoError(t, err)
	if access.Role != RoleOwner {
		t.Fatalf("role = %q; want owner", access.Role)
	}
	// All known permissions, platform-wide.
	want := allPermissionKeys()
	if len(access.Permissions) != len(want) {
		t.Fatalf("permissions count = %d; want %d (%+v)", len(access.Permissions), len(want), access.Permissions)
	}
	seen := map[string]bool{}
	for _, p := range access.Permissions {
		if p.CityID != nil {
			t.Fatalf("owner permission %q unexpectedly city-scoped: %v", p.Key, *p.CityID)
		}
		seen[p.Key] = true
	}
	for _, k := range want {
		if !seen[k] {
			t.Fatalf("missing owner permission %q", k)
		}
	}
}

func TestAccess_CityScopedPermissionsReported(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")
	admin := testutil.Admin(t, tx,
		testutil.AdminGrantSpec{PermissionKey: PermContentModerate, GrantedByID: owner.ID, CityID: &cityA.ID},
		testutil.AdminGrantSpec{PermissionKey: PermContentModerate, GrantedByID: owner.ID, CityID: &cityB.ID},
		testutil.AdminGrantSpec{PermissionKey: PermStatsView, GrantedByID: owner.ID}, // global
	)

	access, err := s.Access(admin.ID)
	requireNoError(t, err)
	if access.Role != RoleAdmin {
		t.Fatalf("role = %q; want admin", access.Role)
	}
	// Should include two city-scoped content.moderate grants and one global stats.view.
	var gotModerationCities []uint
	gotGlobalStats := false
	for _, p := range access.Permissions {
		if p.Key == PermContentModerate && p.CityID != nil {
			gotModerationCities = append(gotModerationCities, *p.CityID)
		}
		if p.Key == PermStatsView && p.CityID == nil {
			gotGlobalStats = true
		}
	}
	if len(gotModerationCities) != 2 || gotModerationCities[0] != cityA.ID || gotModerationCities[1] != cityB.ID {
		t.Fatalf("moderation city scopes = %v; want [%d %d]", gotModerationCities, cityA.ID, cityB.ID)
	}
	if !gotGlobalStats {
		t.Fatalf("expected global stats.view grant, got %+v", access.Permissions)
	}
	// City-scoped permission must NOT count as platform-wide.
	if access.HasPermission(PermContentModerate) {
		t.Fatalf("city-scoped content.moderate should not satisfy platform-wide check")
	}
	if !access.HasPermission(PermStatsView) {
		t.Fatalf("global stats.view should satisfy platform-wide check")
	}
}
