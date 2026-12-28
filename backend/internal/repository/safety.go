package repository

import (
	"errors"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SafetySummaryUser is the trust data needed to score a safety summary.
type SafetySummaryUser struct {
	ID         uint
	TrustScore float64
}

// SafetyNoteValueRow is one selected option together with the keys needed to
// present it in a summary line.
type SafetyNoteValueRow struct {
	ContentID    uint
	DimensionID  uint
	OptionID     uint
	DimensionKey string
	OptionKey    string
}

func ListActiveSafetyDimensions(tx *gorm.DB) ([]models.SafetyDimension, error) {
	dimensions := []models.SafetyDimension{}
	err := tx.Where("is_active = ?", true).
		Order("sort_order ASC, id ASC").
		Find(&dimensions).Error
	return dimensions, err
}

func ListActiveSafetyOptions(tx *gorm.DB) ([]models.SafetyOption, error) {
	options := []models.SafetyOption{}
	err := tx.Where("is_active = ?", true).
		Order("sort_order ASC, id ASC").
		Find(&options).Error
	return options, err
}

// ListSafetyDimensions returns every dimension ordered by sort order then id.
func ListSafetyDimensions(tx *gorm.DB) ([]models.SafetyDimension, error) {
	dimensions := []models.SafetyDimension{}
	err := tx.Order("sort_order ASC, id ASC").
		Find(&dimensions).Error
	return dimensions, err
}

// ListSafetyOptions returns every option ordered by sort order then id.
func ListSafetyOptions(tx *gorm.DB) ([]models.SafetyOption, error) {
	options := []models.SafetyOption{}
	err := tx.Order("sort_order ASC, id ASC").
		Find(&options).Error
	return options, err
}

func GetSafetyDimension(tx *gorm.DB, id uint) (models.SafetyDimension, error) {
	var dimension models.SafetyDimension
	err := tx.First(&dimension, id).Error
	return dimension, err
}

func GetSafetyOption(tx *gorm.DB, id uint) (models.SafetyOption, error) {
	var option models.SafetyOption
	err := tx.First(&option, id).Error
	return option, err
}

// LockSafetyDimension returns the dimension and locks its row until the
// transaction ends.
func LockSafetyDimension(tx *gorm.DB, id uint) (models.SafetyDimension, error) {
	var dimension models.SafetyDimension
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&dimension, id).Error
	return dimension, err
}

// LockSafetyOption returns the option and locks its row until the
// transaction ends.
func LockSafetyOption(tx *gorm.DB, id uint) (models.SafetyOption, error) {
	var option models.SafetyOption
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&option, id).Error
	return option, err
}

func ListSafetyOptionsByIDs(tx *gorm.DB, ids []uint) ([]models.SafetyOption, error) {
	options := []models.SafetyOption{}
	if len(ids) == 0 {
		return options, nil
	}
	err := tx.Where("id IN ?", ids).
		Order("id ASC").
		Find(&options).Error
	return options, err
}

func CreateSafetyDimension(tx *gorm.DB, dimension *models.SafetyDimension) error {
	return tx.Omit(clause.Associations).Create(dimension).Error
}

func UpdateSafetyDimension(tx *gorm.DB, dimension *models.SafetyDimension) error {
	return tx.Omit(clause.Associations).Save(dimension).Error
}

func CreateSafetyOption(tx *gorm.DB, option *models.SafetyOption) error {
	return tx.Omit(clause.Associations).Create(option).Error
}

func UpdateSafetyOption(tx *gorm.DB, option *models.SafetyOption) error {
	return tx.Omit(clause.Associations).Save(option).Error
}

func CreateSafetyNoteContent(tx *gorm.DB, content *models.Content) error {
	return tx.Omit(clause.Associations).Create(content).Error
}

func CreateSafetyNoteValues(tx *gorm.DB, values []models.SafetyNoteValue) error {
	if len(values) == 0 {
		return nil
	}
	return tx.Omit(clause.Associations).Create(&values).Error
}

func GetNeighborhoodScore(tx *gorm.DB, neighborhoodID uint) (*models.NeighborhoodScore, error) {
	var score models.NeighborhoodScore
	err := tx.Where("neighborhood_id = ?", neighborhoodID).First(&score).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &score, nil
}

func ListVisibleSafetyNotes(tx *gorm.DB, neighborhoodID uint) ([]models.Content, error) {
	notes := []models.Content{}
	err := tx.Model(&models.Content{}).
		Select("id", "author_id").
		Where("neighborhood_id = ? AND kind = ? AND status = ?",
			neighborhoodID, models.ContentKindNote, models.ContentStatusVisible).
		Order("id ASC").
		Find(&notes).Error
	return notes, err
}

func ListSafetyNoteValueRows(tx *gorm.DB, contentIDs []uint) ([]SafetyNoteValueRow, error) {
	rows := []SafetyNoteValueRow{}
	if len(contentIDs) == 0 {
		return rows, nil
	}
	err := tx.Table("safety_note_values AS snv").
		Select("snv.content_id, snv.dimension_id, snv.option_id, "+
			"d.key AS dimension_key, o.key AS option_key").
		Joins("JOIN safety_dimensions AS d ON d.id = snv.dimension_id").
		Joins("JOIN safety_options AS o ON o.id = snv.option_id AND o.dimension_id = snv.dimension_id").
		Where("snv.content_id IN ?", contentIDs).
		Order("snv.content_id ASC, snv.option_id ASC").
		Scan(&rows).Error
	return rows, err
}

func ListSafetyContentVotes(tx *gorm.DB, contentIDs []uint) ([]models.ContentVote, error) {
	votes := []models.ContentVote{}
	if len(contentIDs) == 0 {
		return votes, nil
	}
	err := tx.Model(&models.ContentVote{}).
		Select("user_id", "content_id", "value").
		Where("content_id IN ?", contentIDs).
		Order("content_id ASC, user_id ASC").
		Find(&votes).Error
	return votes, err
}

// ListEligibleSafetySummaryUsers returns trust scores only for users that do
// not have an active ban at now.
func ListEligibleSafetySummaryUsers(
	tx *gorm.DB,
	userIDs []uint,
	now time.Time,
) ([]SafetySummaryUser, error) {
	users := []SafetySummaryUser{}
	if len(userIDs) == 0 {
		return users, nil
	}
	err := tx.Table("users AS u").
		Select("u.id, u.trust_score").
		Where("u.id IN ?", userIDs).
		Where(`NOT EXISTS (
			SELECT 1 FROM bans AS b
			WHERE b.user_id = u.id
			  AND b.lifted_at IS NULL
			  AND (b.ends_at IS NULL OR b.ends_at > ?)
		)`, now).
		Order("u.id ASC").
		Scan(&users).Error
	return users, err
}
