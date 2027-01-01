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

func TestMigrate_CatTables(t *testing.T) {
	db := testutil.NewDB(t)
	want := map[string][]string{
		"cats":       {"id", "owner_id", "breed", "name", "neighborhood_id", "activity", "anonymous", "ends_at", "hidden_reason", "warned", "created_at", "updated_at"},
		"cat_prices": {"breed", "weekly_price"},
		"cat_events": {"id", "cat_id", "what", "by_id", "text", "created_at"},
		"donations":  {"id", "user_id", "kind", "status", "amount", "days", "anonymous", "cat_id", "created_at", "finished_at", "deleted_at", "deleted_by_id", "delete_reason"},
	}
	for table, columns := range want {
		var exists bool
		if err := db.Raw("SELECT to_regclass(?) IS NOT NULL", "public."+table).Scan(&exists).Error; err != nil || !exists {
			t.Fatalf("table %s exists=%t err=%v", table, exists, err)
		}
		for _, column := range columns {
			var count int64
			if err := db.Raw("SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name=? AND column_name=?", table, column).Scan(&count).Error; err != nil || count != 1 {
				t.Errorf("column %s.%s count=%d err=%v", table, column, count, err)
			}
		}
	}
	for _, tc := range []struct{ table, column, fragment string }{
		{"cats", "owner_id", "FOREIGN KEY (owner_id)"},
		{"cats", "neighborhood_id", "FOREIGN KEY (neighborhood_id)"},
		{"cat_events", "cat_id", "FOREIGN KEY (cat_id)"},
		{"donations", "cat_id", "FOREIGN KEY (cat_id)"},
	} {
		var count int64
		if err := db.Raw("SELECT count(*) FROM pg_constraint WHERE conrelid=?::regclass AND contype='f' AND pg_get_constraintdef(oid) LIKE ?", tc.table, "%"+tc.fragment+"%").Scan(&count).Error; err != nil || count != 1 {
			t.Errorf("%s %s FK count=%d err=%v", tc.table, tc.column, count, err)
		}
	}
	for _, tc := range []struct {
		table string
		parts []string
	}{
		{"cats", []string{"lotus", "gardener"}},
		{"cats", []string{"sleep", "guard"}},
		{"cat_prices", []string{"1000", "50000000"}},
		{"cat_events", []string{"changed", "hidden", "shown"}},
		{"donations", []string{"gift", "cat", "extend"}},
		{"donations", []string{"pending", "paid", "cancelled", "failed"}},
		{"donations", []string{"amount", "0"}},
		{"donations", []string{"days", "gift"}},
		{"donations", []string{"deleted_at", "deleted_by_id", "delete_reason"}},
	} {
		var definitions []string
		if err := db.Raw("SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conrelid=?::regclass AND contype='c'", tc.table).Scan(&definitions).Error; err != nil {
			t.Fatalf("read %s checks: %v", tc.table, err)
		}
		found := false
		for _, definition := range definitions {
			matches := true
			for _, part := range tc.parts {
				if !strings.Contains(strings.ToLower(definition), strings.ToLower(part)) {
					matches = false
					break
				}
			}
			found = found || matches
		}
		if !found {
			t.Errorf("%s is missing a check constraint containing %q; checks=%v", tc.table, tc.parts, definitions)
		}
	}
	before := migrationCatalogDigest(t, db)
	if err := database.Migrate(db); err != nil {
		t.Fatalf("second Migrate(): %v", err)
	}
	if after := migrationCatalogDigest(t, db); after != before {
		t.Fatalf("second Migrate changed schema catalog: before=%s after=%s", before, after)
	}
}

