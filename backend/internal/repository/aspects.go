package repository

import (
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AspectRatingRow is how many stars one review gives one aspect, with the label
// to show. An aspect that is switched off stays readable in old reviews.
type AspectRatingRow struct {
	ContentID, AspectID uint
	Key, Label          string
	Stars               int
	IsActive            bool
}

// ListReviewAspects returns the ratings of each review, in the order of the aspects.
func ListReviewAspects(tx *gorm.DB, contentIDs []uint) (map[uint][]AspectRatingRow, error) {
	ratings := make(map[uint][]AspectRatingRow, len(contentIDs))
	if len(contentIDs) == 0 {
		return ratings, nil
	}
	rows := []AspectRatingRow{}
	err := tx.Table("review_aspects").
		Select("review_aspects.content_id, review_aspects.aspect_id, aspects.key, aspects.label, "+
			"review_aspects.stars, aspects.is_active").
		Joins("JOIN aspects ON aspects.id = review_aspects.aspect_id").
		Where("review_aspects.content_id IN ?", contentIDs).
		Order("aspects.sort_order, aspects.id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		ratings[row.ContentID] = append(ratings[row.ContentID], row)
	}
	return ratings, nil
}

// ListAspects returns every aspect, or only the active ones, in their order.
func ListAspects(tx *gorm.DB, activeOnly bool) ([]models.Aspect, error) {
	aspects := []models.Aspect{}
	query := tx.Order("sort_order, id")
	if activeOnly {
		query = query.Where("is_active")
	}
	err := query.Find(&aspects).Error
	return aspects, err
}

// ShareAspects returns the aspects with these ids. Nobody can change them until
// the transaction ends, so an aspect is not switched off while a review uses it.
func ShareAspects(tx *gorm.DB, ids []uint) ([]models.Aspect, error) {
	aspects := []models.Aspect{}
	if len(ids) == 0 {
		return aspects, nil
	}
	err := tx.Clauses(clause.Locking{Strength: "SHARE"}).
		Where("id IN ?", ids).
		Order("id").
		Find(&aspects).Error
	return aspects, err
}

// LockAspects lets only one transaction at a time change the list of aspects.
// Others can still read it.
func LockAspects(tx *gorm.DB) error {
	return tx.Exec("LOCK TABLE aspects IN SHARE ROW EXCLUSIVE MODE").Error
}

func CreateAspect(tx *gorm.DB, aspect *models.Aspect) error {
	return tx.Create(aspect).Error
}

func UpdateAspect(tx *gorm.DB, aspect *models.Aspect) error {
	return tx.Save(aspect).Error
}

// ReplaceReviewAspects makes rows the only ratings of a review.
func ReplaceReviewAspects(tx *gorm.DB, contentID uint, rows []models.ReviewAspect) error {
	if err := tx.Where("content_id = ?", contentID).Delete(&models.ReviewAspect{}).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	return tx.Omit(clause.Associations).Create(&rows).Error
}
