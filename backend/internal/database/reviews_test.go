package database_test

import (
	_ "embed"
	"fmt"
	"reflect"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/database"
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

var (
	//go:embed testdata/before_reviews.sql
	beforeReviewsSchema string
	//go:embed testdata/before_reviews_data.sql
	beforeReviewsData string
)

// oldDB returns the database as the code from before reviews left it.
func oldDB(t *testing.T, statements ...string) *gorm.DB {
	t.Helper()
	db := testutil.NewDB(t)
	for _, sql := range append([]string{"DROP SCHEMA public CASCADE", "CREATE SCHEMA public", beforeReviewsSchema}, statements...) {
		if err := db.Exec(sql).Error; err != nil {
			t.Fatalf("build old database: %v", err)
		}
	}
	return db
}

func migrate(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate(): %v", err)
	}
}

// lines runs a query that returns one text column.
func lines(t *testing.T, db *gorm.DB, sql string) []string {
	t.Helper()
	found := []string{}
	if err := db.Raw(sql).Scan(&found).Error; err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return found
}

func assertLines(t *testing.T, db *gorm.DB, sql string, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := lines(t, db, sql); !reflect.DeepEqual(got, want) {
		t.Errorf("%s\n got %q\nwant %q", sql, got, want)
	}
}

// rowsThatMustStay describes everything about the old rows that the migration
// must not touch.
var rowsThatMustStay = []string{
	`SELECT concat_ws('|', id, author_id, neighborhood_id, coalesce(parent_id, 0), coalesce(root_id, 0), depth, title,
		status, upvotes, downvotes, score, edited_at, created_at, updated_at) FROM contents WHERE id <= 100 ORDER BY id`,
	"SELECT users::text FROM users ORDER BY id",
	"SELECT content_votes::text FROM content_votes ORDER BY content_id",
	"SELECT reports::text FROM reports ORDER BY id",
	"SELECT moderation_actions::text FROM moderation_actions ORDER BY id",
	"SELECT notifications::text FROM notifications ORDER BY id",
	"SELECT key || value FROM scoring_settings WHERE key <> 'min_confirmations' ORDER BY key",
}

func TestMigrate_OldContentBecomesReviews(t *testing.T) {
	db := oldDB(t, beforeReviewsData)
	before := map[string][]string{}
	for _, sql := range rowsThatMustStay {
		before[sql] = lines(t, db, sql)
	}
	migrate(t, db)
	for _, sql := range rowsThatMustStay {
		if len(before[sql]) == 0 {
			t.Fatalf("the old data has no rows for %s", sql)
		}
		assertLines(t, db, sql, before[sql]...)
	}

	assertLines(t, db, "SELECT id || ' ' || kind || ' ' || body FROM contents WHERE id <= 100 ORDER BY id",
		"10 review Text of the post",
		"11 review ",
		"12 review Take the metro",
		"13 review ",
		"14 review Theft or pickpocketing, After dark\n\nNear the\nstation?",
		"15 review Theft or pickpocketing",
		"16 review Theft or pickpocketing\n\nRemoved text",
		"17 review ",
		"18 review ",
		"19 review ",
		"20 comment A reply",
		"21 comment A reply to it")
	assertLines(t, db, `SELECT concat_ws(' ', uploader_id, content_id, position, url, data IS NULL, (created_at AT TIME ZONE 'UTC')::date)
		FROM images ORDER BY id`,
		"2 10 0 https://example.test/post t 2025-02-10",
		"2 13 0 https://example.test/photo.jpg t 2025-02-10",
		"2 18 0 https://example.test/gone.jpg t 2025-02-10")

	// Ratings become anonymous reviews, the oldest first.
	assertLines(t, db, `SELECT concat_ws(' ', c.id, c.kind, c.author_id, c.neighborhood_id, c.status, c.title = '' AND c.body = '',
			c.created_at = c.updated_at, (c.created_at AT TIME ZONE 'UTC')::date,
			(SELECT string_agg(a.key || r.stars, ',' ORDER BY a.sort_order)
			 FROM review_aspects r JOIN aspects a ON a.id = r.aspect_id WHERE r.content_id = c.id))
		FROM contents c WHERE is_anonymous ORDER BY id`,
		"101 review 1 1 visible t t 2025-02-02 day1,night1,theft1,solo1",
		"102 review 2 2 visible t t 2025-02-03 day3,night4,theft3,solo2",
		"103 review 2 1 visible t t 2025-03-01 day5,night2,theft5,solo3")
	assertLines(t, db, "SELECT DISTINCT content_id::text FROM review_aspects ORDER BY 1", "101", "102", "103")

	assertLines(t, db, "SELECT key || ' ' || label FROM aspects WHERE is_active ORDER BY sort_order",
		"day Daytime safety", "night Night safety", "phone Phone safety", "theft Safe from theft",
		"solo Comfortable alone", "harassment Free from harassment", "lighting Street lighting", "traffic Traffic safety")
	assertLines(t, db, "SELECT key || ' ' || value || ' ' || description FROM scoring_settings ORDER BY key",
		"half_life_days 90 Days until a review counts half as much",
		"min_ratings 7 Reviews needed before a score counts as enough")
	assertLines(t, db, "SELECT description FROM permissions", "Manage the aspects that reviews rate")
	assertLines(t, db, "SELECT neighborhood_id::text FROM neighborhood_scores")
}

