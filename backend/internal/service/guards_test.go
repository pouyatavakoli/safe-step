package service

import (
	"errors"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

// These integration tests use the validated, disposable PostgreSQL test database
// provided by testutil.NewDB. Never use a development/production database.
// Capture a stable test clock near fixture creation to avoid date-dependent bans.
var testNow = time.Now().UTC().Truncate(time.Second)

func testDB(t *testing.T) *gorm.DB {
	t.Helper()

	// Reuse the project's safety checks and schema initialization.
	db := testutil.NewDB(t)
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin test transaction: %v", tx.Error)
	}
	t.Cleanup(func() {
		if err := tx.Rollback().Error; err != nil {
			t.Errorf("rollback test transaction: %v", err)
		}
	})
	return tx
}

func testService(tx *gorm.DB) *Service {
	s := New(tx)
	s.Now = func() time.Time { return testNow }
	return s
}

func requireErrorIs(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("got error %v; want errors.Is(_, %v)", got, want)
	}
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCanWrite_ActiveBan(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	issuer := testutil.Owner(t, tx)

	t.Run("timed ban", func(t *testing.T) {
		user := testutil.User(t, tx)
		endsAt := testNow.Add(time.Hour)
		ban := testutil.Ban(t, tx, user, &endsAt)
		if ban.IssuedByID != issuer.ID {
			t.Fatalf("ban issuer ID = %d; want existing owner %d", ban.IssuedByID, issuer.ID)
		}
		requireErrorIs(t, s.ensureCanWrite(tx, user.ID), ErrNotAllowed)
	})

	t.Run("permanent ban", func(t *testing.T) {
		user := testutil.User(t, tx)
		testutil.Ban(t, tx, user, nil)
		requireErrorIs(t, s.ensureCanWrite(tx, user.ID), ErrNotAllowed)
	})

	requireErrorIs(t, s.ensureCanWrite(tx, 999999999), ErrNotFound)
}

func TestCanWrite_ExpiredOrLiftedBan(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	issuer := testutil.Owner(t, tx)

	t.Run("expired", func(t *testing.T) {
		user := testutil.User(t, tx)
		endsAt := testNow.Add(-time.Hour)
		testutil.Ban(t, tx, user, &endsAt)
		requireNoError(t, s.ensureCanWrite(tx, user.ID))
	})

	t.Run("lifted", func(t *testing.T) {
		user := testutil.User(t, tx)
		endsAt := testNow.Add(time.Hour)
		liftedAt := testNow.Add(-30 * time.Minute)
		testutil.BanWithIssuer(t, tx, user, issuer, &endsAt, &liftedAt)
		requireNoError(t, s.ensureCanWrite(tx, user.ID))
	})

	t.Run("never banned", func(t *testing.T) {
		user := testutil.User(t, tx)
		requireNoError(t, s.ensureCanWrite(tx, user.ID))
	})
}

func TestOpenCity_Locked(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	locked := testutil.City(t, tx, "locked")
	lockedNeighborhood := testutil.Neighborhood(t, tx, locked)
	requireErrorIs(t, s.ensureOpenCity(tx, lockedNeighborhood.ID), ErrNotAllowed)

	open := testutil.City(t, tx, "open")
	openNeighborhood := testutil.Neighborhood(t, tx, open)
	requireNoError(t, s.ensureOpenCity(tx, openNeighborhood.ID))

	requireErrorIs(t, s.ensureOpenCity(tx, 999999999), ErrNotFound)
}

func TestCan_Owner(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)

	// Owners need no AdminGrant for a known permission.
	requireNoError(t, s.can(tx, owner.ID, PermAdminsManage, nil))

	// Unknown permission names must not be accepted, even for the owner.
	requireErrorIs(t, s.can(tx, owner.ID, "unknown.permission", nil), ErrNotAllowed)

	removedAt := testNow.Add(-time.Hour)
	if err := tx.Model(&models.User{}).Where("id = ?", owner.ID).Update("removed_at", removedAt).Error; err != nil {
		t.Fatalf("remove owner: %v", err)
	}
	requireErrorIs(t, s.can(tx, owner.ID, PermAdminsManage, nil), ErrNotAllowed)
}

func TestCan_CityScope(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")

	testutil.Grant(t, tx, admin, testutil.AdminGrantSpec{
		PermissionKey: PermContentModerate,
		GrantedByID:   owner.ID,
		CityID:        &cityA.ID,
	})

	requireNoError(t, s.can(tx, admin.ID, PermContentModerate, &cityA.ID))
	requireErrorIs(t, s.can(tx, admin.ID, PermContentModerate, &cityB.ID), ErrNotAllowed)
	requireErrorIs(t, s.can(tx, admin.ID, PermContentModerate, nil), ErrNotAllowed)

	// A global grant also applies when a specific city was requested.
	testutil.Grant(t, tx, admin, testutil.AdminGrantSpec{
		PermissionKey: PermContentModerate,
		GrantedByID:   owner.ID,
	})
	requireNoError(t, s.can(tx, admin.ID, PermContentModerate, &cityB.ID))
	requireNoError(t, s.can(tx, admin.ID, PermContentModerate, nil))

	// Global-only permissions must NOT accept city-scoped grants.
	testutil.Grant(t, tx, admin, testutil.AdminGrantSpec{
		PermissionKey: PermUsersBan,
		GrantedByID:   owner.ID,
		CityID:        &cityA.ID,
	})
	requireErrorIs(t, s.can(tx, admin.ID, PermUsersBan, &cityA.ID), ErrNotAllowed)
	testutil.Grant(t, tx, admin, testutil.AdminGrantSpec{
		PermissionKey: PermUsersBan,
		GrantedByID:   owner.ID,
	})
	requireNoError(t, s.can(tx, admin.ID, PermUsersBan, &cityA.ID))
}

