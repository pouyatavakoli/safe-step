package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"golang.org/x/crypto/bcrypt"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRegister_Success(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	password := "StrongPassword123!"
	user, err := s.Register("  Mina.Test@Example.TEST  ", password, "  Mina  ")
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}
	if user.ID == 0 {
		t.Fatal("Register() returned a user without an ID")
	}
	if user.Email != "mina.test@example.test" {
		t.Fatalf("email = %q; want normalized email", user.Email)
	}
	if user.DisplayName != "Mina" {
		t.Fatalf("display name = %q; want Mina", user.DisplayName)
	}
	if user.IsVerified || user.IsAdmin {
		t.Fatal("new user must not be verified or an admin")
	}
	if user.TrustScore != 1 {
		t.Fatalf("trust score = %v; want 1", user.TrustScore)
	}
	if user.PasswordHash != "" {
		t.Fatal("Register() exposed the password hash in its result")
	}

	var stored models.User
	if err := tx.First(&stored, user.ID).Error; err != nil {
		t.Fatalf("load created user: %v", err)
	}
	if stored.PasswordHash == "" || stored.PasswordHash == password {
		t.Fatal("password was not securely hashed in the database")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)); err != nil {
		t.Fatalf("stored bcrypt hash does not match password: %v", err)
	}

	encoded, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("marshal returned user: %v", err)
	}
	if strings.Contains(string(encoded), password) || strings.Contains(string(encoded), "PasswordHash") {
		t.Fatal("public user JSON contains sensitive password information")
	}
}

func TestRegister_InvalidInput(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		password    string
		displayName string
	}{
		{"missing email", "  ", "StrongPassword123!", "Mina"},
		{"invalid email", "not-an-email", "StrongPassword123!", "Mina"},
		{"short password", "mina@example.test", "1234567", "Mina"},
		{"long password", "mina@example.test", strings.Repeat("a", 73), "Mina"},
		{"empty display name", "mina@example.test", "StrongPassword123!", "   "},
		{"long display name", "mina@example.test", "StrongPassword123!", strings.Repeat("م", 61)},
		{"invalid UTF-8 name", "mina@example.test", "StrongPassword123!", string([]byte{0xff})},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tx := testDB(t)
			s := testService(tx)

			user, err := s.Register(tc.email, tc.password, tc.displayName)
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("Register() error = %v; want ErrInvalid", err)
			}
			if user.ID != 0 {
				t.Fatalf("invalid registration returned user ID %d", user.ID)
			}
		})
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	_, err := s.Register("mina@example.test", "StrongPassword123!", "First User")
	if err != nil {
		t.Fatalf("first registration failed: %v", err)
	}

	_, err = s.Register("  MINA@EXAMPLE.TEST  ", "AnotherPassword123!", "Second User")
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate email error = %v; want ErrConflict", err)
	}
}

