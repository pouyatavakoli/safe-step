package models_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func TestReports_OneOpenPerUserContent(t *testing.T) {
	db := testutil.NewDB(t)
	reporter := newTestUser("reporter@example.test")
	mustCreate(t, db, reporter)
	city := &models.City{Name: "Report City", Slug: "report-city"}
	mustCreate(t, db, city)
	neighborhood := &models.Neighborhood{CityID: city.ID, Name: "Report District", Slug: "report-district", Description: "Test area"}
	mustCreate(t, db, neighborhood)
	content := &models.Content{Kind: models.ContentKindPost, AuthorID: reporter.ID, NeighborhoodID: neighborhood.ID, Body: "Reported test content"}
	mustCreate(t, db, content)
	first := &models.Report{ReporterID: reporter.ID, ContentID: &content.ID, Reason: "spam", Details: "First report", Status: "open", CreatedAt: time.Now()}
	mustCreate(t, db, first)
	duplicate := &models.Report{ReporterID: reporter.ID, ContentID: &content.ID, Reason: "spam", Details: "Duplicate report", Status: "open", CreatedAt: time.Now()}
	if err := db.Create(duplicate).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate open report to fail, got %v", err)
	}
	if err := db.Model(first).Update("status", "dismissed").Error; err != nil {
		t.Fatalf("dismiss first report: %v", err)
	}
	mustCreate(t, db, &models.Report{ReporterID: reporter.ID, ContentID: &content.ID, Reason: "spam", Details: "New report", Status: "open", CreatedAt: time.Now()})
}

func TestReports_ExactlyOneTarget(t *testing.T) {
	db := testutil.NewDB(t)
	reporter, target := newTestUser("reporter@example.test"), newTestUser("target@example.test")
	mustCreate(t, db, reporter)
	mustCreate(t, db, target)
	report := func() *models.Report {
		return &models.Report{ReporterID: reporter.ID, TargetUserID: &target.ID, Reason: "spam", Status: "open", CreatedAt: time.Now()}
	}
	first := report()
	mustCreate(t, db, first)
	if err := db.Create(report()).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected a second open report about a person to fail, got %v", err)
	}
	nothing := report()
	nothing.TargetUserID = nil
	if err := db.Create(nothing).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
		t.Fatalf("expected a report about nothing to fail, got %v", err)
	}
}

func TestSchema_TableCount(t *testing.T) {
	db := testutil.NewDB(t)
	var tables []string
	if err := db.Raw("SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename").Scan(&tables).Error; err != nil {
		t.Fatalf("list public tables: %v", err)
	}
	expected := []string{
		"admin_applications", "admin_grants", "bans", "cat_events", "cat_prices", "cats", "cities", "content_votes", "contents", "donations",
		"moderation_actions", "neighborhood_scores", "neighborhoods", "notifications", "permissions", "ratings", "reports",
		"safety_dimensions", "safety_note_values", "safety_options", "scoring_settings", "sessions", "user_cities", "user_tokens", "users",
	}
	if len(tables) != 25 {
		t.Fatalf("expected exactly 25 public tables, got %d: %v", len(tables), tables)
	}
	if len(tables) != len(expected) {
		t.Fatalf("expected table set %v, got %v", expected, tables)
	}
	for i := range expected {
		if tables[i] != expected[i] {
			t.Fatalf("public table set differs: expected %v, got %v", expected, tables)
		}
	}
}

func TestAdminModels_IDsAutoIncrement(t *testing.T) {
	db := testutil.NewDB(t)
	user := newTestUser("auto-id@example.test")
	mustCreate(t, db, user)
	firstBan := &models.Ban{UserID: user.ID, IssuedByID: user.ID, Reason: "first", StartsAt: time.Now()}
	secondBan := &models.Ban{UserID: user.ID, IssuedByID: user.ID, Reason: "second", StartsAt: time.Now()}
	mustCreate(t, db, firstBan)
	mustCreate(t, db, secondBan)
	if firstBan.ID == 0 || secondBan.ID <= firstBan.ID {
		t.Fatalf("ban IDs must be generated: first=%d second=%d", firstBan.ID, secondBan.ID)
	}
	for _, table := range []string{"admin_grants", "admin_applications", "bans", "reports", "moderation_actions"} {
		var sequence *string
		if err := db.Raw("SELECT pg_get_serial_sequence(?, 'id')", table).Scan(&sequence).Error; err != nil {
			t.Fatalf("read %s sequence: %v", table, err)
		}
		if sequence == nil {
			t.Errorf("%s.id does not auto-increment", table)
		}
	}
}

func TestAdminModels_TextLimits(t *testing.T) {
	db := testutil.NewDB(t)
	for _, tc := range []struct {
		table, column string
		limit         int
	}{
		{"permissions", "description", 200},
		{"admin_applications", "message", 1000},
		{"bans", "reason", 300},
		{"reports", "reason", 100},
		{"reports", "details", 500},
		{"moderation_actions", "action", 30},
		{"moderation_actions", "reason", 300},
		{"scoring_settings", "key", 50},
		{"scoring_settings", "description", 200},
	} {
		var limit *int
		if err := db.Raw("SELECT character_maximum_length FROM information_schema.columns WHERE table_schema = 'public' AND table_name = ? AND column_name = ?", tc.table, tc.column).Scan(&limit).Error; err != nil {
			t.Fatalf("read %s.%s limit: %v", tc.table, tc.column, err)
		}
		if limit == nil || *limit != tc.limit {
			t.Errorf("%s.%s limit = %v, want %d", tc.table, tc.column, limit, tc.limit)
		}
	}
	user := newTestUser("long-reason@example.test")
	mustCreate(t, db, user)
	ban := &models.Ban{UserID: user.ID, IssuedByID: user.ID, Reason: strings.Repeat("x", 301), StartsAt: time.Now()}
	if err := db.Create(ban).Error; err == nil {
		t.Fatal("expected a 301-character ban reason to be rejected")
	}
}
