package testutil

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

const subprocessEnv = "SAFESTEP_TESTUTIL_SUBPROCESS"

func TestValidateTestDBName(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{
			name:    "valid safestep_test",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/safestep_test?sslmode=disable",
			wantErr: false,
		},
		{
			name:    "valid postgresql scheme",
			url:     "postgresql://postgres:postgres@127.0.0.1:5432/safestep_test",
			wantErr: false,
		},
		{
			name:    "reject safestep no _test suffix",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/safestep?sslmode=disable",
			wantErr: true,
		},
		{
			name:    "reject safestep_test_extra",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/safestep_test_extra?sslmode=disable",
			wantErr: true,
		},
		{
			name:    "reject empty dbname",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/?sslmode=disable",
			wantErr: true,
		},
		{
			name:    "reject path traversal",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/../safestep_test?sslmode=disable",
			wantErr: true,
		},
		{
			name:    "reject dbname query override",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/safestep_test?dbname=safestep",
			wantErr: true,
		},
		{
			name:    "reject database query override",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/safestep_test?database=safestep",
			wantErr: true,
		},
		{
			name:    "reject missing host",
			url:     "postgres:///safestep_test",
			wantErr: true,
		},
		{
			name:    "reject unsupported scheme",
			url:     "mysql://postgres:postgres@127.0.0.1:5432/safestep_test",
			wantErr: true,
		},
		{
			name:    "reject multiple path segments",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/a/safestep_test",
			wantErr: true,
		},
		{
			name:    "reject double-encoded literal-percent bypass",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/safestep%255Ftest?sslmode=disable",
			wantErr: true,
		},
		{
			name:    "reject malformed percent escape",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/%zz",
			wantErr: true,
		},
		{
			name:    "reject encoded slash extra segment",
			url:     "postgres://postgres:postgres@127.0.0.1:5432/safestep%2Ftest?sslmode=disable",
			wantErr: true,
		},
		{
			name:    "reject leading double slash",
			url:     "postgres://postgres:postgres@127.0.0.1:5432//safestep_test",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTestDBName(tt.url)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestNewDB_Success(t *testing.T) {
	db := NewDB(t)
	if db == nil {
		t.Fatal("expected non-nil db")
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
}

func TestNewDB_StartsEmpty(t *testing.T) {
	first := NewDB(t)
	firstUser := User(t, first)

	second := NewDB(t)
	var count int64
	if err := second.Table("users").Count(&count).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 0 {
		t.Fatalf("%d users left from an earlier test", count)
	}
	if user := User(t, second); user.ID != firstUser.ID {
		t.Fatalf("first id = %d, want %d as in a new database", user.ID, firstUser.ID)
	}
}

func TestNewDB_RepairsChangedSchema(t *testing.T) {
	for name, change := range map[string]string{
		"extra table":      "CREATE TABLE leftover (id int)",
		"missing table":    "DROP TABLE sessions",
		"missing column":   "ALTER TABLE users DROP COLUMN bio",
		"missing index":    "DROP INDEX idx_users_single_owner",
		"changed default":  "ALTER TABLE users ALTER COLUMN trust_score SET DEFAULT 2",
		"missing not null": "ALTER TABLE users ALTER COLUMN bio DROP NOT NULL",
	} {
		t.Run(name, func(t *testing.T) {
			db := NewDB(t)
			want := migratedSchema
			if err := db.Exec(change).Error; err != nil {
				t.Fatalf("change schema: %v", err)
			}
			if got, err := describeSchema(db); err != nil || got == want {
				t.Fatalf("change was not noticed (error %v)", err)
			}

			got, err := describeSchema(NewDB(t))
			if err != nil {
				t.Fatalf("describe schema: %v", err)
			}
			if got != want {
				t.Fatal("NewDB did not restore the schema")
			}
		})
	}
}

func TestNewDB_RefusesNonTestDatabase(t *testing.T) {
	// Subprocess: non-test database name on an unreachable port, so even a
	// regression cannot touch the real safestep database.
	cmd := exec.Command(os.Args[0], "-test.run=TestNewDB_RefusesNonTestDatabaseSubprocess")
	cmd.Env = append(os.Environ(), subprocessEnv+"=1", "TEST_DATABASE_URL=postgres://postgres:postgres@127.0.0.1:1/safestep?sslmode=disable")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected non-zero exit for non-test database, got: %s", string(out))
	}
	output := string(out)
	if !strings.Contains(output, "must end with _test") {
		t.Fatalf("expected validation message about _test suffix, got: %s", output)
	}
}

func TestNewDB_RefusesNonTestDatabaseSubprocess(t *testing.T) {
	if os.Getenv(subprocessEnv) != "1" {
		return
	}
	db := NewDB(t)
	_ = db
	t.Fatal("NewDB did not call t.Fatal")
}

func TestNewDB_MissingEnv(t *testing.T) {
	// Subprocess: TEST_DATABASE_URL unset.
	env := []string{}
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "TEST_DATABASE_URL=") {
			env = append(env, e)
		}
	}
	env = append(env, subprocessEnv+"=1")
	cmd := exec.Command(os.Args[0], "-test.run=TestNewDB_MissingEnvSubprocess")
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected non-zero exit for missing TEST_DATABASE_URL, got: %s", string(out))
	}
}

func TestNewDB_MissingEnvSubprocess(t *testing.T) {
	if os.Getenv(subprocessEnv) != "1" {
		return
	}
	db := NewDB(t)
	_ = db
	t.Fatal("NewDB did not call t.Fatal")
}