func TestRegister_PasswordLengthBoundaries(t *testing.T) {
	for _, n := range []int{8, 72} {
		t.Run(strconv.Itoa(n)+" bytes", func(t *testing.T) {
			tx := testDB(t)
			s := testService(tx)
			user, err := s.Register("boundary@example.test", strings.Repeat("p", n), "Boundary User")
			if err != nil {
				t.Fatalf("Register() with %d-byte password: %v", n, err)
			}
			if user.ID == 0 {
				t.Fatal("registration did not create a user")
			}
		})
	}
}
func TestAuthenticate_Success(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	password := "StrongPassword123!"

	registered, err := s.Register(
		"mina@example.test",
		password,
		"Mina",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	user, err := s.Authenticate(
		"  MINA@EXAMPLE.TEST  ",
		password,
	)
	if err != nil {
		t.Fatalf("Authenticate() failed: %v", err)
	}

	if user.ID != registered.ID {
		t.Fatalf("user ID = %d; want %d", user.ID, registered.ID)
	}

	if user.Email != "mina@example.test" {
		t.Fatalf("unexpected email: %q", user.Email)
	}

	if user.PasswordHash != "" {
		t.Fatal("Authenticate() exposed the password hash")
	}
}

func TestAuthenticate_InvalidCredentials(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	_, err := s.Register(
		"mina@example.test",
		"CorrectPassword123!",
		"Mina",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	tests := []struct {
		name     string
		email    string
		password string
	}{
		{
			name:     "wrong password",
			email:    "mina@example.test",
			password: "WrongPassword123!",
		},
		{
			name:     "unknown email",
			email:    "unknown@example.test",
			password: "CorrectPassword123!",
		},
		{
			name:     "invalid email format",
			email:    "invalid-email",
			password: "CorrectPassword123!",
		},
		{
			name:     "empty password",
			email:    "mina@example.test",
			password: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			user, err := s.Authenticate(tc.email, tc.password)

			if !errors.Is(err, ErrNotAllowed) {
				t.Fatalf(
					"Authenticate() error = %v; want ErrNotAllowed",
					err,
				)
			}

			if user.ID != 0 {
				t.Fatal("invalid credentials returned a user")
			}
		})
	}
}

func TestAuthenticate_PasswordCaseSensitive(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	_, err := s.Register(
		"mina@example.test",
		"MyPassword123!",
		"Mina",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	_, err = s.Authenticate(
		"mina@example.test",
		"mypassword123!",
	)

	if !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("error = %v; want ErrNotAllowed", err)
	}
}

func TestAuthenticate_PasswordWhitespace(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	password := " MyPassword123! "

	_, err := s.Register(
		"mina@example.test",
		password,
		"Mina",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	_, err = s.Authenticate("mina@example.test", password)
	if err != nil {
		t.Fatalf("correct password with spaces rejected: %v", err)
	}

	_, err = s.Authenticate("mina@example.test", "MyPassword123!")
	if !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("trimmed password error = %v; want ErrNotAllowed", err)
	}
}

func TestAuthenticate_BannedUser(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	// 1. Register a normal user.
	password := "StrongPassword123!"

	registered, err := s.Register(
		"banned-auth@example.test",
		password,
		"Banned User",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	testutil.Ban(t, tx, registered, nil)

	if err := s.ensureCanWrite(tx, registered.ID); !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("ensureCanWrite() error = %v; want ErrNotAllowed", err)
	}

	user, err := s.Authenticate(
		"  BANNED-AUTH@EXAMPLE.TEST  ",
		password,
	)
	if err != nil {
		t.Fatalf("banned user should be allowed to authenticate: %v", err)
	}

	if user.ID != registered.ID {
		t.Fatalf("user ID = %d; want %d", user.ID, registered.ID)
	}

	if user.PasswordHash != "" {
		t.Fatal("Authenticate() exposed the password hash")
	}
}

func TestProfile_Success(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	registered, err := s.Register(
		"mina@example.test",
		"StrongPassword123!",
		"Mina",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	// Get the user's profile.
	user, err := s.Profile(registered.ID)
	if err != nil {
		t.Fatalf("Profile() failed: %v", err)
	}

	// Verify user information.
	if user.ID != registered.ID {
		t.Fatalf("user ID = %d; want %d", user.ID, registered.ID)
	}

	if user.Email != "mina@example.test" {
		t.Fatalf("unexpected email: %q", user.Email)
	}

	if user.DisplayName != "Mina" {
		t.Fatalf("unexpected display name: %q", user.DisplayName)
	}

	// Password hash must never appear in the response.
	if user.PasswordHash != "" {
		t.Fatal("Profile() exposed the password hash")
	}

	// New accounts must be unverified.
	if user.IsVerified {
		t.Fatal("new user should not be verified")
	}
}

func TestProfile_NotFound(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	// Look up a user that does not exist.
	user, err := s.Profile(999999999)

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Profile() error = %v; want ErrNotFound", err)
	}

	if user.ID != 0 {
		t.Fatalf("Profile() returned unexpected user ID: %d", user.ID)
	}
}

func TestProfile_BannedUser(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	registered, err := s.Register(
		"banned-profile@example.test",
		"StrongPassword123!",
		"Banned User",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	// Ban the user indefinitely.
	testutil.Ban(t, tx, registered, nil)

	// Banned users must still be able to read profiles.
	user, err := s.Profile(registered.ID)
	if err != nil {
		t.Fatalf("banned user should be allowed to read profile: %v", err)
	}

	if user.ID != registered.ID {
		t.Fatalf("user ID = %d; want %d", user.ID, registered.ID)
	}

	if user.PasswordHash != "" {
		t.Fatal("Profile() exposed the password hash")
	}
}

func TestUpdateProfile_Success(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	registered, err := s.Register(
		"mina@example.test",
		"StrongPassword123!",
		"Mina",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	name := "  Updated Mina  "
	bio := "  New biography  "
	avatar := "https://example.com/avatar.png"

	user, err := s.UpdateProfile(
		registered.ID,
		&name,
		&bio,
		&avatar,
	)
	if err != nil {
		t.Fatalf("UpdateProfile() failed: %v", err)
	}

	if user.DisplayName != "Updated Mina" {
		t.Fatalf("unexpected display name: %q", user.DisplayName)
	}

	if user.Bio != "New biography" {
		t.Fatalf("unexpected bio: %q", user.Bio)
	}

	if user.AvatarURL != avatar {
		t.Fatalf("unexpected avatar URL: %q", user.AvatarURL)
	}

	if user.PasswordHash != "" {
		t.Fatal("UpdateProfile() exposed password hash")
	}

	// Verify that changes were persisted.
	stored, err := s.Profile(registered.ID)
	if err != nil {
		t.Fatalf("Profile() failed: %v", err)
	}

	if stored.DisplayName != "Updated Mina" ||
		stored.Bio != "New biography" ||
		stored.AvatarURL != avatar {
		t.Fatal("profile changes were not persisted")
	}

	if stored.Email != registered.Email ||
		stored.IsAdmin != registered.IsAdmin ||
		stored.IsVerified != registered.IsVerified {
		t.Fatal("UpdateProfile() changed protected fields")
	}
}

func TestUpdateProfile_PartialAndClear(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	registered, err := s.Register(
		"mina@example.test",
		"StrongPassword123!",
		"Mina",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	// Update only the bio.
	bio := "My biography"

	user, err := s.UpdateProfile(
		registered.ID,
		nil,
		&bio,
		nil,
	)
	if err != nil {
		t.Fatalf("UpdateProfile() failed: %v", err)
	}

	if user.Bio != bio {
		t.Fatalf("bio = %q; want %q", user.Bio, bio)
	}

	if user.DisplayName != "Mina" {
		t.Fatal("partial update changed display name")
	}

	// Clear the bio.
	empty := ""

	user, err = s.UpdateProfile(
		registered.ID,
		nil,
		&empty,
		nil,
	)
	if err != nil {
		t.Fatalf("clearing bio failed: %v", err)
	}

	if user.Bio != "" {
		t.Fatalf("bio was not cleared: %q", user.Bio)
	}

	stored, err := s.Profile(registered.ID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.Bio != "" || stored.DisplayName != "Mina" {
		t.Fatal("partial update was not persisted correctly")
	}
}

func TestUpdateProfile_InvalidInput(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	registered, err := s.Register(
		"mina@example.test",
		"StrongPassword123!",
		"Mina",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	emptyName := ""
	longName := strings.Repeat("a", 61)
	longBio := strings.Repeat("b", 501)
	longAvatar := strings.Repeat("c", 501)
	invalidUTF8 := string([]byte{0xff})

	tests := []struct {
		name        string
		displayName *string
		bio         *string
		avatarURL   *string
	}{
		{
			name:        "empty display name",
			displayName: &emptyName,
		},
		{
			name:        "long display name",
			displayName: &longName,
		},
		{
			name: "long bio",
			bio:  &longBio,
		},
		{
			name:      "long avatar URL",
			avatarURL: &longAvatar,
		},
		{
			name: "invalid UTF-8 bio",
			bio:  &invalidUTF8,
		},
		{
			name: "no fields provided",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.UpdateProfile(
				registered.ID,
				tc.displayName,
				tc.bio,
				tc.avatarURL,
			)

			if !errors.Is(err, ErrInvalid) {
				t.Fatalf(
					"error = %v; want ErrInvalid",
					err,
				)
			}

			// Invalid updates must not modify the profile.
			stored, err := s.Profile(registered.ID)
			if err != nil {
				t.Fatal(err)
			}

			if stored.DisplayName != "Mina" ||
				stored.Bio != "" ||
				stored.AvatarURL != "" {
				t.Fatal("invalid update modified the profile")
			}
		})
	}
}

func TestUpdateProfile_BannedUser(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	registered, err := s.Register(
		"banned-update@example.test",
		"StrongPassword123!",
		"Banned User",
	)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	// Create an active permanent ban.
	testutil.Ban(t, tx, registered, nil)

	newName := "Changed Name"

	_, err = s.UpdateProfile(
		registered.ID,
		&newName,
		nil,
		nil,
	)

	if !errors.Is(err, ErrNotAllowed) {
		t.Fatalf(
			"error = %v; want ErrNotAllowed",
			err,
		)
	}

	// Verify the profile was not changed.
	stored, err := s.Profile(registered.ID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.DisplayName != "Banned User" {
		t.Fatal("banned user was able to update profile")
	}
}

func TestUpdateProfile_NotFound(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	newName := "New Name"

	_, err := s.UpdateProfile(
		999999999,
		&newName,
		nil,
		nil,
	)

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf(
			"error = %v; want ErrNotFound",
			err,
		)
	}
}

func TestSetCityRelationship_Create(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")

	result, err := s.SetCityRelationship(
		user.ID,
		city.ID,
		"resident",
	)
	if err != nil {
		t.Fatalf("SetCityRelationship() failed: %v", err)
	}

	if result.UserID != user.ID ||
		result.CityID != city.ID ||
		result.Relationship != "resident" {
		t.Fatalf("unexpected result: %+v", result)
	}

	var stored models.UserCity
	err = tx.Where(
		"user_id = ? AND city_id = ?",
		user.ID, city.ID,
	).First(&stored).Error

	if err != nil {
		t.Fatalf("relationship not saved: %v", err)
	}

	if stored.Relationship != "resident" {
		t.Fatalf("stored relationship = %q", stored.Relationship)
	}
}

func TestSetCityRelationship_UpdateExisting(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")

	_, err := s.SetCityRelationship(
		user.ID, city.ID, "resident",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Update the same user-city relationship.
	_, err = s.SetCityRelationship(
		user.ID, city.ID, "tourist",
	)
	if err != nil {
		t.Fatalf("updating relationship failed: %v", err)
	}

	var stored models.UserCity
	err = tx.Where(
		"user_id = ? AND city_id = ?",
		user.ID, city.ID,
	).First(&stored).Error

	if err != nil {
		t.Fatal(err)
	}

	if stored.Relationship != "tourist" {
		t.Fatalf("relationship = %q; want tourist", stored.Relationship)
	}

	// Verify that no duplicate record was created.
	var count int64
	err = tx.Model(&models.UserCity{}).
		Where("user_id = ? AND city_id = ?", user.ID, city.ID).
		Count(&count).Error

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("record count = %d; want 1", count)
	}
}

func TestSetCityRelationship_ValidValues(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")

	values := []string{
		"resident",
		"frequent_visitor",
		"tourist",
	}

	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			result, err := s.SetCityRelationship(
				user.ID, city.ID, value,
			)

			if err != nil {
				t.Fatalf("value %q rejected: %v", value, err)
			}

			if result.Relationship != value {
				t.Fatalf(
					"relationship = %q; want %q",
					result.Relationship, value,
				)
			}
		})
	}

	// The relationship value is trimmed.
	result, err := s.SetCityRelationship(
		user.ID, city.ID, " tourist ",
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.Relationship != "tourist" {
		t.Fatal("relationship was not normalized")
	}
}

func TestSetCityRelationship_InvalidInput(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")

	values := []string{
		"",
		"unknown",
		"visitor",
		"RESIDENT",
		"frequent visitor",
	}

	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			_, err := s.SetCityRelationship(
				user.ID, city.ID, value,
			)

			if !errors.Is(err, ErrInvalid) {
				t.Fatalf(
					"error = %v; want ErrInvalid",
					err,
				)
			}
		})
	}

	_, err := s.SetCityRelationship(0, city.ID, "resident")
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("zero user ID: %v; want ErrInvalid", err)
	}

	_, err = s.SetCityRelationship(user.ID, 0, "resident")
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("zero city ID: %v; want ErrInvalid", err)
	}

	// Invalid requests must not create records.
	var count int64
	err = tx.Model(&models.UserCity{}).
		Where("user_id = ? AND city_id = ?", user.ID, city.ID).
		Count(&count).Error
	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatalf("invalid input created %d records", count)
	}
}

