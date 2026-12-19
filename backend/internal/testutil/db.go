package testutil

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/database"
	"gorm.io/gorm"
)

// NewDB creates a fresh test database connection. It reads TEST_DATABASE_URL,
// validates that the database name ends with _test, connects, drops and
// recreates the public schema, runs migrations, and registers cleanup to close
// the underlying sql.DB.
func NewDB(t *testing.T) *gorm.DB {
	t.Helper()

	rawURL := os.Getenv("TEST_DATABASE_URL")
	if rawURL == "" {
		t.Fatal("TEST_DATABASE_URL is required")
	}

	if err := validateTestDBName(rawURL); err != nil {
		t.Fatal(err)
	}

	db, err := database.Connect(rawURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB: %v", err)
	}

	tx := db.Begin()
	if tx.Error != nil {
		sqlDB.Close()
		t.Fatalf("begin: %v", tx.Error)
	}
	if err := tx.Exec("DROP SCHEMA public CASCADE").Error; err != nil {
		tx.Rollback()
		sqlDB.Close()
		t.Fatalf("drop schema: %v", err)
	}
	if err := tx.Exec("CREATE SCHEMA public").Error; err != nil {
		tx.Rollback()
		sqlDB.Close()
		t.Fatalf("create schema: %v", err)
	}
	if err := tx.Commit().Error; err != nil {
		sqlDB.Close()
		t.Fatalf("commit: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		sqlDB.Close()
		t.Fatalf("migrate: %v", err)
	}

	t.Cleanup(func() {
		sqlDB.Close()
	})

	return db
}

// validateTestDBName validates that a PostgreSQL URL refers to a test database.
// url.Parse already percent-decodes u.Path, so we validate the decoded name
// directly without a second PathUnescape.
func validateTestDBName(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid database URL: %w", err)
	}

	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return fmt.Errorf("unsupported scheme %q, expected postgres:// or postgresql://", u.Scheme)
	}

	if u.Host == "" {
		return fmt.Errorf("missing host in database URL")
	}

	// Reject opaque or authority-less URLs that pgx could interpret differently.
	if u.Opaque != "" || u.User != nil && u.User.Username() == "" && strings.Contains(rawURL, "@") {
		return fmt.Errorf("ambiguous database URL form")
	}

	// Parse query, rejecting malformed encoding. Query parameters dbname/database
	// can override the connected database name and must be rejected.
	if _, err := url.ParseQuery(u.RawQuery); err != nil {
		return fmt.Errorf("invalid query in database URL: %w", err)
	}
	q := u.Query()
	for _, key := range []string{"dbname", "database"} {
		if q.Has(key) {
			return fmt.Errorf("query parameter %q is not allowed", key)
		}
	}

	// Path must be exactly /dbname (single segment). url.Parse already decoded
	// percent-encoding in u.Path, so this is the actual database name pgx uses.
	path := u.Path
	if path == "" || path == "/" {
		return fmt.Errorf("missing database name in URL path")
	}

	// Reject leading // (empty first segment) and multiple path segments.
	if strings.HasPrefix(path, "//") {
		return fmt.Errorf("database name must not start with //")
	}

	segments := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(segments) != 1 {
		return fmt.Errorf("database name must be a single path segment")
	}

	dbName := segments[0]

	if dbName == "" {
		return fmt.Errorf("empty database name")
	}

	// Reject path traversal and unsafe path forms.
	if strings.Contains(dbName, "..") || dbName == "." {
		return fmt.Errorf("database name must not contain path traversal")
	}

	// Must end with _test.
	if !strings.HasSuffix(dbName, "_test") {
		return fmt.Errorf("database name %q must end with _test", dbName)
	}

	return nil
}
