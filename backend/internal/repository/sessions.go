package repository

import (
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

func CreateSession(tx *gorm.DB, session *models.Session) error {
	return tx.Create(session).Error
}

// GetUnexpiredSession returns the session with this hash that expires after now.
func GetUnexpiredSession(tx *gorm.DB, tokenHash string, now time.Time) (models.Session, error) {
	var session models.Session

	err := tx.Where("token_hash = ? AND expires_at > ?", tokenHash, now).
		First(&session).Error

	return session, err
}

func DeleteSessionByHash(tx *gorm.DB, tokenHash string) error {
	return tx.Where("token_hash = ?", tokenHash).Delete(&models.Session{}).Error
}

func DeleteSessionsByUser(tx *gorm.DB, userID uint) error {
	return tx.Where("user_id = ?", userID).Delete(&models.Session{}).Error
}

func DeleteSessionsExpiredBy(tx *gorm.DB, now time.Time) error {
	return tx.Where("expires_at <= ?", now).Delete(&models.Session{}).Error
}

// DeleteOtherSessions deletes the sessions of a user except the one with this hash.
func DeleteOtherSessions(tx *gorm.DB, userID uint, keepHash string) error {
	return tx.Where("user_id = ? AND token_hash != ?", userID, keepHash).Delete(&models.Session{}).Error
}