func TestSetCityRelationship_NotFound(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")

	// User does not exist.
	_, err := s.SetCityRelationship(
		999999999, city.ID, "resident",
	)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user: %v; want ErrNotFound", err)
	}

	// City does not exist.
	_, err = s.SetCityRelationship(
		user.ID, 999999999, "resident",
	)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing city: %v; want ErrNotFound", err)
	}
}

func TestSetCityRelationship_BannedUser(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")

	// Permanently ban the user.
	testutil.Ban(t, tx, user, nil)

	_, err := s.SetCityRelationship(
		user.ID, city.ID, "resident",
	)

	if !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("error = %v; want ErrNotAllowed", err)
	}

	var count int64
	err = tx.Model(&models.UserCity{}).
		Where("user_id = ? AND city_id = ?", user.ID, city.ID).
		Count(&count).Error

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("banned user was able to create a relationship")
	}
}

func TestSetCityRelationship_MultipleCities(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user := testutil.User(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")

	_, err := s.SetCityRelationship(
		user.ID, cityA.ID, "resident",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.SetCityRelationship(
		user.ID, cityB.ID, "tourist",
	)
	if err != nil {
		t.Fatal(err)
	}

	var relationships []models.UserCity
	err = tx.Where("user_id = ?", user.ID).
		Find(&relationships).Error

	if err != nil {
		t.Fatal(err)
	}

	if len(relationships) != 2 {
		t.Fatalf("found %d relationships; want 2", len(relationships))
	}
}

func TestCreateToken_Success(t *testing.T) {
	tests := []struct {
		name     string
		purpose  string
		duration time.Duration
	}{
		{
			name:     "password reset",
			purpose:  "password_reset",
			duration: time.Hour,
		},
		{
			name:     "email verification",
			purpose:  "email_verify",
			duration: 24 * time.Hour,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tx := testDB(t)
			s := testService(tx)
			user := testutil.User(t, tx)

			token, err := s.CreateToken(user.ID, tc.purpose)
			if err != nil {
				t.Fatalf("CreateToken() failed: %v", err)
			}

			// A 32-byte token encoded as HEX must be 64 characters.
			if len(token) != 64 {
				t.Fatalf("token length = %d; want 64", len(token))
			}

			decoded, err := hex.DecodeString(token)
			if err != nil {
				t.Fatalf("invalid HEX token: %v", err)
			}

			if len(decoded) != 32 {
				t.Fatalf("decoded token length = %d; want 32", len(decoded))
			}

			// Read the stored token from PostgreSQL.
			var stored models.UserToken
			err = tx.Where(
				"user_id = ? AND purpose = ?",
				user.ID, tc.purpose,
			).First(&stored).Error

			if err != nil {
				t.Fatalf("token not saved: %v", err)
			}

			if stored.UserID != user.ID {
				t.Fatalf("unexpected user ID: %d", stored.UserID)
			}

			if stored.Purpose != tc.purpose {
				t.Fatalf("unexpected purpose: %q", stored.Purpose)
			}

			// Verify that only SHA-256 hash is stored.
			hash := sha256.Sum256([]byte(token))
			expectedHash := hex.EncodeToString(hash[:])

			if stored.TokenHash != expectedHash {
				t.Fatal("stored token hash is incorrect")
			}

			if stored.TokenHash == token {
				t.Fatal("raw token was stored instead of its hash")
			}

			// Verify expiration.
			expectedExpiry := s.Now().Add(tc.duration)

			if !stored.ExpiresAt.Equal(expectedExpiry) {
				t.Fatalf(
					"expiration = %v; want %v",
					stored.ExpiresAt,
					expectedExpiry,
				)
			}

			// New tokens must be unused.
			if stored.UsedAt != nil {
				t.Fatal("new token must have nil UsedAt")
			}
		})
	}
}

func TestCreateToken_Randomness(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)

	first, err := s.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatal(err)
	}

	second, err := s.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatal(err)
	}

	if first == second {
		t.Fatal("two generated tokens are identical")
	}

	// Both tokens must be stored as separate records.
	var count int64

	err = tx.Model(&models.UserToken{}).
		Where("user_id = ? AND purpose = ?", user.ID, "password_reset").
		Count(&count).Error

	if err != nil {
		t.Fatal(err)
	}

	if count != 2 {
		t.Fatalf("stored token count = %d; want 2", count)
	}
}

