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

// DonationRow is a donation with the names of the giver and of who deleted it.
type DonationRow struct {
	models.Donation
	PersonName    string
	PersonDeleted bool
	DeletedByName string
}

func donationRowsQuery(tx *gorm.DB) *gorm.DB {
	return tx.Table("donations").
		Select(`donations.*, people.display_name AS person_name,
			people.deleted_at IS NOT NULL AS person_deleted,
			COALESCE(deleters.display_name, '') AS deleted_by_name`).
		Joins("JOIN users AS people ON people.id = donations.user_id").
		Joins("LEFT JOIN users AS deleters ON deleters.id = donations.deleted_by_id").
		Joins("LEFT JOIN cats ON cats.id = donations.cat_id").
		Joins("LEFT JOIN neighborhoods ON neighborhoods.id = cats.neighborhood_id").
		Joins("LEFT JOIN cities ON cities.id = neighborhoods.city_id")
}

// ListAdminDonations returns one page of the donations, newest first, and how
// many match. A status leaves out the deleted ones, except deleted itself.
func ListAdminDonations(tx *gorm.DB, search, status string, limit, offset int) ([]DonationRow, int64, error) {
	matching := func() *gorm.DB {
		query := donationRowsQuery(tx)
		switch status {
		case "":
		case "deleted":
			query = query.Where("donations.deleted_at IS NOT NULL")
		default:
			query = query.Where("donations.deleted_at IS NULL AND donations.status = ?", status)
		}
		if search != "" {
			query = query.Where(`concat_ws(chr(10), donations.id, people.display_name, cats.name, neighborhoods.name, cities.name)
				ILIKE ? ESCAPE '\'`, "%"+escapeLike(search)+"%")
		}
		return query
	}
	var total int64
	if err := tx.Table("(?) AS found", matching()).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := []DonationRow{}
	err := matching().Order("donations.created_at DESC, donations.id DESC").Limit(limit).Offset(offset).Scan(&rows).Error
	return rows, total, err
}

// GetAdminDonation returns one donation of anybody, deleted ones too.
func GetAdminDonation(tx *gorm.DB, donationID uint) (DonationRow, error) {
	var row DonationRow
	err := donationRowsQuery(tx).Where("donations.id = ?", donationID).Take(&row).Error
	return row, err
}

// DeleteDonation marks a donation as deleted. Its row stays for the accounts.
func DeleteDonation(tx *gorm.DB, donationID, actorID uint, reason string, now time.Time) error {
	return tx.Model(&models.Donation{}).Where("id = ?", donationID).Updates(map[string]any{
		"deleted_at": now, "deleted_by_id": actorID, "delete_reason": reason,
	}).Error
}

// PaidDonations is the money that arrived, in toman.
type PaidDonations struct {
	Month, Total, Gifts int64
}

// SumPaidDonations adds up the paid donations, deleted ones too. Month counts
// those that were paid from start until before end.
func SumPaidDonations(tx *gorm.DB, start, end time.Time) (PaidDonations, error) {
	var sums PaidDonations
	err := tx.Model(&models.Donation{}).
		Select(`COALESCE(sum(amount) FILTER (WHERE finished_at >= ? AND finished_at < ?), 0) AS month,
			COALESCE(sum(amount), 0) AS total,
			COALESCE(sum(amount) FILTER (WHERE kind = 'gift'), 0) AS gifts`, start, end).
		Where("status = ?", "paid").
		Scan(&sums).Error
	return sums, err
}
