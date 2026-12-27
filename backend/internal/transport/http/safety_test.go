package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
)

func assertSafetyKeys(t *testing.T, row map[string]any, keys ...string) {
	t.Helper()
	if len(row) != len(keys) {
		t.Fatalf("keys = %v, want %v", row, keys)
	}
	for _, key := range keys {
		if _, ok := row[key]; !ok {
			t.Fatalf("missing key %q in %v", key, row)
		}
	}
}

func TestDimensions_ReturnsAll(t *testing.T) {
	handler, svc := authTest(t)
	if _, err := svc.Seed("owner@example.test", "correct-password"); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	var what models.SafetyDimension
	if err := svc.DB.Where("key = ?", "what").First(&what).Error; err != nil {
		t.Fatalf("find what dimension: %v", err)
	}
	legacy := models.SafetyOption{DimensionID: what.ID, Key: "legacy", Label: "Legacy", IsActive: false, SortOrder: 7}
	if err := svc.DB.Create(&legacy).Error; err != nil {
		t.Fatalf("create inactive option: %v", err)
	}

	retired := models.SafetyDimension{Key: "retired", Label: "Retired", IsRequired: false, IsActive: false, SortOrder: 5}
	if err := svc.DB.Create(&retired).Error; err != nil {
		t.Fatalf("create inactive dimension: %v", err)
	}
	old := models.SafetyOption{DimensionID: retired.ID, Key: "old", Label: "Old", IsActive: false, SortOrder: 1}
	recent := models.SafetyOption{DimensionID: retired.ID, Key: "new", Label: "New", IsActive: true, SortOrder: 2}
	if err := svc.DB.Create(&old).Error; err != nil {
		t.Fatalf("create old option: %v", err)
	}
	if err := svc.DB.Create(&recent).Error; err != nil {
		t.Fatalf("create new option: %v", err)
	}

	rec := send(handler, http.MethodGet, "/api/safety/dimensions", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode: %v", err)
	}

	wantKeys := []string{"theft", "robbery", "harassment", "disorder", "poor_lighting", "traffic", "legacy"}
	wantActive := []bool{true, true, true, true, true, true, false}
	want := []struct {
		key, label string
		required   bool
		active     bool
		order      int
		options    []string
	}{
		{"what", "What is the problem?", true, true, 1, wantKeys},
		{"who", "Who is most at risk?", false, true, 2, []string{"women", "alone", "visitors", "children"}},
		{"when", "When does it happen?", false, true, 3, []string{"day", "night"}},
		{"level", "How serious is it?", true, true, 4, []string{"low", "medium", "high"}},
		{"retired", "Retired", false, false, 5, []string{"old", "new"}},
	}
	if len(rows) != len(want) {
		t.Fatalf("got %d dimensions, want %d: %v", len(rows), len(want), rows)
	}
	for i, w := range want {
		assertSafetyKeys(t, rows[i], "id", "key", "label", "is_required", "is_active", "sort_order", "options")
		if rows[i]["key"] != w.key || rows[i]["label"] != w.label ||
			rows[i]["is_required"] != w.required || rows[i]["is_active"] != w.active ||
			rows[i]["sort_order"] != float64(w.order) {
			t.Fatalf("dimension %d = %v, want key %s label %s required %v active %v order %d",
				i, rows[i], w.key, w.label, w.required, w.active, w.order)
		}
		options, ok := rows[i]["options"].([]any)
		if !ok {
			t.Fatalf("dimension %s options = %v, want array", w.key, rows[i]["options"])
		}
		if len(options) != len(w.options) {
			t.Fatalf("dimension %s has %d options, want %d: %v", w.key, len(options), len(w.options), options)
		}
		for j, raw := range options {
			option, ok := raw.(map[string]any)
			if !ok {
				t.Fatalf("dimension %s option %d = %v, want object", w.key, j, raw)
			}
			assertSafetyKeys(t, option, "id", "dimension_id", "key", "label", "is_active", "sort_order")
			if option["dimension_id"] != rows[i]["id"] || option["key"] != w.options[j] ||
				option["sort_order"] != float64(j+1) {
				t.Fatalf("dimension %s option %d = %v, want key %s order %d", w.key, j, option, w.options[j], j+1)
			}
			active := true
			if w.key == "what" {
				active = wantActive[j]
			} else if w.key == "retired" {
				active = j == 1
			}
			if option["is_active"] != active {
				t.Fatalf("dimension %s option %s is_active = %v, want %v", w.key, option["key"], option["is_active"], active)
			}
		}
	}
}
