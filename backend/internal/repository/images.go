package repository

import (
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ListReviewImages returns the images of each review in their order, without
// their data.
func ListReviewImages(tx *gorm.DB, contentIDs []uint) (map[uint][]models.Image, error) {
	images := make(map[uint][]models.Image, len(contentIDs))
	if len(contentIDs) == 0 {
		return images, nil
	}
	rows := []models.Image{}
	err := tx.Omit("data").
		Where("content_id IN ?", contentIDs).
		Order("position, id").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		images[*row.ContentID] = append(images[*row.ContentID], row)
	}
	return images, nil
}

// LockImages returns the images with these ids and the images of the review,
// without their data, and locks them until the transaction ends.
func LockImages(tx *gorm.DB, contentID uint, ids []uint) ([]models.Image, error) {
	rows := []models.Image{}
	query := tx.Where("content_id = ?", contentID)
	if len(ids) > 0 {
		query = query.Or("id IN ?", ids)
	}
	err := tx.Omit("data").
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where(query).
		Order("id").
		Find(&rows).Error
	return rows, err
}

// AttachImage gives an image to a review at a position.
func AttachImage(tx *gorm.DB, id, contentID uint, position int) error {
	return tx.Model(&models.Image{}).
		Where("id = ?", id).
		Updates(map[string]any{"content_id": contentID, "position": position}).Error
}

func DeleteImages(tx *gorm.DB, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	return tx.Where("id IN ?", ids).Delete(&models.Image{}).Error
}

// DeleteReviewParts deletes the ratings and images of a review.
func DeleteReviewParts(tx *gorm.DB, contentID uint) error {
	if err := tx.Where("content_id = ?", contentID).Delete(&models.ReviewAspect{}).Error; err != nil {
		return err
	}
	return tx.Where("content_id = ?", contentID).Delete(&models.Image{}).Error
}

// DeleteWaitingImages deletes what a person uploaded and never published.
func DeleteWaitingImages(tx *gorm.DB, uploaderID uint) error {
	return tx.Where("uploader_id = ? AND content_id IS NULL", uploaderID).
		Delete(&models.Image{}).Error
}

// DeleteWaitingImagesBefore deletes the waiting images of everybody that were
// uploaded before a time.
func DeleteWaitingImagesBefore(tx *gorm.DB, before time.Time) error {
	return tx.Where("content_id IS NULL AND created_at < ?", before).
		Delete(&models.Image{}).Error
}

func CountWaitingImages(tx *gorm.DB, uploaderID uint) (int64, error) {
	var count int64
	err := tx.Model(&models.Image{}).
		Where("uploader_id = ? AND content_id IS NULL", uploaderID).
		Count(&count).Error
	return count, err
}

func CreateImage(tx *gorm.DB, image *models.Image) error {
	return tx.Omit(clause.Associations).Create(image).Error
}

// ImagePlace is an image without its data, and what decides who may see it. The
// fields after URL are empty for a waiting image.
type ImagePlace struct {
	UploaderID    uint
	ContentID     *uint
	URL           string
	ContentStatus string
	CityID        uint
	PlaceOpen     bool
}

func GetImagePlace(tx *gorm.DB, id uint) (ImagePlace, error) {
	var place ImagePlace
	err := tx.Table("images").
		Select("images.uploader_id, images.content_id, images.url, "+
			"coalesce(contents.status, '') AS content_status, "+
			"coalesce(neighborhoods.city_id, 0) AS city_id, "+
			"coalesce(neighborhoods.status = 'open' AND cities.status = 'open', false) AS place_open").
		Joins("LEFT JOIN contents ON contents.id = images.content_id").
		Joins("LEFT JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
		Joins("LEFT JOIN cities ON cities.id = neighborhoods.city_id").
		Where("images.id = ?", id).
		Take(&place).Error
	return place, err
}

func GetImageData(tx *gorm.DB, id uint) ([]byte, error) {
	var image models.Image
	err := tx.Select("data").Where("id = ?", id).Take(&image).Error
	return image.Data, err
}
