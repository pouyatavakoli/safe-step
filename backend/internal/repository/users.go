package repository

import (
	"fmt"
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

func CreateUser(tx *gorm.DB, user *models.User) error {
	return tx.Create(user).Error
}
func GetUserByEmail(db *gorm.DB, email string) (models.User, error) {
	var user models.User

	err := db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func GetUserByID(db *gorm.DB, userID uint) (models.User, error) {
	var user models.User

	err := db.First(&user, userID).Error
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func UpdateUserProfile(db *gorm.DB, userID uint, updates map[string]any) error {
	return db.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(updates).Error
}

func GetCityByID(db *gorm.DB, cityID uint) (models.City, error) {
	var city models.City

	err := db.First(&city, cityID).Error
	if err != nil {
		return models.City{}, err
	}

	return city, nil
}

func UpsertUserCity(db *gorm.DB, userCity *models.UserCity) error {
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "user_id"},
			{Name: "city_id"},
		},
		DoUpdates: clause.AssignmentColumns(
			[]string{"relationship"},
		),
	}).Create(userCity).Error
}

func CreateUserToken(db *gorm.DB, token *models.UserToken) error {
	return db.Create(token).Error
}

func GetPasswordResetTokenForUpdate(
	db *gorm.DB,
	tokenHash string,
) (models.UserToken, error) {
	var token models.UserToken

	err := db.Clauses(clause.Locking{
		Strength: "UPDATE",
	}).
		Where(
			"token_hash = ? AND purpose = ?",
			tokenHash,
			"password_reset",
		).
		First(&token).Error

	if err != nil {
		return models.UserToken{}, err
	}

	return token, nil
}

func UpdateUserPasswordHash(
	db *gorm.DB,
	userID uint,
	passwordHash string,
) error {
	result := db.Model(&models.User{}).
		Where("id = ?", userID).
		Update("password_hash", passwordHash)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func MarkUserTokenUsed(
	db *gorm.DB,
	tokenID uint,
	usedAt time.Time,
) error {
	result := db.Model(&models.UserToken{}).
		Where("id = ? AND used_at IS NULL", tokenID).
		Update("used_at", usedAt)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func GetEmailVerifyTokenForUpdate(
	db *gorm.DB,
	tokenHash string,
) (models.UserToken, error) {
	var token models.UserToken

	err := db.Clauses(clause.Locking{
		Strength: "UPDATE",
	}).
		Where(
			"token_hash = ? AND purpose = ?",
			tokenHash,
			"email_verify",
		).
		First(&token).Error

	if err != nil {
		return models.UserToken{}, err
	}

	return token, nil
}

func MarkUserVerified(db *gorm.DB, userID uint) error {
	result := db.Model(&models.User{}).
		Where("id = ?", userID).
		Update("is_verified", true)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func GetPasswordResetTokenByHash(
	db *gorm.DB,
	tokenHash string,
) (models.UserToken, error) {
	var token models.UserToken

	err := db.Where(
		"token_hash = ? AND purpose = ?",
		tokenHash,
		"password_reset",
	).First(&token).Error

	return token, err
}

func LockUserForPasswordReset(tx *gorm.DB, userID uint) error {
	var user models.User

	return tx.Clauses(clause.Locking{
		Strength: "UPDATE",
	}).
		Select("id").
		Where("id = ?", userID).
		First(&user).Error
}

func InvalidateUnusedPasswordResetTokens(
	tx *gorm.DB,
	userID uint,
	usedAt time.Time,
) error {
	return tx.Model(&models.UserToken{}).
		Where(
			"user_id = ? AND purpose = ? AND used_at IS NULL",
			userID,
			"password_reset",
		).
		Update("used_at", usedAt).Error
}

// ListUserCities returns the cities a user is linked to.
func ListUserCities(db *gorm.DB, userID uint) ([]models.UserCity, error) {
	cities := []models.UserCity{}
	err := db.Where("user_id = ?", userID).Order("city_id ASC").Find(&cities).Error
	return cities, err
}

// InvalidateUserTokens ends every reset and verification link of a user that
// was not used yet.
func InvalidateUserTokens(tx *gorm.DB, userID uint, usedAt time.Time) error {
	return tx.Model(&models.UserToken{}).
		Where("user_id = ? AND used_at IS NULL", userID).
		Update("used_at", usedAt).Error
}

// DeleteUser removes everything that belongs to a user and empties their row.
// Reviews, comments, votes, reports and bans stay, and so does the row they point at.
func DeleteUser(tx *gorm.DB, userID uint, now time.Time) error {
	for _, owned := range []struct {
		model  any
		column string
	}{
		{&models.Session{}, "user_id"},
		{&models.UserToken{}, "user_id"},
		{&models.UserCity{}, "user_id"},
		{&models.Cat{}, "owner_id"},
		{&models.AdminApplication{}, "user_id"},
		{&models.AdminGrant{}, "admin_id"},
	} {
		if err := tx.Where(owned.column+" = ?", userID).Delete(owned.model).Error; err != nil {
			return err
		}
	}
	if err := tx.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]any{
		// Unique, and nobody can register it, because it is no email address.
		"email":         fmt.Sprintf("deleted:%d", userID),
		"password_hash": "",
		"display_name":  "",
		"bio":           "",
		"avatar_url":    "",
		"is_verified":   false,
		"is_admin":      false,
		"deleted_at":    now,
	}).Error; err != nil {
		return err
	}
	// Last, because the change above waits for everybody who is about to notify
	// this user (LockRecipient).
	return tx.Where("user_id = ?", userID).Delete(&models.Notification{}).Error
}

func DeleteUserCity(tx *gorm.DB, userID, cityID uint) error {
	return tx.Where("user_id = ? AND city_id = ?", userID, cityID).Delete(&models.UserCity{}).Error
}
