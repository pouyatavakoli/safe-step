package repository

import (
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

// ListDimensions returns active safety dimensions ordered by sort_order ASC, id ASC.
func ListDimensions(tx *gorm.DB) ([]models.SafetyDimension, error) {
	var dimensions []models.SafetyDimension
	if err := tx.Where("is_active = ?", true).
		Order("sort_order ASC, id ASC").Find(&dimensions).Error; err != nil {
		return nil, err
	}
	if dimensions == nil {
		dimensions = []models.SafetyDimension{}
	}
	return dimensions, nil
}

// ListAllDimensions returns all safety dimensions ordered by sort_order ASC, id ASC.
func ListAllDimensions(tx *gorm.DB) ([]models.SafetyDimension, error) {
	var dimensions []models.SafetyDimension
	if err := tx.Order("sort_order ASC, id ASC").Find(&dimensions).Error; err != nil {
		return nil, err
	}
	if dimensions == nil {
		dimensions = []models.SafetyDimension{}
	}
	return dimensions, nil
}

// ListOptions returns active safety options for the given dimension IDs,
// ordered by sort_order ASC, id ASC. Empty slice when none.
func ListOptions(tx *gorm.DB, dimensionIDs []uint) ([]models.SafetyOption, error) {
	var options []models.SafetyOption
	if len(dimensionIDs) == 0 {
		return []models.SafetyOption{}, nil
	}
	if err := tx.Where("is_active = ? AND dimension_id IN ?", true, dimensionIDs).
		Order("sort_order ASC, id ASC").Find(&options).Error; err != nil {
		return nil, err
	}
	if options == nil {
		options = []models.SafetyOption{}
	}
	return options, nil
}

// ListAllOptions returns all safety options ordered by sort_order ASC, id ASC.
func ListAllOptions(tx *gorm.DB) ([]models.SafetyOption, error) {
	var options []models.SafetyOption
	if err := tx.Order("sort_order ASC, id ASC").Find(&options).Error; err != nil {
		return nil, err
	}
	if options == nil {
		options = []models.SafetyOption{}
	}
	return options, nil
}

// GetDimensionByID returns one dimension by ID, or gorm.ErrRecordNotFound.
func GetDimensionByID(tx *gorm.DB, id uint) (*models.SafetyDimension, error) {
	var d models.SafetyDimension
	if err := tx.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

// GetOptionByID returns one option by ID, or gorm.ErrRecordNotFound.
func GetOptionByID(tx *gorm.DB, id uint) (*models.SafetyOption, error) {
	var o models.SafetyOption
	if err := tx.First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

// ListVisibleNotes returns visible kind=note contents in a neighborhood.
func ListVisibleNotes(tx *gorm.DB, neighborhoodID uint) ([]models.Content, error) {
	var notes []models.Content
	if err := tx.Where(
		"neighborhood_id = ? AND kind = ? AND status = ?",
		neighborhoodID, models.ContentKindNote, models.ContentStatusVisible,
	).Find(&notes).Error; err != nil {
		return nil, err
	}
	if notes == nil {
		notes = []models.Content{}
	}
	return notes, nil
}

// ListNoteValues returns safety_note_values for the given content IDs.
func ListNoteValues(tx *gorm.DB, contentIDs []uint) ([]models.SafetyNoteValue, error) {
	var values []models.SafetyNoteValue
	if len(contentIDs) == 0 {
		return []models.SafetyNoteValue{}, nil
	}
	if err := tx.Where("content_id IN ?", contentIDs).Find(&values).Error; err != nil {
		return nil, err
	}
	if values == nil {
		values = []models.SafetyNoteValue{}
	}
	return values, nil
}

// ListContentVotes returns content_votes for the given content IDs.
func ListContentVotes(tx *gorm.DB, contentIDs []uint) ([]models.ContentVote, error) {
	var votes []models.ContentVote
	if len(contentIDs) == 0 {
		return []models.ContentVote{}, nil
	}
	if err := tx.Where("content_id IN ?", contentIDs).Find(&votes).Error; err != nil {
		return nil, err
	}
	if votes == nil {
		votes = []models.ContentVote{}
	}
	return votes, nil
}

// GetUsersByIDs returns users with the given IDs.
func GetUsersByIDs(tx *gorm.DB, ids []uint) ([]models.User, error) {
	var users []models.User
	if len(ids) == 0 {
		return []models.User{}, nil
	}
	if err := tx.Where("id IN ?", ids).Find(&users).Error; err != nil {
		return nil, err
	}
	if users == nil {
		users = []models.User{}
	}
	return users, nil
}

// GetNeighborhoodScore returns the stored score for a neighborhood, or
// gorm.ErrRecordNotFound when absent.
func GetNeighborhoodScore(tx *gorm.DB, neighborhoodID uint) (*models.NeighborhoodScore, error) {
	var score models.NeighborhoodScore
	if err := tx.First(&score, neighborhoodID).Error; err != nil {
		return nil, err
	}
	return &score, nil
}

// ListVisibleContentByKind returns visible content of one kind in a neighborhood,
// ordered by the given order clause with an optional limit.
func ListVisibleContentByKind(tx *gorm.DB, neighborhoodID uint, kind, order string, limit int) ([]models.Content, error) {
	var contents []models.Content
	query := tx.Where(
		"neighborhood_id = ? AND kind = ? AND status = ?",
		neighborhoodID, kind, models.ContentStatusVisible,
	).Order(order)
	if limit > 0 {
		query = query.Limit(limit)
	}
	if err := query.Find(&contents).Error; err != nil {
		return nil, err
	}
	if contents == nil {
		contents = []models.Content{}
	}
	return contents, nil
}
