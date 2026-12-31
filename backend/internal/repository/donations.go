package repository

import (
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CreateDonation inserts one donation without touching its associations.
func CreateDonation(tx *gorm.DB, donation *models.Donation) error {
	return tx.Omit(clause.Associations).Create(donation).Error
}

// GetDonationForUpdate locks and returns one donation, deleted ones included.
func GetDonationForUpdate(tx *gorm.DB, donationID uint) (models.Donation, error) {
	var donation models.Donation
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&donation, donationID).Error
	return donation, err
}

// FinishDonation stores the result and finish time of a donation.
func FinishDonation(tx *gorm.DB, donationID uint, result string, now time.Time) error {
	return tx.Model(&models.Donation{}).
		Where("id = ?", donationID).
		Updates(map[string]any{
			"status":      result,
			"finished_at": now,
		}).Error
}

// ListDonationsByUser returns one page of a person's donations, newest first.
func ListDonationsByUser(tx *gorm.DB, userID uint, limit, offset int) ([]models.Donation, error) {
	rows := []models.Donation{}
	err := tx.Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Limit(limit).Offset(offset).
		Find(&rows).Error
	return rows, err
}

// CountDonationsByUser returns how many donations a person has.
func CountDonationsByUser(tx *gorm.DB, userID uint) (int64, error) {
	var total int64
	err := tx.Model(&models.Donation{}).Where("user_id = ?", userID).Count(&total).Error
	return total, err
}

// GetDonationForUser returns one donation only when it belongs to userID.
func GetDonationForUser(tx *gorm.DB, userID, donationID uint) (models.Donation, error) {
	var donation models.Donation
	err := tx.Where("id = ? AND user_id = ?", donationID, userID).First(&donation).Error
	return donation, err
}

// CatDonor is a person whose public name may appear with the cats.
type CatDonor struct {
	ID          uint
	DisplayName string
}

// ListCatDonors returns every non-deleted person with at least one paid,
// non-deleted, non-anonymous donation.
func ListCatDonors(tx *gorm.DB) ([]CatDonor, error) {
	rows := []CatDonor{}
	err := tx.Table("donations").
		Select("DISTINCT users.id, users.display_name").
		Joins("JOIN users ON users.id = donations.user_id").
		Where("donations.status = ? AND donations.deleted_at IS NULL AND donations.anonymous = ?", "paid", false).
		Where("users.deleted_at IS NULL").
		Order("users.id ASC").
		Scan(&rows).Error
	return rows, err
}
