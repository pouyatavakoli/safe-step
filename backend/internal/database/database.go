package database

import _ "embed"

import (
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

//go:embed constraints.sql
var constraintsSQL string

// Connect opens a connection to the PostgreSQL database at the given URL.
func Connect(url string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(url), &gorm.Config{TranslateError: true})
}

// Migrate runs AutoMigrate on all models and then executes the embedded
// constraints.sql file.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(models.All()...); err != nil {
		return err
	}
	return db.Exec(constraintsSQL).Error
}