func TestCreateToken_InvalidInput(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)

	tests := []struct {
		name    string
		userID  uint
		purpose string
	}{
		{
			name:    "zero user ID",
			userID:  0,
			purpose: "password_reset",
		},
		{
			name:    "invalid purpose",
			userID:  user.ID,
			purpose: "login",
		},
		{
			name:    "empty purpose",
			userID:  user.ID,
			purpose: "",
		},
		{
			name:    "wrong case",
			userID:  user.ID,
			purpose: "PASSWORD_RESET",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			token, err := s.CreateToken(tc.userID, tc.purpose)

			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("error = %v; want ErrInvalid", err)
			}

			if token != "" {
				t.Fatal("invalid input returned a token")
			}
		})
	}

	// Invalid requests must not create tokens.
	var count int64
	if err := tx.Model(&models.UserToken{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatalf("invalid requests created %d tokens", count)
	}
}

func TestCreateToken_UserNotFound(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	token, err := s.CreateToken(
		999999999,
		"password_reset",
	)

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v; want ErrNotFound", err)
	}

	if token != "" {
		t.Fatal("nonexistent user received a token")
	}

	var count int64
	if err := tx.Model(&models.UserToken{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("token was saved for nonexistent user")
	}
}

func TestResetPassword_Success(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	oldPassword := "OldPassword123!"
	newPassword := "NewPassword456!"

	user, err := s.Register(
		"reset-success@example.test",
		oldPassword,
		"Reset User",
	)
	if err != nil {
		t.Fatal(err)
	}

	var before models.User
	if err := tx.First(&before, user.ID).Error; err != nil {
		t.Fatal(err)
	}

	token, err := s.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatal(err)
	}

	if err := s.ResetPassword(token, newPassword); err != nil {
		t.Fatalf("ResetPassword() failed: %v", err)
	}

	// The old password must no longer work.
	if _, err := s.Authenticate(user.Email, oldPassword); !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("old password error = %v; want ErrNotAllowed", err)
	}

	// The new password must work.
	loggedIn, err := s.Authenticate(user.Email, newPassword)
	if err != nil {
		t.Fatalf("new password rejected: %v", err)
	}
	if loggedIn.ID != user.ID {
		t.Fatalf("user ID = %d; want %d", loggedIn.ID, user.ID)
	}

	// Check the stored password hash.
	var after models.User
	if err := tx.First(&after, user.ID).Error; err != nil {
		t.Fatal(err)
	}

	if after.PasswordHash == before.PasswordHash {
		t.Fatal("password hash did not change")
	}
	if after.PasswordHash == newPassword {
		t.Fatal("raw password was stored")
	}

	// The token must be marked as used.
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	var stored models.UserToken
	if err := tx.Where("token_hash = ?", tokenHash).
		First(&stored).Error; err != nil {
		t.Fatal(err)
	}

	if stored.UsedAt == nil {
		t.Fatal("reset token was not marked as used")
	}

	if !stored.UsedAt.Equal(s.Now()) {
		t.Fatalf("UsedAt = %v; want %v", stored.UsedAt, s.Now())
	}
}

