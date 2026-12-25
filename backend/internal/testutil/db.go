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

// migratedSchema describes the schema right after this process migrated it.
// Packages share one test database and run one after another, so the first call
// in each process always migrates.
var migratedSchema string

// NewDB returns a connection to an empty, fully migrated test database. It reads
// TEST_DATABASE_URL, validates that the database name ends with _test, and
// registers cleanup to close the underlying sql.DB.
//
// Migrating is slow, so it happens only for the first test of a process and
// after a test has changed the schema. Otherwise it only empties the tables.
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

	if err := reset(db); err != nil {
		sqlDB.Close()
		t.Fatalf("reset test database: %v", err)
	}

	t.Cleanup(func() {
		sqlDB.Close()
	})

	return db
}

func reset(db *gorm.DB) error {
	if migratedSchema != "" {
		current, err := describeSchema(db)
		if err != nil {
			return err
		}
		if current == migratedSchema {
			return emptyTables(db)
		}
	}

	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DROP SCHEMA public CASCADE").Error; err != nil {
			return err
		}
		return tx.Exec("CREATE SCHEMA public").Error
	}); err != nil {
		return fmt.Errorf("recreate schema: %w", err)
	}
	if err := database.Migrate(db); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	var err error
	migratedSchema, err = describeSchema(db)
	return err
}

// describeSchema returns a digest of every table, column, constraint, index and
// trigger, so that a change to any of them is noticed.
func describeSchema(db *gorm.DB) (string, error) {
	var digest string
	err := db.Raw(`
		SELECT md5(coalesce(string_agg(line, E'\n' ORDER BY line), '')) FROM (
			SELECT 'relation ' || relkind::text || ' ' || relname AS line
			FROM pg_class WHERE relnamespace = 'public'::regnamespace
			UNION ALL
			SELECT 'column ' || c.relname || ' ' || a.attnum || ' ' || a.attname || ' ' ||
				format_type(a.atttypid, a.atttypmod) || ' ' || a.attnotnull || ' ' ||
				coalesce(pg_get_expr(d.adbin, d.adrelid), '')
			FROM pg_attribute a
			JOIN pg_class c ON c.oid = a.attrelid
			LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
			WHERE c.relnamespace = 'public'::regnamespace AND c.relkind = 'r' AND a.attnum > 0
			UNION ALL
			SELECT 'constraint ' || conrelid::regclass || ' ' || conname || ' ' || pg_get_constraintdef(oid)
			FROM pg_constraint WHERE connamespace = 'public'::regnamespace
			UNION ALL
			SELECT 'index ' || indexdef FROM pg_indexes WHERE schemaname = 'public'
			UNION ALL
			SELECT 'trigger ' || pg_get_triggerdef(t.oid)
			FROM pg_trigger t JOIN pg_class c ON c.oid = t.tgrelid
			WHERE c.relnamespace = 'public'::regnamespace AND NOT t.tgisinternal
		) lines`).Scan(&digest).Error
	return digest, err
}

// emptyTables removes every row and starts all ids from 1 again.
func emptyTables(db *gorm.DB) error {
	var tables string
	if err := db.Raw(`SELECT string_agg(format('%I.%I', schemaname, tablename), ', ')
		FROM pg_tables WHERE schemaname = 'public'`).Scan(&tables).Error; err != nil {
		return err
	}
	return db.Exec("TRUNCATE " + tables + " RESTART IDENTITY CASCADE").Error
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
