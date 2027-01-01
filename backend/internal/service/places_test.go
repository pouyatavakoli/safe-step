package service

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func TestSaveCity_CreateUpdateAndList(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	lat, lng := 35.7, 51.4
	city := models.City{Name: "  Alpha City ", Slug: " alpha-city ", CenterLat: &lat, CenterLng: &lng}
	requireNoError(t, s.SaveCity(owner.ID, &city))
	if city.ID == 0 || city.Name != "Alpha City" || city.Slug != "alpha-city" || city.Status != "locked" {
		t.Fatalf("created city not normalized/defaulted: %+v", city)
	}
	createdAt := city.CreatedAt
	city.Name, city.Slug, city.Status = "Updated City", "updated-city", "open"
	city.CenterLat, city.CenterLng = nil, nil
	requireNoError(t, s.SaveCity(owner.ID, &city))
	if !city.CreatedAt.Equal(createdAt) || city.CenterLat != nil || city.CenterLng != nil {
		t.Fatalf("update lost creation time or failed to clear center: %+v", city)
	}

	other := models.City{Name: "Beta City", Slug: "beta-city", Status: "open"}
	requireNoError(t, s.SaveCity(owner.ID, &other))
	cities, err := s.ListCities()
	requireNoError(t, err)
	if len(cities) != 2 || cities[0].Name != "Beta City" || cities[1].Name != "Updated City" {
		t.Fatalf("ListCities order/content = %#v", cities)
	}
	var persisted models.City
	requireNoError(t, tx.First(&persisted, city.ID).Error)
	if persisted.Status != "open" || persisted.CenterLat != nil || persisted.CenterLng != nil {
		t.Fatalf("updated city not persisted: %+v", persisted)
	}
	unknown := models.City{ID: 999999999, Name: "Missing", Slug: "missing", Status: "open"}
	requireErrorIs(t, s.SaveCity(owner.ID, &unknown), ErrNotFound)
}

func TestSaveCity_ValidationAndPermissions(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	ordinary := testutil.User(t, tx)
	admin := testutil.Admin(t, tx)
	city := models.City{Name: "Denied City", Slug: "denied-city", Status: "open"}
	requireErrorIs(t, s.SaveCity(ordinary.ID, &city), ErrNotAllowed)
	requireErrorIs(t, s.SaveCity(admin.ID, &city), ErrNotAllowed)
	ends := testNow.Add(3600 * 1e9)
	testutil.Ban(t, tx, admin, &ends)
	requireErrorIs(t, s.SaveCity(admin.ID, &city), ErrNotAllowed)

	for _, tc := range []struct{ name, slug, status string }{
		{"", "valid", "open"}, {strings.Repeat("a", 101), "long-name", "open"},
		{"Valid", "bad_slug", "open"}, {"Valid", strings.Repeat("a", 101), "open"},
		{"Valid", "valid", "pending"},
	} {
		t.Run(tc.name+tc.slug+tc.status, func(t *testing.T) {
			candidate := models.City{Name: tc.name, Slug: tc.slug, Status: tc.status}
			requireErrorIs(t, s.SaveCity(owner.ID, &candidate), ErrInvalid)
		})
	}
	duplicate := models.City{Name: "Unique City", Slug: "unique-city", Status: "open"}
	requireNoError(t, s.SaveCity(owner.ID, &duplicate))
	byName := models.City{Name: duplicate.Name, Slug: "other-city", Status: "open"}
	requireErrorIs(t, s.SaveCity(owner.ID, &byName), ErrConflict)
	bySlug := models.City{Name: "Other City", Slug: duplicate.Slug, Status: "open"}
	requireErrorIs(t, s.SaveCity(owner.ID, &bySlug), ErrConflict)
}

