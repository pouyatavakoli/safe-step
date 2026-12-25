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