func TestCan_Revoked(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	revokedAt := testNow.Add(-time.Minute)
	admin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermStatsView,
		GrantedByID:   owner.ID,
		RevokedAt:     &revokedAt,
	})
	requireErrorIs(t, s.can(tx, admin.ID, PermStatsView, nil), ErrNotAllowed)
}

func TestCan_BannedAdmin(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermStatsView,
		GrantedByID:   owner.ID,
	})

	endsAt := testNow.Add(24 * time.Hour)
	testutil.Ban(t, tx, admin, &endsAt)
	requireErrorIs(t, s.can(tx, admin.ID, PermStatsView, nil), ErrNotAllowed)

	// Even an owner cannot bypass an active ban.
	testutil.BanWithIssuer(t, tx, owner, owner, &endsAt, nil)
	requireErrorIs(t, s.can(tx, owner.ID, PermAdminsManage, nil), ErrNotAllowed)
}

func TestSetting_Default(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	// Test the documented fallback, even if the test database was seeded.
	if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&models.ScoringSetting{}).Error; err != nil {
		t.Fatalf("clear settings in test transaction: %v", err)
	}

	defaults := []struct {
		key  string
		want float64
	}{
		{"trust_max", 3},
		{"half_life_days", 180},
		{"min_ratings", 3},
		{"min_confirmations", 3},
		{"ban_base_days", 1},
		{"max_timed_bans", 5},
		{"min_karma_to_apply", 100},
	}
	for _, tc := range defaults {
		t.Run(tc.key, func(t *testing.T) {
			got, err := s.setting(tx, tc.key)
			requireNoError(t, err)
			if got != tc.want {
				t.Fatalf("setting(%q) = %v; want %v", tc.key, got, tc.want)
			}
		})
	}

	override := models.ScoringSetting{
		Key:         "half_life_days",
		Value:       90,
		Description: "test override",
		UpdatedAt:   testNow,
	}
	if err := tx.Create(&override).Error; err != nil {
		t.Fatalf("create scoring setting: %v", err)
	}
	got, err := s.setting(tx, "half_life_days")
	requireNoError(t, err)
	if got != 90 {
		t.Fatalf("stored setting = %v; want 90", got)
	}

	_, err = s.setting(tx, "unknown_setting")
	requireErrorIs(t, err, ErrInvalid)
}

func TestLogAction_Transaction(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	actor := testutil.Owner(t, tx)
	actionID := uint(2_000_000_000)
	rollbackErr := errors.New("force rollback")

	err := tx.Transaction(func(inner *gorm.DB) error {
		action := models.ModerationAction{
			ID:        actionID, // Fixed so the row can be looked up after rollback.
			ActorID:   actor.ID,
			Action:    "content.remove",
			Reason:    "test moderation",
			CreatedAt: testNow,
		}
		if err := s.logAction(inner, action); err != nil {
			return err
		}
		var found models.ModerationAction
		if err := inner.First(&found, actionID).Error; err != nil {
			return err
		}
		return rollbackErr
	})
	requireErrorIs(t, err, rollbackErr)

	var found models.ModerationAction
	err = tx.First(&found, actionID).Error
	requireErrorIs(t, err, gorm.ErrRecordNotFound)
}

// TestLogAction_DBErrors verifies shared error mapping against PostgreSQL.
// Each expected statement failure runs inside a savepoint so the outer
// test transaction remains usable afterward.
func TestLogAction_DBErrors(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	actor := testutil.Owner(t, tx)

	action := models.ModerationAction{
		ID:        2_000_000_001,
		ActorID:   actor.ID,
		Action:    "content.remove",
		Reason:    "test moderation",
		CreatedAt: testNow,
	}
	requireNoError(t, s.logAction(tx, action))

	t.Run("duplicate id", func(t *testing.T) {
		err := tx.Transaction(func(inner *gorm.DB) error {
			return s.logAction(inner, action)
		})
		requireErrorIs(t, err, ErrConflict)
	})

	t.Run("unknown actor foreign key", func(t *testing.T) {
		invalidAction := action
		invalidAction.ID++
		invalidAction.ActorID = 999999999
		err := tx.Transaction(func(inner *gorm.DB) error {
			return s.logAction(inner, invalidAction)
		})
		requireErrorIs(t, err, ErrInvalid)
	})

	// An expected error in a savepoint must not poison the outer transaction.
	var count int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("id = ?", action.ID).Count(&count).Error)
	if count != 1 {
		t.Fatalf("original action count = %d; want 1", count)
	}
}