func TestSaveCity_CenterCoordinateRanges(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	for i, coords := range [][2]float64{{-90, -180}, {90, 180}} {
		city := models.City{Name: fmt.Sprintf("Boundary City %d", i), Slug: fmt.Sprintf("boundary-city-%d", i), Status: "open", CenterLat: &coords[0], CenterLng: &coords[1]}
		requireNoError(t, s.SaveCity(owner.ID, &city))
	}
	for i, coords := range [][2]float64{{-90.0001, 0}, {90.0001, 0}, {0, -180.0001}, {0, 180.0001}} {
		city := models.City{Name: fmt.Sprintf("Invalid Center %d", i), Slug: fmt.Sprintf("invalid-center-%d", i), Status: "open", CenterLat: &coords[0], CenterLng: &coords[1]}
		requireErrorIs(t, s.SaveCity(owner.ID, &city), ErrInvalid)
	}
	stored := models.City{Name: "Mutable Center", Slug: "mutable-center", Status: "open", CenterLat: floatPtr(12), CenterLng: floatPtr(34)}
	requireNoError(t, s.SaveCity(owner.ID, &stored))
	for _, coords := range [][2]float64{{-90.1, 0}, {0, 180.1}} {
		stored.CenterLat, stored.CenterLng = &coords[0], &coords[1]
		requireErrorIs(t, s.SaveCity(owner.ID, &stored), ErrInvalid)
		var persisted models.City
		requireNoError(t, tx.First(&persisted, stored.ID).Error)
		if persisted.CenterLat == nil || *persisted.CenterLat != 12 || persisted.CenterLng == nil || *persisted.CenterLng != 34 {
			t.Fatalf("invalid update changed stored coordinates: %+v", persisted)
		}
	}
	stored.CenterLat, stored.CenterLng = nil, nil
	requireNoError(t, s.SaveCity(owner.ID, &stored))
	var cleared models.City
	requireNoError(t, tx.First(&cleared, stored.ID).Error)
	if cleared.CenterLat != nil || cleared.CenterLng != nil {
		t.Fatalf("nil coordinates were not accepted: %+v", cleared)
	}
}

func floatPtr(v float64) *float64 { return &v }

func TestListCities_EmptyAndLockedIncluded(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	cities, err := s.ListCities()
	requireNoError(t, err)
	if len(cities) != 0 {
		t.Fatalf("empty database returned %d cities", len(cities))
	}
	owner := testutil.Owner(t, tx)
	locked := models.City{Name: "Locked", Slug: "locked"}
	requireNoError(t, s.SaveCity(owner.ID, &locked))
	cities, err = s.ListCities()
	requireNoError(t, err)
	if len(cities) != 1 || cities[0].Status != "locked" {
		t.Fatalf("locked city omitted: %#v", cities)
	}
}

func TestSaveNeighborhood_CreateUpdateAndScope(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	cityA := models.City{Name: "Scope A", Slug: "scope-a", Status: "locked"}
	cityB := models.City{Name: "Scope B", Slug: "scope-b", Status: "open"}
	requireNoError(t, s.SaveCity(owner.ID, &cityA))
	requireNoError(t, s.SaveCity(owner.ID, &cityB))
	admin := testutil.Admin(t, tx)
	testutil.Grant(t, tx, admin, testutil.AdminGrantSpec{PermissionKey: PermNeighborhoodsManage, GrantedByID: owner.ID, CityID: &cityA.ID})
	neigh := models.Neighborhood{CityID: cityA.ID, Name: "  North End ", Slug: " north-end ", Description: "first"}
	requireNoError(t, s.SaveNeighborhood(admin.ID, &neigh))
	if neigh.Name != "North End" || neigh.Slug != "north-end" || neigh.ID == 0 {
		t.Fatalf("bad neighborhood create: %+v", neigh)
	}
	neigh.Description = "updated"
	requireNoError(t, s.SaveNeighborhood(admin.ID, &neigh))
	if neigh.Description != "updated" {
		t.Fatalf("update not reflected: %+v", neigh)
	}
	neigh.CityID = cityB.ID
	requireErrorIs(t, s.SaveNeighborhood(admin.ID, &neigh), ErrInvalid)
	neigh.CityID = 0
	requireNoError(t, s.SaveNeighborhood(admin.ID, &neigh))
	other := models.Neighborhood{CityID: cityB.ID, Name: "Denied", Slug: "denied"}
	requireErrorIs(t, s.SaveNeighborhood(admin.ID, &other), ErrNotAllowed)
	requireErrorIs(t, s.SaveNeighborhood(testutil.User(t, tx).ID, &other), ErrNotAllowed)
	unknownCity := models.Neighborhood{CityID: 999999999, Name: "Unknown", Slug: "unknown"}
	requireErrorIs(t, s.SaveNeighborhood(owner.ID, &unknownCity), ErrNotFound)
	unknown := models.Neighborhood{ID: 999999999, CityID: cityA.ID, Name: "Missing", Slug: "missing"}
	requireErrorIs(t, s.SaveNeighborhood(owner.ID, &unknown), ErrNotFound)
}

