package repository

import (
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