func TestMigrate_ReplacesReportCheck(t *testing.T) {
	db := testutil.NewDB(t)
	user := &models.User{Email: "migration-report@example.test", PasswordHash: "hash", DisplayName: "Reporter", TrustScore: 1}
	if err := db.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	city := &models.City{Name: "Migration City", Slug: "migration-city", Status: "open"}
	if err := db.Create(city).Error; err != nil {
		t.Fatal(err)
	}
	neighborhood := &models.Neighborhood{CityID: city.ID, Name: "Migration District", Slug: "migration-district", Description: "Test area"}
	if err := db.Create(neighborhood).Error; err != nil {
		t.Fatal(err)
	}
	content := &models.Content{Kind: models.ContentKindReview, AuthorID: user.ID, NeighborhoodID: neighborhood.ID, Body: "Existing report target"}
	if err := db.Create(content).Error; err != nil {
		t.Fatal(err)
	}
	report := &models.Report{ReporterID: user.ID, ContentID: &content.ID, Reason: "spam", Details: "kept during upgrade", Status: "open"}
	if err := db.Create(report).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("ALTER TABLE reports DROP CONSTRAINT IF EXISTS chk_reports_one_thing").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("ALTER TABLE reports DROP CONSTRAINT IF EXISTS chk_reports_one_target").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("ALTER TABLE reports ADD CONSTRAINT chk_reports_one_target CHECK ((content_id IS NOT NULL) <> (target_user_id IS NOT NULL))").Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("upgrade old report check: %v", err)
	}
	assertReportCheckReplacement(t, db, report.ID)
	if err := database.Migrate(db); err != nil {
		t.Fatalf("repeat migration: %v", err)
	}
	assertReportCheckReplacement(t, db, report.ID)
}

func assertReportCheckReplacement(t *testing.T, db *gorm.DB, reportID uint) {
	t.Helper()
	var oldCount, newCount, rowCount int64
	if err := db.Raw("SELECT count(*) FROM pg_constraint WHERE conrelid='reports'::regclass AND conname='chk_reports_one_target'").Scan(&oldCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Raw("SELECT count(*) FROM pg_constraint WHERE conrelid='reports'::regclass AND conname='chk_reports_one_thing'").Scan(&newCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&models.Report{}).Where("id = ?", reportID).Count(&rowCount).Error; err != nil {
		t.Fatal(err)
	}
	if oldCount != 0 || newCount != 1 || rowCount != 1 {
		t.Fatalf("report check/data after migration: old=%d new=%d report=%d; want 0/1/1", oldCount, newCount, rowCount)
	}
}

func migrationCatalogDigest(t *testing.T, db *gorm.DB) string {
	t.Helper()
	var digest string
	const query = `SELECT md5(coalesce(string_agg(line, E'\\n' ORDER BY line), '')) FROM (
		SELECT 'relation ' || relkind::text || ' ' || relname AS line
		FROM pg_class WHERE relnamespace = 'public'::regnamespace
		UNION ALL
		SELECT 'column ' || c.relname || ' ' || a.attnum || ' ' || a.attname || ' ' || format_type(a.atttypid, a.atttypmod) || ' ' || a.attnotnull || ' ' || coalesce(pg_get_expr(d.adbin, d.adrelid), '')
		FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
		WHERE c.relnamespace = 'public'::regnamespace AND c.relkind = 'r' AND a.attnum > 0
		UNION ALL
		SELECT 'constraint ' || conrelid::regclass || ' ' || conname || ' ' || pg_get_constraintdef(oid) FROM pg_constraint WHERE connamespace = 'public'::regnamespace
		UNION ALL
		SELECT 'index ' || indexdef FROM pg_indexes WHERE schemaname = 'public'
	) catalog_lines`
	if err := db.Raw(query).Scan(&digest).Error; err != nil {
		t.Fatalf("read migration catalog: %v", err)
	}
	return digest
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
		if err := db.Raw("SELECT is_admin,is_owner,appointed_by_id,(appointed_at AT TIME ZONE 'UTC')::text || '+00' AS appointed_at,(removed_at AT TIME ZONE 'UTC')::text || '+00' AS removed_at FROM users WHERE id=?", tc.id).Scan(&got).Error; err != nil {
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
		if err := db.Raw("SELECT is_owner,appointed_by_id,(appointed_at AT TIME ZONE 'UTC')::text || '+00' AS appointed_at,(removed_at AT TIME ZONE 'UTC')::text || '+00' AS removed_at FROM admins WHERE user_id=?", tc.id).Scan(&got).Error; err != nil {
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

func TestConnect_LimitsConnections(t *testing.T) {
	db, err := database.Connect(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if got := pool.Stats().MaxOpenConnections; got != 25 {
		t.Fatalf("open connections = %d; want at most 25", got)
	}
}