func TestSaveNeighborhood_BoundaryValidation(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	city := models.City{Name: "Boundary", Slug: "boundary", Status: "open"}
	requireNoError(t, s.SaveCity(owner.ID, &city))
	valid := []string{"", `null`, `{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`, `{"type":"MultiPolygon","coordinates":[[[[0,0],[1,0],[1,1],[0,0]]]]}`}
	for i, raw := range valid {
		n := models.Neighborhood{CityID: city.ID, Name: "Valid " + string(rune('A'+i)), Slug: "valid-" + string(rune('a'+i)), Boundary: json.RawMessage(raw)}
		requireNoError(t, s.SaveNeighborhood(owner.ID, &n))
	}
	invalid := []string{`{`, `{"type":"Point","coordinates":[0,0]}`, `{"type":"Polygon","coordinates":[]}`, `{"type":"Polygon","coordinates":[[]]}`, `{"type":"Polygon","coordinates":[[[0,0],[1,0],[0,0]]]}`, `{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,1]]]}`, `{"type":"Polygon","coordinates":[[[181,0],[1,0],[1,1],[181,0]]]}`, `{"type":"Polygon","coordinates":[[[0,91],[1,0],[1,1],[0,91]]]}`, `{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]} trailing`}
	for i, raw := range invalid {
		t.Run(string(rune('a'+i)), func(t *testing.T) {
			n := models.Neighborhood{CityID: city.ID, Name: "Invalid " + string(rune('A'+i)), Slug: "invalid-" + string(rune('a'+i)), Boundary: json.RawMessage(raw)}
			requireErrorIs(t, s.SaveNeighborhood(owner.ID, &n), ErrInvalid)
		})
	}
}

func TestLockedCities_AllowNeighborhoodChanges(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	city := models.City{Name: "Locked Rules", Slug: "locked-rules"}
	requireNoError(t, s.SaveCity(owner.ID, &city))
	n := models.Neighborhood{CityID: city.ID, Name: "Prepared", Slug: "prepared"}
	requireNoError(t, s.SaveNeighborhood(owner.ID, &n))
	n.Name = "Prepared Update"
	requireNoError(t, s.SaveNeighborhood(owner.ID, &n))
	requireNoError(t, s.DeleteNeighborhood(owner.ID, n.ID))
}

func TestDeleteNeighborhood_UsageAndCascade(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	city := models.City{Name: "Delete City", Slug: "delete-city", Status: "open"}
	requireNoError(t, s.SaveCity(owner.ID, &city))
	user := testutil.User(t, tx)
	for _, kind := range []string{"content", "hidden content"} {
		n := models.Neighborhood{CityID: city.ID, Name: "Delete " + kind, Slug: "delete-" + strings.ReplaceAll(kind, " ", "-")}
		requireNoError(t, s.SaveNeighborhood(owner.ID, &n))
		status := models.ContentStatusVisible
		if kind == "hidden content" {
			status = models.ContentStatusDeleted
		}
		c := models.Content{Kind: models.ContentKindReview, AuthorID: user.ID, NeighborhoodID: n.ID, Body: "body", Status: status}
		requireNoError(t, tx.Create(&c).Error)
		requireErrorIs(t, s.DeleteNeighborhood(owner.ID, n.ID), ErrConflict)
	}
	clean := models.Neighborhood{CityID: city.ID, Name: "Clean", Slug: "clean"}
	requireNoError(t, s.SaveNeighborhood(owner.ID, &clean))
	score := models.NeighborhoodScore{NeighborhoodID: clean.ID, Confidence: 0.2, ReviewCount: 0, ComputedAt: testNow}
	requireNoError(t, tx.Create(&score).Error)
	requireNoError(t, tx.Create(&models.AspectScore{NeighborhoodID: clean.ID, AspectID: testAspects(t, tx)[0], Score: 4}).Error)
	requireNoError(t, s.DeleteNeighborhood(owner.ID, clean.ID))
	requireErrorIs(t, s.DeleteNeighborhood(owner.ID, clean.ID), ErrNotFound)
	var count int64
	requireNoError(t, tx.Model(&models.NeighborhoodScore{}).Where("neighborhood_id = ?", clean.ID).Count(&count).Error)
	if count != 0 {
		t.Fatalf("score not cascaded: %d", count)
	}
	requireNoError(t, tx.Model(&models.AspectScore{}).Where("neighborhood_id = ?", clean.ID).Count(&count).Error)
	if count != 0 {
		t.Fatalf("aspect scores not cascaded: %d", count)
	}
}

func TestNeighborhoodCounts_IncludesLockedAndOmitsEmpty(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	open := testutil.City(t, tx, "open")
	locked := testutil.City(t, tx, "locked")
	empty := testutil.City(t, tx, "open")

	testutil.Neighborhood(t, tx, open)
	testutil.Neighborhood(t, tx, open)
	testutil.Neighborhood(t, tx, locked)

	counts, err := s.NeighborhoodCounts()
	requireNoError(t, err)
	if len(counts) != 2 || counts[open.ID] != 2 || counts[locked.ID] != 1 || counts[empty.ID] != 0 {
		t.Fatalf("NeighborhoodCounts = %#v, want open=2 locked=1 empty absent", counts)
	}
}

