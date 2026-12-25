package service

import (
	"errors"
	"fmt"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ownerPermissionKeys are the ten permission keys the seed creates, in a
// fixed order so the result is deterministic.
var ownerPermissionKeys = []string{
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

// permissionDescriptions holds a human-readable description for each seed
// permission key. All are non-empty and under 200 characters.
var permissionDescriptions = map[string]string{
	PermNeighborhoodsManage: "Manage neighbourhoods in a city",
	PermContentModerate:     "Moderate content in a city",
	PermReportsReview:       "Review reports in a city",
	PermStatsView:           "View statistics in a city",
	PermCitiesManage:        "Manage cities",
	PermUsersView:           "View users",
	PermUsersBan:            "Ban users",
	PermSafetyManage:        "Manage safety dimensions and options",
	PermSettingsManage:      "Manage settings",
	PermAdminsManage:        "Manage admins and their grants",
}

// SeedOwner creates the single owner account, or returns the existing owner
// unchanged, and ensures the default permission records exist.
func (s *Service) SeedOwner(email, password string) (models.User, error) {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return models.User{}, fmt.Errorf("%w: invalid email", ErrInvalid)
	}

	if err := validatePassword(password); err != nil {
		return models.User{}, fmt.Errorf("%w: invalid password", ErrInvalid)
	}

	var owner models.User

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("is_owner = ?", true).First(&owner).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return mapDBError(err)
			}
			owner = models.User{}
		}

		if owner.ID != 0 {
			if owner.Email != normalizedEmail {
				return fmt.Errorf("%w: another owner already exists with a different email", ErrConflict)
			}
			// Same email: return the existing owner untouched, but still create
			// any missing permissions.
			owner.PasswordHash = ""
			return createMissingPermissions(tx)
		}

		// No owner exists yet. The target email must not belong to an ordinary
		// user.
		var existing models.User
		if err := tx.Where("email = ?", normalizedEmail).First(&existing).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return mapDBError(err)
			}
		} else {
			return fmt.Errorf("%w: email %s already belongs to a non-owner user", ErrConflict, normalizedEmail)
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		now := s.Now()
		isOwner := true
		owner = models.User{
			Email:        normalizedEmail,
			PasswordHash: string(hashedPassword),
			DisplayName:  "Owner",
			IsVerified:   true,
			IsAdmin:      true,
			IsOwner:      &isOwner,
			AppointedAt:  &now,
			TrustScore:   1,
		}
		if err := repository.CreateUser(tx, &owner); err != nil {
			return mapDBError(err)
		}
		if err := createMissingPermissions(tx); err != nil {
			return err
		}

		owner.PasswordHash = ""
		return nil
	})
	if err != nil {
		return models.User{}, err
	}

	return owner, nil
}

// createMissingPermissions inserts a permission row for each seed key that is
// not already present. Existing rows are never updated or overwritten.
func createMissingPermissions(tx *gorm.DB) error {
	for _, key := range ownerPermissionKeys {
		var permission models.Permission
		if err := tx.Where("key = ?", key).First(&permission).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return mapDBError(err)
			}
			permission = models.Permission{
				Key:         key,
				Description: permissionDescriptions[key],
			}
			if err := tx.Create(&permission).Error; err != nil {
				return mapDBError(err)
			}
		}
	}
	return nil
}
