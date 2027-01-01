package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func placesCity(t *testing.T, svc *service.Service, name, slug, status string) models.City {
	t.Helper()
	city := testutil.City(t, svc.DB, status)
	if err := svc.DB.Model(&city).Updates(map[string]any{"name": name, "slug": slug}).Error; err != nil {
		t.Fatalf("rename test city: %v", err)
	}
	city.Name, city.Slug = name, slug
	return city
}

func placesLockedArea(t *testing.T, svc *service.Service, city models.City, name, slug string) models.Neighborhood {
	t.Helper()
	n := models.Neighborhood{CityID: city.ID, Name: name, Slug: slug, Description: "test neighborhood"}
	if err := svc.DB.Create(&n).Error; err != nil {
		t.Fatalf("create neighbourhood in locked city: %v", err)
	}
	return n
}

func assertKeys(t *testing.T, row map[string]any, keys ...string) {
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

func TestListCities_ReturnsAllCities(t *testing.T) {
	handler, svc := authTest(t)
	open := placesCity(t, svc, "Ashford", "ashford", "open")
	locked := placesCity(t, svc, "Briar", "briar", "locked")
	placesCity(t, svc, "Cairn", "cairn", "locked")
	placesCity(t, svc, "Dunwich", "dunwich", "open")

	for i := 0; i < 3; i++ {
		testutil.Neighborhood(t, svc.DB, open)
	}
	placesLockedArea(t, svc, locked, "Old Gate", "old-gate")

	rec := send(handler, http.MethodGet, "/api/cities", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}

	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := []struct {
		slug, status string
		open, total  float64
	}{
		{"ashford", "open", 3, 3},
		{"briar", "locked", 0, 1},
		{"cairn", "locked", 0, 0},
		{"dunwich", "open", 0, 0},
	}
	if len(rows) != len(want) {
		t.Fatalf("got %d cities, want %d: %v", len(rows), len(want), rows)
	}
	for i, w := range want {
		assertKeys(t, rows[i], "id", "name", "slug", "status", "open_count", "total_count")
		if rows[i]["slug"] != w.slug || rows[i]["status"] != w.status ||
			rows[i]["open_count"] != w.open || rows[i]["total_count"] != w.total {
			t.Fatalf("city %d = %v, want slug %s status %s open %v total %v", i, rows[i], w.slug, w.status, w.open, w.total)
		}
	}
}

func TestMapAreas_OpenCity(t *testing.T) {
	handler, svc := authTest(t)
	open := placesCity(t, svc, "Ashford", "ashford", "open")
	other := placesCity(t, svc, "Briar", "briar", "open")
	locked := placesCity(t, svc, "Cairn", "cairn", "locked")

	quiet := testutil.Neighborhood(t, svc.DB, open)
	quiet.Name, quiet.Slug = "Quiet", "quiet"
	if err := svc.DB.Save(&quiet).Error; err != nil {
		t.Fatalf("rename quiet: %v", err)
	}
	river := testutil.Neighborhood(t, svc.DB, open)
	river.Name, river.Slug = "River", "river"
	if err := svc.DB.Save(&river).Error; err != nil {
		t.Fatalf("rename river: %v", err)
	}
	silent := testutil.Neighborhood(t, svc.DB, open)
	silent.Name, silent.Slug = "Silent", "silent"
	if err := svc.DB.Save(&silent).Error; err != nil {
		t.Fatalf("rename silent: %v", err)
	}
	testutil.Neighborhood(t, svc.DB, other)
	placesLockedArea(t, svc, locked, "Hidden", "hidden")

	// Three reviews are enough, and two are not yet. The score is there anyway.
	for i := 0; i < 3; i++ {
		placesRate(t, svc, river.ID, 5, 3)
	}
	for i := 0; i < 2; i++ {
		placesRate(t, svc, quiet.ID, 2)
	}

	rec := send(handler, http.MethodGet, "/api/cities/ashford/map", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("got %d areas, want 3: %v", len(rows), rows)
	}

	for i, wantSlug := range []string{"quiet", "river", "silent"} {
		assertKeys(t, rows[i], "id", "slug", "name", "status", "score")
		if rows[i]["slug"] != wantSlug || rows[i]["status"] != "open" {
			t.Fatalf("area %d = %v, want slug %s status open", i, rows[i], wantSlug)
		}
	}
	if rows[0]["id"].(float64) != float64(quiet.ID) || rows[1]["id"].(float64) != float64(river.ID) {
		t.Fatalf("area ids = %v, %v; want %d, %d", rows[0]["id"], rows[1]["id"], quiet.ID, river.ID)
	}

	assertScore(t, rows[0]["score"], 2, 2, false, "day 2.00 2 false")
	assertScore(t, rows[1]["score"], 4, 3, true, "day 5.00 3 true", "night 3.00 3 true")
	if rows[2]["score"] != nil || !strings.Contains(rec.Body.String(), `"score":null`) {
		t.Fatalf("score without reviews = %v, want null; response = %s", rows[2]["score"], rec.Body.String())
	}
}

func TestMapAreas_UnknownCity(t *testing.T) {
	handler, svc := authTest(t)
	open := placesCity(t, svc, "Ashford", "ashford", "open")
	testutil.Neighborhood(t, svc.DB, open)

	rec := send(handler, http.MethodGet, "/api/cities/atlantis/map", "", nil)
	assertError(t, rec, http.StatusNotFound, "not_found")
}

func TestMapAreas_ClosedCity(t *testing.T) {
	handler, svc := authTest(t)
	locked := placesCity(t, svc, "Briar", "briar", "locked")
	placesLockedArea(t, svc, locked, "Old Gate", "old-gate")
	open := placesCity(t, svc, "Ashford", "ashford", "open")
	testutil.Neighborhood(t, svc.DB, open)

	rec := send(handler, http.MethodGet, "/api/cities/briar/map", "", nil)
	assertError(t, rec, http.StatusNotFound, "not_found")
}

func TestMapAreas_EmptyCity(t *testing.T) {
	handler, svc := authTest(t)
	placesCity(t, svc, "Dunwich", "dunwich", "open")

	rec := send(handler, http.MethodGet, "/api/cities/dunwich/map", "", nil)
	assertError(t, rec, http.StatusNotFound, "not_found")
}
