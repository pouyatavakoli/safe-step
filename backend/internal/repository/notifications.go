package repository

import (
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

func CreateNotification(tx *gorm.DB, notification *models.Notification) error {
	return tx.Create(notification).Error
}

func ListNotifications(tx *gorm.DB, userID uint, limit, offset int) ([]models.Notification, error) {
	notifications := []models.Notification{}

	err := tx.
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error

	return notifications, err
}

func CountNotifications(tx *gorm.DB, userID uint) (int64, error) {
	var count int64

	err := tx.Model(&models.Notification{}).
		Where("user_id = ?", userID).
		Count(&count).Error

	return count, err
}

func CountUnreadNotifications(tx *gorm.DB, userID uint) (int64, error) {
	var count int64

	err := tx.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", userID).
		Count(&count).Error

	return count, err
}

func MarkAllNotificationsRead(tx *gorm.DB, userID uint) error {
	return tx.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", userID).
		Update("is_read", true).Error
}

func NotificationActors(tx *gorm.DB, ids []uint) (map[uint]models.User, error) {
	users := []models.User{}

	if len(ids) == 0 {
		return map[uint]models.User{}, nil
	}

	if err := tx.Where("id IN ?", ids).Find(&users).Error; err != nil {
		return nil, err
	}

	result := make(map[uint]models.User, len(users))
	for _, user := range users {
		result[user.ID] = user
	}

	return result, nil
}

func NotificationContents(tx *gorm.DB, ids []uint) (map[uint]models.Content, error) {
	contents := []models.Content{}

	if len(ids) == 0 {
		return map[uint]models.Content{}, nil
	}

	if err := tx.Where("id IN ?", ids).
		Where("status <> ?", models.ContentStatusDeleted).
		Preload("Neighborhood").
		Find(&contents).Error; err != nil {
		return nil, err
	}

	result := make(map[uint]models.Content, len(contents))
	for _, content := range contents {
		result[content.ID] = content
	}

	return result, nil
}

func NotificationNeighborhoods(tx *gorm.DB, ids []uint) (map[uint]models.Neighborhood, error) {
	neighborhoods := []models.Neighborhood{}

	if len(ids) == 0 {
		return map[uint]models.Neighborhood{}, nil
	}

	if err := tx.Where("id IN ?", ids).
		Preload("City").
		Find(&neighborhoods).Error; err != nil {
		return nil, err
	}

	result := make(map[uint]models.Neighborhood, len(neighborhoods))
	for _, neighborhood := range neighborhoods {
		result[neighborhood.ID] = neighborhood
	}

	return result, nil
}
