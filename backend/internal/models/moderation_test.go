package models_test

import (
	"errors"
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
	first := &models.Report{ID: 1, ReporterID: reporter.ID, ContentID: content.ID, Reason: "spam", Details: "First report", Status: "open", ResolvedByID: reporter.ID, CreatedAt: time.Now()}
	mustCreate(t, db, first)
	duplicate := &models.Report{ID: 2, ReporterID: reporter.ID, ContentID: content.ID, Reason: "spam", Details: "Duplicate report", Status: "open", ResolvedByID: reporter.ID, CreatedAt: time.Now()}
	if err := db.Create(duplicate).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate open report to fail, got %v", err)
	}
	if err := db.Model(first).Update("status", "dismissed").Error; err != nil {
		t.Fatalf("dismiss first report: %v", err)
	}
	mustCreate(t, db, &models.Report{ID: 3, ReporterID: reporter.ID, ContentID: content.ID, Reason: "spam", Details: "New report", Status: "open", ResolvedByID: reporter.ID, CreatedAt: time.Now()})
}

func TestSchema_TableCount(t *testing.T) {
	db := testutil.NewDB(t)
	var tables []string
	if err := db.Raw("SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename").Scan(&tables).Error; err != nil {
		t.Fatalf("list public tables: %v", err)
	}
	expected := []string{
		"admin_applications", "admin_grants", "admins", "bans", "cities", "content_votes", "contents",
		"moderation_actions", "neighborhood_scores", "neighborhoods", "permissions", "ratings", "reports",
		"safety_dimensions", "safety_note_values", "safety_options", "scoring_settings", "user_cities", "user_tokens", "users",
	}
	if len(tables) != 20 {
		t.Fatalf("expected exactly 20 public tables, got %d: %v", len(tables), tables)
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
