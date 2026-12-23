package repository

import (
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

// ListVisibleContent returns visible content for a neighborhood, sorted and
// paginated in SQL. kind=="" or kind=="all" means all visible non-comment
// content; otherwise the rows are filtered to that exact kind (comment
// included when explicitly requested).
func ListVisibleContent(tx *gorm.DB, neighborhoodID uint, kind, sortBy string, limit, offset int) ([]models.Content, error) {
	var contents []models.Content
	query := tx.Model(&models.Content{}).
		Where("neighborhood_id = ? AND status = ?", neighborhoodID, models.ContentStatusVisible)
	switch {
	case kind == "" || kind == "all":
		query = query.Where("kind != ?", models.ContentKindComment)
	default:
		query = query.Where("kind = ?", kind)
	}
	switch sortBy {
	case "new":
		query = query.Order("created_at DESC, id DESC")
	case "top":
		query = query.Order("score DESC, created_at DESC, id DESC")
	case "hot":
		query = query.Order(
			"(CASE WHEN score > 0 THEN 1 WHEN score < 0 THEN -1 ELSE 0 END) * " +
				"(LOG(GREATEST(ABS(score), 1)) / LOG(10)) + " +
				"FLOOR(EXTRACT(epoch FROM created_at)) / 45000.0 DESC, id DESC",
		)
	}
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	if err := query.Find(&contents).Error; err != nil {
		return nil, err
	}
	if contents == nil {
		contents = []models.Content{}
	}
	return contents, nil
}

// ListOpenCityContentByUser returns the visible content one user wrote in open
// cities, newest first.
func ListOpenCityContentByUser(tx *gorm.DB, userID uint) ([]models.Content, error) {
	contents := []models.Content{}
	err := tx.Model(&models.Content{}).
		Joins("JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Where("contents.author_id = ? AND contents.status = ? AND cities.status = ?",
			userID, models.ContentStatusVisible, "open").
		Order("contents.created_at DESC, contents.id DESC").
		Find(&contents).Error
	return contents, err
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
