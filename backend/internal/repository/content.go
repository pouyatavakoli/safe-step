package repository

import (
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

// ListVisibleContent returns visible content for a neighborhood.
// kind=="" or kind=="all" means all visible non-comment content; otherwise the
// rows are filtered to that exact kind (comment included when explicitly requested).
func ListVisibleContent(tx *gorm.DB, neighborhoodID uint, kind string) ([]models.Content, error) {
	var contents []models.Content
	query := tx.Where("neighborhood_id = ? AND status = ?", neighborhoodID, models.ContentStatusVisible)
	switch {
	case kind == "" || kind == "all":
		query = query.Where("kind != ?", models.ContentKindComment)
	default:
		query = query.Where("kind = ?", kind)
	}
	if err := query.Find(&contents).Error; err != nil {
		return nil, err
	}
	if contents == nil {
		contents = []models.Content{}
	}
	return contents, nil
}

// ThreadDescendants returns every comment whose root_id is rootID, all statuses.
func ThreadDescendants(tx *gorm.DB, rootID uint) ([]models.Content, error) {
	var descendants []models.Content
	if err := tx.Where("root_id = ?", rootID).Find(&descendants).Error; err != nil {
		return nil, err
	}
	if descendants == nil {
		descendants = []models.Content{}
	}
	return descendants, nil
}
