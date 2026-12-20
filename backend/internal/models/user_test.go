package models_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func mustCreate(t *testing.T, db *gorm.DB, value any) {
	t.Helper()
	if err := db.Create(value).Error; err != nil {
		t.Fatalf("create %T: %v", value, err)
	}
}

func newTestUser(email string) *models.User {
	return &models.User{
		Email:        email,
		PasswordHash: "test-password-hash",
		DisplayName:  "Test User",
		Bio:          "Test bio",
		AvatarURL:    "/avatars/test-user.png",
	}
}

func TestUsers_EmailUnique(t *testing.T) {
	db := testutil.NewDB(t)

	first := newTestUser("unique-user@example.test")
	mustCreate(t, db, first)

	second := newTestUser("unique-user@example.test")
	second.DisplayName = "Another User"
	err := db.Create(second).Error
	if err == nil {
		t.Fatal("expected duplicate email insert to fail, got nil error")
	}
	if !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate key error, got %v", err)
	}
}

func TestUserCities_OnePerUserAndCity(t *testing.T) {
	db := testutil.NewDB(t)

	user := newTestUser("city-link@example.test")
	mustCreate(t, db, user)

	city := &models.City{Name: "Testopolis", Slug: "testopolis"}
	mustCreate(t, db, city)

	mustCreate(t, db, &models.UserCity{
		UserID:       user.ID,
		CityID:       city.ID,
		Relationship: "resident",
	})

	duplicate := &models.UserCity{
		UserID:       user.ID,
		CityID:       city.ID,
		Relationship: "tourist",
	}
	err := db.Create(duplicate).Error
	if err == nil {
		t.Fatal("expected duplicate user-city pair to fail, got nil error")
	}
	if !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate key error, got %v", err)
	}
}

func TestUser_JSONHidesSecrets(t *testing.T) {
	user := models.User{
		ID:           1,
		Email:        "json-user@example.test",
		PasswordHash: "secret-password-hash-value",
		DisplayName:  "JSON User",
		Bio:          "Test bio",
		AvatarURL:    "/avatars/json-user.png",
	}

	token := models.UserToken{
		ID:        2,
		UserID:    user.ID,
		TokenHash: "secret-token-hash-value",
		Purpose:   "email_verify",
	}
	serialized, err := json.Marshal(struct {
		User  models.User
		Token models.UserToken
	}{User: user, Token: token})
	if err != nil {
		t.Fatalf("marshal user and token model data: %v", err)
	}
	for _, forbidden := range []string{"password_hash", "token_hash"} {
		if strings.Contains(string(serialized), forbidden) {
			t.Fatalf("serialized user and token data must not contain %q, got %s", forbidden, serialized)
		}
	}
}
