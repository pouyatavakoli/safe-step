package database

import (
	_ "embed"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed constraints.sql
var constraintsSQL string

// The two halves of the step that turned ratings, notes, tips, photos and posts
// into reviews. AutoMigrate runs between them.
var (
	//go:embed reviews_before.sql
	reviewsBeforeSQL string
	//go:embed reviews_after.sql
	reviewsAfterSQL string
)

// Requests wait for a free connection instead of using up the 100 that
// PostgreSQL allows by default.
const (
	maxOpenConnections = 25
	maxIdleConnections = 10
	connectionLifetime = 30 * time.Minute
)

// Connect opens a connection to the PostgreSQL database at the given URL.
func Connect(url string) (*gorm.DB, error) {
	return ConnectWithLogger(url, os.Stderr)
}

// ConnectWithLogger opens a connection whose GORM logger writes to out.
// Parameter values are never logged, so emails and password hashes stay out of
// the server log; record-not-found lookups are not logged as errors either.
func ConnectWithLogger(url string, out io.Writer) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{
		TranslateError: true,
		Logger: logger.New(log.New(out, "", log.LstdFlags), logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
		}),
	})
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(maxOpenConnections)
	pool.SetMaxIdleConns(maxIdleConnections)
	pool.SetConnMaxLifetime(connectionLifetime)
	return db, nil
}

// Migrate runs the full schema migration inside a single PostgreSQL transaction:
// it detects a legacy admins table, transfers its rows into users, drops the
// legacy table, turns content from before reviews into reviews, auto-migrates
// all models, and applies constraints.sql. Any
// error rolls back every DDL and data change, so a fresh or repeated migration
// always succeeds and stays idempotent.
func Migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var legacyAdmins bool
		if err := tx.Raw(`SELECT EXISTS (
			SELECT 1 FROM pg_tables
			WHERE schemaname = 'public' AND tablename = 'admins'
		)`).Scan(&legacyAdmins).Error; err != nil {
			return err
		}

		if legacyAdmins {
			var legacyFKNames []string
			if err := tx.Raw(`SELECT conname FROM pg_constraint c
				WHERE conrelid = 'admin_grants'::regclass
				  AND contype = 'f'
				  AND c.confrelid = 'admins'::regclass
				  AND c.conkey[1] = (SELECT attnum FROM pg_attribute
				      WHERE attrelid = 'admin_grants'::regclass AND attname = 'admin_id')`).
				Scan(&legacyFKNames).Error; err != nil {
				return err
			}
			for _, name := range legacyFKNames {
				if !validConstraintName(name) {
					return fmt.Errorf("legacy migration: unsafe constraint name %q", name)
				}
				if err := tx.Exec("ALTER TABLE admin_grants DROP CONSTRAINT " + name).Error; err != nil {
					return err
				}
			}
		}

		// Only databases from before reviews still have this column.
		beforeReviews := tx.Migrator().HasTable("contents") && tx.Migrator().HasColumn("contents", "url")
		if beforeReviews {
			if err := tx.Exec(reviewsBeforeSQL).Error; err != nil {
				return fmt.Errorf("prepare reviews: %w", err)
			}
		}

		if err := tx.AutoMigrate(models.All()...); err != nil {
			return err
		}

		if beforeReviews {
			aspects := models.DefaultAspects()
			if err := tx.Create(&aspects).Error; err != nil {
				return fmt.Errorf("create aspects: %w", err)
			}
			if err := tx.Exec(reviewsAfterSQL).Error; err != nil {
				return fmt.Errorf("move old content to reviews: %w", err)
			}
		}

		if legacyAdmins {
			if err := tx.Exec(`
				UPDATE users u
				SET is_owner = a.is_owner,
					appointed_by_id = a.appointed_by_id,
					appointed_at = a.appointed_at,
					removed_at = a.removed_at,
					is_admin = (a.removed_at IS NULL)
				FROM admins a
				WHERE u.id = a.user_id
			`).Error; err != nil {
				return err
			}

			var orphans int64
			if err := tx.Raw(`SELECT count(*) FROM admins a
				WHERE NOT EXISTS (
					SELECT 1 FROM users u WHERE u.id = a.user_id
				)`).Scan(&orphans).Error; err != nil {
				return err
			}
			if orphans != 0 {
				return fmt.Errorf("legacy migration: %d admins rows have no matching users row", orphans)
			}

			var mismatched int64
			if err := tx.Raw(`SELECT count(*) FROM admins a
				JOIN users u ON u.id = a.user_id
				WHERE NOT (
					u.is_owner IS NOT DISTINCT FROM a.is_owner
					AND u.appointed_by_id IS NOT DISTINCT FROM a.appointed_by_id
					AND u.appointed_at IS NOT DISTINCT FROM a.appointed_at
					AND u.removed_at IS NOT DISTINCT FROM a.removed_at
					AND u.is_admin = (a.removed_at IS NULL)
				)`).Scan(&mismatched).Error; err != nil {
				return err
			}
			if mismatched != 0 {
				return fmt.Errorf("legacy migration: %d admins rows did not transfer exactly", mismatched)
			}

			if err := tx.Exec("DROP TABLE admins").Error; err != nil {
				return err
			}
		}

		if err := tx.Exec(constraintsSQL).Error; err != nil {
			return err
		}
		return nil
	})
}

// validConstraintName reports whether name is a safe, unquoted SQL identifier
// (letter/underscore start, then letters/digits/underscores). It guards the
// dynamically discovered legacy FK name before it is interpolated into a
// DROP CONSTRAINT statement.
func validConstraintName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		switch {
		case i == 0:
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_') {
				return false
			}
		default:
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_') {
				return false
			}
		}
	}
	return true
}