func TestResetPassword_InvalidatesAllTokens(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user, err := s.Register(
		"reset-all-tokens@example.test",
		"OldPassword123!",
		"Reset User",
	)
	if err != nil {
		t.Fatal(err)
	}

	token1, err := s.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatal(err)
	}

	token2, err := s.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatal(err)
	}

	if token1 == token2 {
		t.Fatal("two tokens must be different")
	}

	if err := s.ResetPassword(token1, "NewPassword456!"); err != nil {
		t.Fatalf("first reset failed: %v", err)
	}

	if err := s.ResetPassword(token2, "AnotherPassword789!"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("second token error = %v; want ErrInvalid", err)
	}

	for _, token := range []string{token1, token2} {
		hash := sha256.Sum256([]byte(token))
		tokenHash := hex.EncodeToString(hash[:])

		var stored models.UserToken
		if err := tx.Where("token_hash = ?", tokenHash).
			First(&stored).Error; err != nil {
			t.Fatal(err)
		}

		if stored.UsedAt == nil {
			t.Fatal("password reset token was not invalidated")
		}
	}

	if _, err := s.Authenticate(user.Email, "NewPassword456!"); err != nil {
		t.Fatalf("first new password rejected: %v", err)
	}

	if _, err := s.Authenticate(user.Email, "AnotherPassword789!"); !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("second password unexpectedly accepted: %v", err)
	}
}

func TestResetPassword_Reuse(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user, err := s.Register(
		"reset-reuse@example.test",
		"OldPassword123!",
		"Reset User",
	)
	if err != nil {
		t.Fatal(err)
	}

	token, err := s.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatal(err)
	}

	firstPassword := "FirstNewPassword123!"
	secondPassword := "SecondNewPassword456!"

	if err := s.ResetPassword(token, firstPassword); err != nil {
		t.Fatalf("first reset failed: %v", err)
	}

	// A consumed token must not work again.
	err = s.ResetPassword(token, secondPassword)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("second reset error = %v; want ErrInvalid", err)
	}

	// The first new password must remain valid.
	if _, err := s.Authenticate(user.Email, firstPassword); err != nil {
		t.Fatalf("first new password rejected: %v", err)
	}

	// The second password must not work.
	if _, err := s.Authenticate(user.Email, secondPassword); !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("second password error = %v; want ErrNotAllowed", err)
	}
}

func TestResetPassword_InvalidTokens(t *testing.T) {
	cases := []string{
		"wrong purpose",
		"expired",
		"already used",
		"unknown",
		"malformed",
	}

	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			tx := testDB(t)
			s := testService(tx)

			oldPassword := "OldPassword123!"

			user, err := s.Register(
				"reset-invalid@example.test",
				oldPassword,
				"Reset User",
			)
			if err != nil {
				t.Fatal(err)
			}

			purpose := "password_reset"
			if name == "wrong purpose" {
				purpose = "email_verify"
			}

			token, err := s.CreateToken(user.ID, purpose)
			if err != nil {
				t.Fatal(err)
			}

			hash := sha256.Sum256([]byte(token))
			tokenHash := hex.EncodeToString(hash[:])

			switch name {
			case "expired":
				err = tx.Model(&models.UserToken{}).
					Where("token_hash = ?", tokenHash).
					Update("expires_at", s.Now().Add(-time.Second)).Error

			case "already used":
				err = tx.Model(&models.UserToken{}).
					Where("token_hash = ?", tokenHash).
					Update("used_at", s.Now()).Error

			case "unknown":
				token = strings.Repeat("0", 64)

			case "malformed":
				token = "invalid-token"
			}

			if err != nil {
				t.Fatal(err)
			}

			err = s.ResetPassword(token, "ChangedPassword123!")
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("ResetPassword() error = %v; want ErrInvalid", err)
			}

			// Invalid tokens must not change the password.
			if _, err := s.Authenticate(user.Email, oldPassword); err != nil {
				t.Fatalf("original password stopped working: %v", err)
			}

			if _, err := s.Authenticate(user.Email, "ChangedPassword123!"); !errors.Is(err, ErrNotAllowed) {
				t.Fatalf("invalid token changed the password: %v", err)
			}
		})
	}
}

