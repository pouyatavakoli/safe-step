package testutil

import (
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

// sequence makes fixture names and manually assigned IDs unique within a test run.
var sequence atomic.Uint64

// AdminGrantSpec describes a permission given to an admin.
// CityID == nil means a global grant. GrantedByID must identify an existing user.
type AdminGrantSpec struct {
	PermissionKey string
	GrantedByID   uint
	CityID        *uint
	RevokedAt     *time.Time
}

// User creates and persists an ordinary test user.
func User(t *testing.T, tx *gorm.DB) models.User {
	t.Helper()

	n := sequence.Add(1)
	user := models.User{
		Email:        fmt.Sprintf("test-user-%d@example.test", n),
		PasswordHash: "test-hash",
		DisplayName:  fmt.Sprintf("Test User %d", n),
		TrustScore:   1,
	}

	if err := tx.Create(&user).Error; err != nil {
		t.Fatalf("create test user: %v", err)
	}
	return user
}

// Owner creates the single owner needed within a test transaction.
// Reuse the returned owner rather than calling Owner twice in the same test.
func Owner(t *testing.T, tx *gorm.DB) models.User {
	t.Helper()

	user := User(t, tx)
	if err := tx.Model(&user).Updates(map[string]any{
		"is_admin": true,
		"is_owner": true,
	}).Error; err != nil {
		t.Fatalf("create test owner: %v", err)
	}

	isOwner := true
	user.IsAdmin = true
	user.IsOwner = &isOwner
	return user
}

// Admin creates an admin. If grants are supplied, their GrantedByID must be
// set explicitly; the factory never creates an extra owner behind the scenes.
func Admin(t *testing.T, tx *gorm.DB, grants ...AdminGrantSpec) models.User {
	t.Helper()

	user := User(t, tx)
	if err := tx.Model(&user).Update("is_admin", true).Error; err != nil {
		t.Fatalf("create test admin: %v", err)
	}
	user.IsAdmin = true

	for _, spec := range grants {
		Grant(t, tx, user, spec)
	}
	return user
}

// Grant adds one permission to an existing admin, allowing tests to extend
// a grant set after the admin was created.
func Grant(t *testing.T, tx *gorm.DB, admin models.User, spec AdminGrantSpec) models.AdminGrant {
	t.Helper()

	if spec.PermissionKey == "" || spec.GrantedByID == 0 {
		t.Fatal("grant requires PermissionKey and GrantedByID")
	}

	permission := models.Permission{Key: spec.PermissionKey}
	if err := tx.Where("key = ?", spec.PermissionKey).FirstOrCreate(&permission).Error; err != nil {
		t.Fatalf("find or create test permission %q: %v", spec.PermissionKey, err)
	}

	grant := models.AdminGrant{
		// AdminGrant.ID is not auto-incremented in the current model.
		ID:           uint(1_000_000_000 + sequence.Add(1)),
		AdminID:      admin.ID,
		PermissionID: permission.ID,
		CityID:       spec.CityID,
		GrantedByID:  spec.GrantedByID,
		GrantedAt:    time.Now(),
		RevokedAt:    spec.RevokedAt,
	}
	if err := tx.Create(&grant).Error; err != nil {
		t.Fatalf("create test admin grant: %v", err)
	}
	return grant
}

// City creates an open or locked city (the caller chooses the status).
func City(t *testing.T, tx *gorm.DB, status string) models.City {
	t.Helper()

	n := sequence.Add(1)
	city := models.City{
		Name:   fmt.Sprintf("Test City %d", n),
		Slug:   fmt.Sprintf("test-city-%d", n),
		Status: status,
	}
	if err := tx.Create(&city).Error; err != nil {
		t.Fatalf("create test city: %v", err)
	}
	return city
}

// Neighborhood creates a neighborhood inside a previously persisted city.
func Neighborhood(t *testing.T, tx *gorm.DB, city models.City) models.Neighborhood {
	t.Helper()

	n := sequence.Add(1)
	neighborhood := models.Neighborhood{
		CityID:      city.ID,
		Name:        fmt.Sprintf("Test Neighborhood %d", n),
		Slug:        fmt.Sprintf("test-neighborhood-%d", n),
		Description: "test neighborhood",
	}
	if err := tx.Create(&neighborhood).Error; err != nil {
		t.Fatalf("create test neighborhood: %v", err)
	}
	return neighborhood
}

// Ban creates a test ban with a minimal API matching the T07 factory spec.
// It reuses an existing owner as the issuer or creates one if needed.
// A nil endsAt means a permanent ban.
func Ban(t *testing.T, tx *gorm.DB, user models.User, endsAt *time.Time) models.Ban {
	t.Helper()

	var issuer models.User
	err := tx.Where("is_owner = ? AND removed_at IS NULL", true).First(&issuer).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		issuer = Owner(t, tx)
	} else if err != nil {
		t.Fatalf("find test ban issuer: %v", err)
	}

	return BanWithIssuer(t, tx, user, issuer, endsAt, nil)
}

// BanWithIssuer is an extended fixture for scenarios needing an explicit
// issuer or a lifted ban. Most tests should use Ban instead.
func BanWithIssuer(t *testing.T, tx *gorm.DB, user, issuer models.User, endsAt, liftedAt *time.Time) models.Ban {
	t.Helper()

	ban := models.Ban{
		// Ban.ID is not auto-incremented in the current model.
		ID:         uint(1_000_000_000 + sequence.Add(1)),
		UserID:     user.ID,
		IssuedByID: issuer.ID,
		Reason:     "test ban",
		StartsAt:   time.Now().Add(-24 * time.Hour),
		EndsAt:     endsAt,
		LiftedAt:   liftedAt,
	}
	if err := tx.Create(&ban).Error; err != nil {
		t.Fatalf("create test ban: %v", err)
	}
	return ban
}
