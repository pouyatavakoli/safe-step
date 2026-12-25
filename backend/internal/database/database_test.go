package database_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"

	"github.com/pouyatavakoli/safe-step/backend/internal/database"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func TestConnect_LogsNoValues(t *testing.T) {
	testutil.NewDB(t)

	var buf bytes.Buffer
	db, err := database.ConnectWithLogger(os.Getenv("TEST_DATABASE_URL"), &buf)
	if err != nil {
		t.Fatalf("ConnectWithLogger: %v", err)
	}

	const email = "log-check@example.test"
	const passwordHash = "$2a$10$test-hash-that-must-not-appear-in-logs"
	for i := 0; i < 2; i++ {
		err := db.Create(&models.User{
			Email:        email,
			PasswordHash: passwordHash,
			DisplayName:  "Log Check",
			TrustScore:   1,
		}).Error
		if i == 0 && err != nil {
			t.Fatalf("first insert: %v", err)
		}
		if i == 1 && err == nil {
			t.Fatal("expected duplicate email insert to fail")
		}
	}

	logged := buf.String()
	if !strings.Contains(logged, `INSERT INTO "users"`) {
		t.Fatalf("expected SQL statement in log, got %q", logged)
	}
	if strings.Contains(logged, email) || strings.Contains(logged, passwordHash) {
		t.Fatalf("log contains email or password hash: %q", logged)
	}
}

func TestMigrate_Twice(t *testing.T) {
	db := testutil.NewDB(t)
	if err := database.Migrate(db); err != nil {
		t.Fatalf("second Migrate() returned error: %v", err)
	}
}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	// NewDB validates TEST_DATABASE_URL and initializes only the test database.
	db := testutil.NewDB(t)
	return db
}

func installLegacyAdminSchema(t *testing.T, db *gorm.DB, includeGrantFK bool) (uint, uint) {
	t.Helper()
	user := &models.User{Email: "legacy-admin@example.test", PasswordHash: "hash", DisplayName: "Legacy Admin", Bio: "", AvatarURL: ""}
	if err := db.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	removed := &models.User{Email: "legacy-removed@example.test", PasswordHash: "hash", DisplayName: "Removed Admin", Bio: "", AvatarURL: ""}
	if err := db.Create(removed).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE admins (user_id bigint PRIMARY KEY, is_owner boolean NULL, appointed_by_id bigint NULL, appointed_at timestamptz NULL, removed_at timestamptz NULL)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO admins(user_id,is_owner,appointed_by_id,appointed_at,removed_at) VALUES (?,true,?,TIMESTAMPTZ '2025-01-02 03:04:05+00',NULL),(?,false,NULL,TIMESTAMPTZ '2025-02-03 04:05:06+00',TIMESTAMPTZ '2025-03-04 05:06:07+00')", user.ID, user.ID, removed.ID).Error; err != nil {
		t.Fatal(err)
	}
	if includeGrantFK {
		// Replace any new-schema FK with the legacy FK to admins.
		if err := db.Exec(`DO $$ DECLARE c record; BEGIN FOR c IN SELECT conname FROM pg_constraint WHERE conrelid='admin_grants'::regclass AND contype='f' AND conkey=ARRAY[(SELECT attnum FROM pg_attribute WHERE attrelid='admin_grants'::regclass AND attname='admin_id')]::smallint[] LOOP EXECUTE format('ALTER TABLE admin_grants DROP CONSTRAINT %I', c.conname); END LOOP; END $$`).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Exec("ALTER TABLE admin_grants ADD CONSTRAINT fk_admin_grants_admin FOREIGN KEY (admin_id) REFERENCES admins(user_id)").Error; err != nil {
			t.Fatal(err)
		}
	}
	return user.ID, removed.ID
}

func TestMigrate_LegacyAdminTransfer(t *testing.T) {
	db := openTestDB(t)
	activeID, removedID := installLegacyAdminSchema(t, db, true)
	if err := database.Migrate(db); err != nil {
		t.Fatalf("upgrade legacy admins: %v", err)
	}
	for _, tc := range []struct {
		id           uint
		admin, owner bool
		appointedBy  *uint
		appointedAt  string
		removedAt    *string
	}{{activeID, true, true, &activeID, "2025-01-02 03:04:05+00", nil}, {removedID, false, false, nil, "2025-02-03 04:05:06+00", strPtr("2025-03-04 05:06:07+00")}} {
		var got struct {
			IsAdmin       bool
			IsOwner       *bool
			AppointedByID *uint
			AppointedAt   *string
			RemovedAt     *string
		}
		if err := db.Raw("SELECT is_admin,is_owner,appointed_by_id,appointed_at::text,removed_at::text FROM users WHERE id=?", tc.id).Scan(&got).Error; err != nil {
			t.Fatal(err)
		}
		if got.IsAdmin != tc.admin || got.IsOwner == nil || *got.IsOwner != tc.owner {
			t.Errorf("user %d admin/owner attributes = %v/%v", tc.id, got.IsAdmin, got.IsOwner)
		}
		if !sameUint(got.AppointedByID, tc.appointedBy) || got.AppointedAt == nil || *got.AppointedAt != tc.appointedAt || !sameString(got.RemovedAt, tc.removedAt) {
			t.Errorf("user %d migrated attributes differ: %+v", tc.id, got)
		}
	}
	assertLegacyUpgradeCatalog(t, db)
	var n int64
	if err := db.Raw("SELECT count(*) FROM pg_tables WHERE schemaname='public' AND tablename='admins'").Scan(&n).Error; err != nil || n != 0 {
		t.Fatalf("admins table remains or query failed: count=%d err=%v", n, err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("second migration: %v", err)
	}
	var after int64
	if err := db.Raw("SELECT count(*) FROM users WHERE id IN (?,?) AND is_admin", activeID, removedID).Scan(&after).Error; err != nil || after != 1 {
		t.Fatalf("second migration changed data: active count=%d err=%v", after, err)
	}
}

func TestMigrate_LegacyWithoutAdminGrantFK(t *testing.T) {
	db := openTestDB(t)
	installLegacyAdminSchema(t, db, false)
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migration without old grant FK: %v", err)
	}
	assertLegacyUpgradeCatalog(t, db)
}