func TestResetPassword_InvalidNewPassword(t *testing.T) {
	passwords := []struct {
		name     string
		password string
	}{
		{"empty", ""},
		{"too short", "1234567"},
		{"too long", strings.Repeat("a", 73)},
	}

	for _, tc := range passwords {
		t.Run(tc.name, func(t *testing.T) {
			tx := testDB(t)
			s := testService(tx)

			user, err := s.Register(
				"reset-password@example.test",
				"OldPassword123!",
				"Reset User",
			)
			if err != nil {
				t.Fatal(err)
			}

			token, err := s.CreateToken(user.ID, "password_reset")
			if err != nil {
				t.Fatal(err)
			}

			err = s.ResetPassword(token, tc.password)
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("error = %v; want ErrInvalid", err)
			}

			// A failed reset must not consume the token.
			err = s.ResetPassword(token, "ValidNewPassword123!")
			if err != nil {
				t.Fatalf("valid reset after failed attempt: %v", err)
			}

			if _, err := s.Authenticate(user.Email, "ValidNewPassword123!"); err != nil {
				t.Fatalf("new password rejected: %v", err)
			}
		})
	}
}

func TestResetPassword_ConcurrentUse(t *testing.T) {
	// Use a real test DB connection, not the shared test transaction.
	db := testutil.NewDB(t)
	s := testService(db)

	email := fmt.Sprintf(
		"reset-race-%d@example.test",
		time.Now().UnixNano(),
	)

	user, err := s.Register(
		email,
		"OldPassword123!",
		"Concurrent User",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Clean up the committed test data.
	t.Cleanup(func() {
		if err := db.Where("user_id = ?", user.ID).
			Delete(&models.UserToken{}).Error; err != nil {
			t.Errorf("cleanup tokens: %v", err)
		}

		if err := db.Delete(&models.User{}, user.ID).Error; err != nil {
			t.Errorf("cleanup user: %v", err)
		}
	})

	token, err := s.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	results := make(chan error, 2)

	attempt := func(password string) {
		<-start
		results <- s.ResetPassword(token, password)
	}

	go attempt("FirstPassword123!")
	go attempt("SecondPassword456!")

	// Start both reset attempts.
	close(start)

	successCount := 0
	invalidCount := 0

	for i := 0; i < 2; i++ {
		err := <-results

		switch {
		case err == nil:
			successCount++
		case errors.Is(err, ErrInvalid):
			invalidCount++
		default:
			t.Fatalf("unexpected concurrent reset error: %v", err)
		}
	}

	if successCount != 1 || invalidCount != 1 {
		t.Fatalf(
			"successes = %d, invalid = %d; want 1 each",
			successCount,
			invalidCount,
		)
	}

	// Exactly one of the two new passwords must be valid.
	_, err1 := s.Authenticate(email, "FirstPassword123!")
	_, err2 := s.Authenticate(email, "SecondPassword456!")

	if (err1 == nil) == (err2 == nil) {
		t.Fatalf(
			"expected exactly one valid new password; errors: %v, %v",
			err1, err2,
		)
	}

	// The original password must no longer work.
	if _, err := s.Authenticate(email, "OldPassword123!"); !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("old password error = %v; want ErrNotAllowed", err)
	}
}

func TestVerifyEmail_Success(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user, err := s.Register(
		"verify-success@example.test",
		"StrongPassword123!",
		"Verify User",
	)
	if err != nil {
		t.Fatal(err)
	}

	if user.IsVerified {
		t.Fatal("new user must not be verified")
	}

	// Generate an email verification token.
	token, err := s.CreateToken(user.ID, "email_verify")
	if err != nil {
		t.Fatalf("CreateToken() failed: %v", err)
	}

	// Verify the email.
	if err := s.VerifyEmail(token); err != nil {
		t.Fatalf("VerifyEmail() failed: %v", err)
	}

	// Check the user in PostgreSQL.
	var storedUser models.User
	if err := tx.First(&storedUser, user.ID).Error; err != nil {
		t.Fatal(err)
	}

	if !storedUser.IsVerified {
		t.Fatal("email was not marked as verified")
	}

	// Check that the token was consumed.
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	var storedToken models.UserToken
	if err := tx.Where("token_hash = ?", tokenHash).
		First(&storedToken).Error; err != nil {
		t.Fatal(err)
	}

	if storedToken.UsedAt == nil {
		t.Fatal("verification token was not consumed")
	}

	if !storedToken.UsedAt.Equal(s.Now()) {
		t.Fatalf(
			"UsedAt = %v; want %v",
			storedToken.UsedAt,
			s.Now(),
		)
	}

	if storedToken.Purpose != "email_verify" {
		t.Fatalf("unexpected token purpose: %q", storedToken.Purpose)
	}
}

func TestVerifyEmail_Reuse(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user, err := s.Register(
		"verify-reuse@example.test",
		"StrongPassword123!",
		"Verify User",
	)
	if err != nil {
		t.Fatal(err)
	}

	token, err := s.CreateToken(user.ID, "email_verify")
	if err != nil {
		t.Fatal(err)
	}

	// First verification must succeed.
	if err := s.VerifyEmail(token); err != nil {
		t.Fatalf("first verification failed: %v", err)
	}

	// Second verification must fail.
	err = s.VerifyEmail(token)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf(
			"second verification error = %v; want ErrInvalid",
			err,
		)
	}

	// The user must remain verified.
	var stored models.User
	if err := tx.First(&stored, user.ID).Error; err != nil {
		t.Fatal(err)
	}

	if !stored.IsVerified {
		t.Fatal("verified status was lost")
	}
}