func TestMigrate_OldContentTwice(t *testing.T) {
	db := oldDB(t, beforeReviewsData)
	migrate(t, db)
	everything := []string{"SELECT contents::text FROM contents ORDER BY id", "SELECT images::text FROM images ORDER BY id",
		"SELECT review_aspects::text FROM review_aspects ORDER BY 1", "SELECT aspects::text FROM aspects ORDER BY id"}
	schema := migrationCatalogDigest(t, db)
	before := map[string][]string{}
	for _, sql := range everything {
		before[sql] = lines(t, db, sql)
	}
	migrate(t, db)
	for _, sql := range everything {
		assertLines(t, db, sql, before[sql]...)
	}
	if migrationCatalogDigest(t, db) != schema {
		t.Error("the second migration changed the schema")
	}
}

// An upgraded database must accept and refuse the same rows as a new one. Only
// the order of the columns can differ.
func TestMigrate_OldSchemaBecomesTheNewOne(t *testing.T) {
	describe := func(db *gorm.DB) []string {
		return lines(t, db, `SELECT line FROM (
			SELECT concat_ws(' ', 'column', table_name, column_name, data_type, character_maximum_length, is_nullable, column_default) AS line
			FROM information_schema.columns WHERE table_schema = 'public'
			UNION ALL
			SELECT concat_ws(' ', 'constraint', conrelid::regclass, conname, pg_get_constraintdef(oid))
			FROM pg_constraint WHERE connamespace = 'public'::regnamespace
			UNION ALL
			SELECT 'index ' || indexdef FROM pg_indexes WHERE schemaname = 'public'
		) described ORDER BY line`)
	}
	db := testutil.NewDB(t)
	want := describe(db)
	db = oldDB(t, beforeReviewsData)
	migrate(t, db)
	got := describe(db)
	in := func(list []string) map[string]bool {
		set := map[string]bool{}
		for _, line := range list {
			set[line] = true
		}
		return set
	}
	wanted, found := in(want), in(got)
	for _, line := range want {
		if !found[line] {
			t.Errorf("missing after the upgrade: %s", line)
		}
	}
	for _, line := range got {
		if !wanted[line] {
			t.Errorf("left after the upgrade: %s", line)
		}
	}
}

func TestMigrate_OldDatabaseWithoutRows(t *testing.T) {
	db := oldDB(t)
	migrate(t, db)
	assertLines(t, db, "SELECT count(*)::text FROM aspects", "8")
	assertLines(t, db, "SELECT count(*)::text FROM contents", "0")
}

func TestMigrate_NewDatabaseLeavesAspectsToTheSeed(t *testing.T) {
	db := testutil.NewDB(t)
	migrate(t, db)
	assertLines(t, db, "SELECT count(*)::text FROM aspects", "0")
}

// A failure halfway must leave the old database as it was.
func TestMigrate_OldContentRollback(t *testing.T) {
	// The column cannot be dropped while a view needs it.
	db := oldDB(t, beforeReviewsData, "CREATE VIEW needs_url AS SELECT url FROM contents")
	kinds := "SELECT kind || id FROM contents ORDER BY id"
	before := lines(t, db, kinds)
	if err := database.Migrate(db); err == nil {
		t.Fatal("Migrate() gave no error")
	}
	assertLines(t, db, kinds, before...)
	assertLines(t, db, "SELECT count(*)::text FROM ratings", "3")
	assertLines(t, db, "SELECT count(*)::text FROM neighborhood_scores", "1")
}

func TestMigrate_ReviewConstraints(t *testing.T) {
	db := testutil.NewDB(t)
	user := testutil.User(t, db)
	place := testutil.Neighborhood(t, db, testutil.City(t, db, "open"))
	review := models.Content{Kind: models.ContentKindReview, AuthorID: user.ID, NeighborhoodID: place.ID}
	if err := db.Create(&review).Error; err != nil {
		t.Fatal(err)
	}
	image := func(data, url string) string {
		return fmt.Sprintf("INSERT INTO images (uploader_id, position, data, url, created_at) VALUES (%d, 0, %s, '%s', now())", user.ID, data, url)
	}
	for name, test := range map[string]struct {
		sql  string
		fine bool
	}{
		"old kind":     {fmt.Sprintf("UPDATE contents SET kind = 'note' WHERE id = %d", review.ID), false},
		"no source":    {image("NULL", ""), false},
		"two sources":  {image("'x'", "https://example.test/a.jpg"), false},
		"only data":    {image("'x'", ""), true},
		"only address": {image("NULL", "https://example.test/a.jpg"), true},
	} {
		if err := db.Exec(test.sql).Error; (err == nil) != test.fine {
			t.Errorf("%s: err = %v; want success %t", name, err, test.fine)
		}
	}
}