func TestMapAreas_SearchAndScores(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	open := models.City{Name: "Map Open", Slug: "map-open", Status: "open"}
	locked := models.City{Name: "Map Locked", Slug: "map-locked"}
	requireNoError(t, s.SaveCity(owner.ID, &open))
	requireNoError(t, s.SaveCity(owner.ID, &locked))
	makeN := func(city models.City, name, slug string) models.Neighborhood {
		n := models.Neighborhood{CityID: city.ID, Name: name, Slug: slug}
		requireNoError(t, s.SaveNeighborhood(owner.ID, &n))
		return n
	}
	a := makeN(open, "Alpha North", "north-zone")
	b := makeN(open, "Beta South", "beta-zone")
	noScore := makeN(open, "Gamma", "gamma")
	hidden := models.Neighborhood{CityID: locked.ID, Name: "Locked North", Slug: "locked-north"}
	requireNoError(t, tx.Create(&hidden).Error)
	wantOverall := 4.25
	score := models.NeighborhoodScore{NeighborhoodID: a.ID, Overall: &wantOverall, Confidence: .8, ReviewCount: 4, ComputedAt: testNow}
	requireNoError(t, tx.Create(&score).Error)
	ids := testAspects(t, tx)
	requireNoError(t, tx.Create(&[]models.AspectScore{
		{NeighborhoodID: a.ID, AspectID: ids[1], Score: 4.5, ReviewCount: 2},
		{NeighborhoodID: a.ID, AspectID: ids[0], Score: 4, ReviewCount: 3},
	}).Error)
	areas, err := s.MapAreas("  ")
	requireNoError(t, err)
	if len(areas) != 3 || areas[0].Neighborhood.ID != a.ID || areas[1].Neighborhood.ID != b.ID || areas[2].Neighborhood.ID != noScore.ID {
		t.Fatalf("unexpected all areas/order: %#v", areas)
	}
	if areas[0].Score == nil || areas[0].Score.Overall == nil || *areas[0].Score.Overall != wantOverall || areas[2].Score != nil {
		t.Fatalf("score attachment wrong: %#v", areas)
	}
	day, night := areas[0].Score.Aspects[0], areas[0].Score.Aspects[1]
	if !areas[0].Score.Enough || day.Key != "day" || day.Score != 4 || !day.Enough || night.Key != "night" || night.Enough {
		t.Fatalf("aspect scores wrong: %+v", areas[0].Score)
	}
	for query, id := range map[string]uint{"NORTH": a.ID, "beta": b.ID, "NORTH%": 0, "north\\": 0} {
		got, e := s.MapAreas(query)
		requireNoError(t, e)
		if id == 0 {
			if len(got) != 0 {
				t.Fatalf("literal query %q matched: %#v", query, got)
			}
		} else if len(got) != 1 || got[0].Neighborhood.ID != id {
			t.Fatalf("query %q returned %#v", query, got)
		}
	}
	got, err := s.MapAreas("locked-north")
	requireNoError(t, err)
	if len(got) != 0 {
		t.Fatalf("locked city neighborhood leaked: %#v (id %d)", got, hidden.ID)
	}
}

func TestSetNeighborhoodsStatus_TooManyOrTooLarge(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	area := testutil.Neighborhood(t, tx, city)
	many := make([]uint, 70_000)
	for i := range many {
		many[i] = uint(i + 1)
	}
	requireErrorIs(t, s.SetNeighborhoodsStatus(owner.ID, city.Slug, many, "locked"), ErrInvalid)
	requireErrorIs(t, s.SetNeighborhoodsStatus(owner.ID, city.Slug, []uint{area.ID, math.MaxUint64}, "locked"), ErrInvalid)
	var stored models.Neighborhood
	requireNoError(t, tx.First(&stored, area.ID).Error)
	if stored.Status != area.Status {
		t.Fatalf("status = %s; want %s", stored.Status, area.Status)
	}
}

func TestCityMap_OnlyThisCity(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, here := contentPlace(t, tx, "open")
	_, elsewhere := contentPlace(t, tx, "open")
	publish(t, s, author.ID, here.ID, 5)
	publish(t, s, author.ID, elsewhere.ID, 1)
	areas, err := s.CityMap(here.CityID)
	requireNoError(t, err)
	if len(areas) != 1 || areas[0].Neighborhood.ID != here.ID || *areas[0].Score.Overall != 5 || len(areas[0].Score.Aspects) != 1 {
		t.Fatalf("areas = %+v; want only %d", areas, here.ID)
	}
}