func TestVerifyEmail_InvalidTokens(t *testing.T) {
	cases := []string{
		"wrong purpose",
		"expired",
		"expires exactly now",
		"already used",
		"unknown",
		"malformed",
		"invalid hex",
	}

	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			tx := testDB(t)
			s := testService(tx)

			user, err := s.Register(
				"verify-invalid@example.test",
				"StrongPassword123!",
				"Verify User",
			)
			if err != nil {
				t.Fatal(err)
			}

			purpose := "email_verify"
			if name == "wrong purpose" {
				purpose = "password_reset"
			}

			token, err := s.CreateToken(user.ID, purpose)
			if err != nil {
				t.Fatal(err)
			}

			hash := sha256.Sum256([]byte(token))
			tokenHash := hex.EncodeToString(hash[:])

			switch name {
			case "expired":
				err = tx.Model(&models.UserToken{}).
					Where("token_hash = ?", tokenHash).
					Update("expires_at",
						s.Now().Add(-time.Second)).Error

			case "expires exactly now":
				err = tx.Model(&models.UserToken{}).
					Where("token_hash = ?", tokenHash).
					Update("expires_at", s.Now()).Error

			case "already used":
				err = tx.Model(&models.UserToken{}).
					Where("token_hash = ?", tokenHash).
					Update("used_at",
						s.Now().Add(-time.Minute)).Error

			case "unknown":
				token = strings.Repeat("0", 64)

			case "malformed":
				token = "invalid-token"

			case "invalid hex":
				token = strings.Repeat("z", 64)
			}

			if err != nil {
				t.Fatal(err)
			}

			// Invalid tokens must be rejected.
			err = s.VerifyEmail(token)
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf(
					"VerifyEmail() error = %v; want ErrInvalid",
					err,
				)
			}

			// The user must remain unverified.
			var storedUser models.User
			if err := tx.First(&storedUser, user.ID).Error; err != nil {
				t.Fatal(err)
			}

			if storedUser.IsVerified {
				t.Fatal("invalid token verified the account")
			}

			// Failed verification must not consume an unused token.
			var storedToken models.UserToken
			if err := tx.Where("token_hash = ?", tokenHash).
				First(&storedToken).Error; err != nil {
				t.Fatal(err)
			}

			if name != "already used" && storedToken.UsedAt != nil {
				t.Fatal("failed verification consumed the token")
			}
		})
	}
}

func TestVerifyEmail_ConcurrentUse(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)

	email := fmt.Sprintf(
		"verify-race-%d@example.test",
		time.Now().UnixNano(),
	)

	user, err := s.Register(
		email,
		"StrongPassword123!",
		"Concurrent User",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Remove committed test data after the test.
	t.Cleanup(func() {
		if err := db.Where("user_id = ?", user.ID).
			Delete(&models.UserToken{}).Error; err != nil {
			t.Errorf("cleanup tokens: %v", err)
		}

		if err := db.Delete(&models.User{}, user.ID).Error; err != nil {
			t.Errorf("cleanup user: %v", err)
		}
	})

	token, err := s.CreateToken(user.ID, "email_verify")
	if err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	results := make(chan error, 2)

	// Two goroutines attempt to consume the same token.
	attempt := func() {
		<-start
		results <- s.VerifyEmail(token)
	}

	go attempt()
	go attempt()

	// Release both goroutines.
	close(start)

	successCount := 0
	invalidCount := 0

	for i := 0; i < 2; i++ {
		err := <-results

		switch {
		case err == nil:
			successCount++

		case errors.Is(err, ErrInvalid):
			invalidCount++

		default:
			t.Fatalf("unexpected verification error: %v", err)
		}
	}

	// Exactly one request must succeed.
	if successCount != 1 || invalidCount != 1 {
		t.Fatalf(
			"successes = %d, invalid = %d; want 1 each",
			successCount,
			invalidCount,
		)
	}

	// Verify that the email is confirmed.
	var storedUser models.User
	if err := db.First(&storedUser, user.ID).Error; err != nil {
		t.Fatal(err)
	}

	if !storedUser.IsVerified {
		t.Fatal("email was not verified")
	}

	// Verify that the token is consumed.
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	var storedToken models.UserToken
	if err := db.Where("token_hash = ?", tokenHash).
		First(&storedToken).Error; err != nil {
		t.Fatal(err)
	}

	if storedToken.UsedAt == nil {
		t.Fatal("token was not consumed")
	}
}

func TestCreateToken_BannedUser(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user, err := s.Register(
		"banned-token@example.test",
		"StrongPassword123!",
		"Banned User",
	)
	if err != nil {
		t.Fatal(err)
	}

	testutil.Ban(t, tx, user, nil)

	resetToken, err := s.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatalf("password_reset should be allowed: %v", err)
	}

	if resetToken == "" {
		t.Fatal("password_reset token is empty")
	}

	verifyToken, err := s.CreateToken(user.ID, "email_verify")
	if !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("email_verify error = %v; want ErrNotAllowed", err)
	}

	if verifyToken != "" {
		t.Fatal("banned user received email_verify token")
	}

	hash := sha256.Sum256([]byte(resetToken))
	tokenHash := hex.EncodeToString(hash[:])

	var stored models.UserToken
	if err := tx.Where("token_hash = ?", tokenHash).
		First(&stored).Error; err != nil {
		t.Fatal(err)
	}

	if stored.Purpose != "password_reset" {
		t.Fatalf("token purpose = %q; want password_reset", stored.Purpose)
	}

	var count int64
	if err := tx.Model(&models.UserToken{}).
		Where("user_id = ?", user.ID).
		Count(&count).Error; err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("token count = %d; want 1", count)
	}
}