func TestMigrate_LegacyTransferRollback(t *testing.T) {
	db := openTestDB(t)
	user := &models.User{Email: "orphan-owner@example.test", PasswordHash: "hash", DisplayName: "Orphan", Bio: "", AvatarURL: ""}
	if err := db.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE admins (user_id bigint PRIMARY KEY, is_owner boolean NULL, appointed_by_id bigint NULL, appointed_at timestamptz NULL, removed_at timestamptz NULL)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO admins(user_id,is_owner,appointed_by_id,appointed_at,removed_at) VALUES (999999,true,NULL,TIMESTAMPTZ '2025-04-05 06:07:08+00',NULL),(?,false,?,TIMESTAMPTZ '2025-05-06 07:08:09+00',TIMESTAMPTZ '2025-06-07 08:09:10+00')", user.ID, user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`DO $$ DECLARE c record; BEGIN FOR c IN SELECT conname FROM pg_constraint WHERE conrelid='admin_grants'::regclass AND contype='f' AND conkey=ARRAY[(SELECT attnum FROM pg_attribute WHERE attrelid='admin_grants'::regclass AND attname='admin_id')]::smallint[] LOOP EXECUTE format('ALTER TABLE admin_grants DROP CONSTRAINT %I', c.conname); END LOOP; END $$`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("ALTER TABLE admin_grants ADD CONSTRAINT fk_admin_grants_admin FOREIGN KEY (admin_id) REFERENCES admins(user_id)").Error; err != nil {
		t.Fatal(err)
	}
	err := database.Migrate(db)
	if err == nil {
		t.Fatal("expected inconsistent legacy data to fail migration")
	}
	for _, tc := range []struct {
		id          uint
		owner       bool
		appointedBy *uint
		appointedAt string
		removedAt   *string
	}{{999999, true, nil, "2025-04-05 06:07:08+00", nil}, {user.ID, false, &user.ID, "2025-05-06 07:08:09+00", strPtr("2025-06-07 08:09:10+00")}} {
		var got struct {
			IsOwner       *bool
			AppointedByID *uint
			AppointedAt   *string
			RemovedAt     *string
		}
		if err := db.Raw("SELECT is_owner,appointed_by_id,appointed_at::text,removed_at::text FROM admins WHERE user_id=?", tc.id).Scan(&got).Error; err != nil {
			t.Fatalf("read rolled back legacy row %d: %v", tc.id, err)
		}
		if got.IsOwner == nil || *got.IsOwner != tc.owner || !sameUint(got.AppointedByID, tc.appointedBy) || got.AppointedAt == nil || *got.AppointedAt != tc.appointedAt || !sameString(got.RemovedAt, tc.removedAt) {
			t.Errorf("rollback changed legacy row %d: got %+v", tc.id, got)
		}
	}
	var rowCount int64
	if err := db.Raw("SELECT count(*) FROM admins").Scan(&rowCount).Error; err != nil || rowCount != 2 {
		t.Fatalf("rollback did not preserve all legacy rows: count=%d err=%v", rowCount, err)
	}
	var oldFK int64
	if err := db.Raw("SELECT count(*) FROM pg_constraint WHERE conname='fk_admin_grants_admin' AND conrelid='admin_grants'::regclass AND confrelid='admins'::regclass").Scan(&oldFK).Error; err != nil || oldFK != 1 {
		t.Fatalf("old FK not preserved: count=%d err=%v", oldFK, err)
	}
}

func assertLegacyUpgradeCatalog(t *testing.T, db *gorm.DB) {
	t.Helper()
	for _, name := range []string{"idx_users_single_owner", "idx_admin_grants_active_unique", "idx_admin_applications_pending_unique", "idx_reports_open_unique"} {
		var count int64
		if err := db.Raw("SELECT count(*) FROM pg_indexes WHERE schemaname='public' AND indexname=?", name).Scan(&count).Error; err != nil || count != 1 {
			t.Errorf("index %s count=%d err=%v", name, count, err)
		}
	}
	var fkCount int64
	if err := db.Raw("SELECT count(*) FROM pg_constraint WHERE conrelid='admin_grants'::regclass AND contype='f' AND conkey=ARRAY[(SELECT attnum FROM pg_attribute WHERE attrelid='admin_grants'::regclass AND attname='admin_id')]::smallint[] AND confrelid='users'::regclass").Scan(&fkCount).Error; err != nil || fkCount != 1 {
		t.Errorf("admin_grants.admin_id users FK count=%d err=%v", fkCount, err)
	}
}

func sameUint(a, b *uint) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
func sameString(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
func strPtr(s string) *string { return &s }
