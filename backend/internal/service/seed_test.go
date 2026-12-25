package service

import (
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

	_, err = s.SeedOwner("another-owner@example.test", "AnotherValidPassword123!")
	requireErrorIs(t, err, ErrConflict)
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

	t.Run("different existing owner email", func(t *testing.T) {
		tx := testDB(t)
		s := testService(tx)
		owner, err := s.SeedOwner("owner@example.test", "OwnerSeedPassword123!")
		requireNoError(t, err)
		_, err = s.SeedOwner("other@example.test", "AnotherValidPassword123!")
		requireErrorIs(t, err, ErrConflict)
		var count int64
		requireNoError(t, tx.Model(&models.User{}).Where("is_owner = ?", true).Count(&count).Error)
		if count != 1 {
			t.Fatalf("owner count = %d; want 1 (owner id %d)", count, owner.ID)
		}
	})
}