func TestResetPassword_BannedUser(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	oldPassword := "OldPassword123!"
	newPassword := "NewPassword456!"

	user, err := s.Register(
		"banned-reset@example.test",
		oldPassword,
		"Banned User",
	)
	if err != nil {
		t.Fatal(err)
	}

	testutil.Ban(t, tx, user, nil)

	token, err := s.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatalf("banned user could not create reset token: %v", err)
	}

	if err := s.ResetPassword(token, newPassword); err != nil {
		t.Fatalf("banned user could not reset password: %v", err)
	}

	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	var storedToken models.UserToken
	if err := tx.Where("token_hash = ?", tokenHash).
		First(&storedToken).Error; err != nil {
		t.Fatal(err)
	}

	if storedToken.UsedAt == nil {
		t.Fatal("reset token was not consumed")
	}

	if _, err := s.Authenticate(user.Email, oldPassword); !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("old password error = %v; want ErrNotAllowed", err)
	}

	if _, err := s.Authenticate(user.Email, newPassword); err != nil {
		t.Fatalf("new password rejected: %v", err)
	}

	newName := "Changed Name"
	_, err = s.UpdateProfile(user.ID, &newName, nil, nil)
	if !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("profile update error = %v; want ErrNotAllowed", err)
	}
}

func TestVerifyEmail_BannedUser(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user, err := s.Register(
		"banned-verify@example.test",
		"StrongPassword123!",
		"Banned User",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Generate a token before banning the user.
	token, err := s.CreateToken(user.ID, "email_verify")
	if err != nil {
		t.Fatal(err)
	}

	// Ban the user permanently.
	testutil.Ban(t, tx, user, nil)

	// Email verification must be rejected.
	err = s.VerifyEmail(token)
	if !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("error = %v; want ErrNotAllowed", err)
	}

	// The user must remain unverified.
	var storedUser models.User
	if err := tx.First(&storedUser, user.ID).Error; err != nil {
		t.Fatal(err)
	}

	if storedUser.IsVerified {
		t.Fatal("banned user was able to verify email")
	}

	// The token must remain unused.
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	var storedToken models.UserToken
	if err := tx.Where("token_hash = ?", tokenHash).
		First(&storedToken).Error; err != nil {
		t.Fatal(err)
	}

	if storedToken.UsedAt != nil {
		t.Fatal("rejected verification consumed the token")
	}
}

func TestUpdateProfile_AvatarURLValidation(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user, err := s.Register(
		"avatar-validation@example.test",
		"StrongPassword123!",
		"Avatar User",
	)
	if err != nil {
		t.Fatal(err)
	}

	invalidURLs := []string{
		"javascript:alert(1)",
		"data:image/png;base64,abc",
		"/avatar.png",
		"//example.com/avatar.png",
		"ftp://example.com/avatar.png",
		"https:///avatar.png",
		"https://user:pass@example.com/avatar.png",
		"https://",
	}

	for _, value := range invalidURLs {
		t.Run(value, func(t *testing.T) {
			_, err := s.UpdateProfile(user.ID, nil, nil, &value)
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("error = %v; want ErrInvalid", err)
			}

			stored, err := s.Profile(user.ID)
			if err != nil {
				t.Fatal(err)
			}

			if stored.AvatarURL != "" {
				t.Fatalf("invalid avatar URL was saved: %q", stored.AvatarURL)
			}
		})
	}

	validURL := " https://example.com/avatar.png "

	updated, err := s.UpdateProfile(user.ID, nil, nil, &validURL)
	if err != nil {
		t.Fatal(err)
	}

	if updated.AvatarURL != "https://example.com/avatar.png" {
		t.Fatalf("unexpected avatar URL: %q", updated.AvatarURL)
	}

	empty := ""
	updated, err = s.UpdateProfile(user.ID, nil, nil, &empty)
	if err != nil {
		t.Fatal(err)
	}

	if updated.AvatarURL != "" {
		t.Fatal("avatar URL was not cleared")
	}

	stored, err := s.Profile(user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.AvatarURL != "" {
		t.Fatal("cleared avatar URL was not persisted")
	}
}

func TestUserByEmail(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	created, err := s.Register("lookup@example.test", "StrongPassword123!", "Lookup User")
	if err != nil {
		t.Fatal(err)
	}

	found, err := s.UserByEmail("  LOOKUP@example.test  ")
	if err != nil {
		t.Fatalf("UserByEmail: %v", err)
	}
	if found.ID != created.ID || found.Email != created.Email || found.PasswordHash != "" {
		t.Fatalf("UserByEmail returned %+v", found)
	}

	if _, err := s.UserByEmail("unknown@example.test"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown email error = %v, want ErrNotFound", err)
	}
	if _, err := s.UserByEmail("not-an-email"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid email error = %v, want ErrInvalid", err)
	}
}

func TestResetPassword_EndsAllSessions(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user, err := s.Register("reset-sessions@example.test", "OldPassword123!", "Reset Sessions")
	if err != nil {
		t.Fatal(err)
	}
	short, _, err := s.CreateSession(user.ID, false)
	if err != nil {
		t.Fatalf("CreateSession (short): %v", err)
	}
	long, _, err := s.CreateSession(user.ID, true)
	if err != nil {
		t.Fatalf("CreateSession (long): %v", err)
	}

	token, err := s.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	if err := s.ResetPassword(token, "NewPassword456!"); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}

	var count int64
	if err := tx.Model(&models.Session{}).Where("user_id = ?", user.ID).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 0 {
		t.Fatalf("%d sessions left after reset", count)
	}
	for _, value := range []string{short, long} {
		if _, err := s.SessionUser(value); !errors.Is(err, ErrNotFound) {
			t.Fatalf("session error = %v, want ErrNotFound", err)
		}
	}
}
