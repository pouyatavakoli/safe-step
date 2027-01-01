package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func assertStatus(t *testing.T, handler http.Handler, method, path, body string, cookie *http.Cookie, want int) {
	t.Helper()
	if rec := send(handler, method, path, body, cookie); rec.Code != want {
		t.Fatalf("%s %s %.80s = %d %s; want %d", method, path, body, rec.Code, rec.Body, want)
	}
}

func cityBySlug(t *testing.T, svc *service.Service, slug string) models.City {
	t.Helper()
	var city models.City
	if err := svc.DB.Where("slug = ?", slug).First(&city).Error; err != nil {
		t.Fatalf("find city %s: %v", slug, err)
	}
	return city
}

func countActions(t *testing.T, svc *service.Service, action, reason string) int64 {
	t.Helper()
	return countRows(t, svc, &models.ModerationAction{}, "action = ? AND reason = ?", action, reason)
}

func TestAddNeighborhoods_LockedCityThenOpen(t *testing.T) {
	p := adminTest(t)
	assertStatus(t, p.handler, "POST", "/api/admin/cities", `{"name":"Newport","slug":"newport"}`, p.ownerCookie, 201)
	city := cityBySlug(t, p.svc, "newport")
	cityPath := fmt.Sprintf("/api/admin/cities/%d", city.ID)
	assertStatus(t, p.handler, "PATCH", cityPath, `{"status":"open"}`, p.ownerCookie, 409)

	path := "/api/admin/cities/newport/neighborhoods"
	rec := send(p.handler, "POST", path, `{"neighborhoods":[{"name":" Old Town ","slug":"old-town"},{"name":"بازار","slug":"bazaar"}],"status":"open"}`, p.ownerCookie)
	if rec.Code != 201 {
		t.Fatalf("add = %d %s", rec.Code, rec.Body)
	}
	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(rows) != 2 || rows[0]["name"] != "Old Town" || rows[0]["status"] != "open" || rows[0]["score"] != nil {
		t.Fatalf("rows = %v", rows)
	}
	assertKeys(t, rows[0], "id", "slug", "name", "status", "score")
	// Without a status, a new place starts locked.
	assertStatus(t, p.handler, "POST", path, `{"neighborhoods":[{"name":"Mill","slug":"mill"}]}`, p.ownerCookie, 201)
	assertStatus(t, p.handler, "GET", "/api/cities/newport/map", "", nil, 404)
	assertStatus(t, p.handler, "PATCH", cityPath, `{"status":"open"}`, p.ownerCookie, 204)

	status := map[any]any{}
	for _, row := range decodeRows(t, send(p.handler, "GET", "/api/cities/newport/map", "", nil)) {
		status[row["name"]] = row["status"]
	}
	if len(status) != 3 || status["بازار"] != "open" || status["Mill"] != "locked" {
		t.Fatalf("public map = %v", status)
	}
	for action, reason := range map[string]string{"city_added": "Newport", "neighborhood_added": "2", "city_opened": "Newport"} {
		if countActions(t, p.svc, action, reason) != 1 {
			t.Errorf("no log entry %s %s", action, reason)
		}
	}
	if countActions(t, p.svc, "neighborhood_added", "Mill") != 1 {
		t.Error("a single place is not named in the log")
	}
}

func TestAddNeighborhoods_AllOrNothing(t *testing.T) {
	p := adminTest(t)
	slug := adminCityByID(t, p.svc, p.ashford.CityID).Slug
	path := "/api/admin/cities/" + slug + "/neighborhoods"
	before := countRows(t, p.svc, &models.Neighborhood{}, "city_id = ?", p.ashford.CityID)
	for name, tc := range map[string]struct {
		last string
		want int
	}{
		"bad slug":   {`{"name":"Bad","slug":"Bad Slug"}`, 400},
		"taken slug": {fmt.Sprintf(`{"name":"Other","slug":%q}`, p.ashford.Slug), 409},
		"taken name": {fmt.Sprintf(`{"name":%q,"slug":"other"}`, p.ashford.Name), 409},
		"twice":      {`{"name":"Good","slug":"good-2"}`, 409},
	} {
		t.Run(name, func(t *testing.T) {
			assertStatus(t, p.handler, "POST", path, `{"neighborhoods":[{"name":"Good","slug":"good"},`+tc.last+`]}`, p.ownerCookie, tc.want)
			if after := countRows(t, p.svc, &models.Neighborhood{}, "city_id = ?", p.ashford.CityID); after != before {
				t.Fatalf("places = %d; want %d", after, before)
			}
		})
	}
	// Another city may use the same names.
	assertStatus(t, p.handler, "POST", "/api/admin/cities/"+adminCityByID(t, p.svc, p.briar.CityID).Slug+"/neighborhoods",
		fmt.Sprintf(`{"neighborhoods":[{"name":%q,"slug":%q}]}`, p.ashford.Name, p.ashford.Slug), p.ownerCookie, 201)
}

func TestAddNeighborhoods_Invalid(t *testing.T) {
	p := adminTest(t)
	path := "/api/admin/cities/" + adminCityByID(t, p.svc, p.ashford.CityID).Slug + "/neighborhoods"
	many := make([]string, 501)
	for i := range many {
		many[i] = fmt.Sprintf(`{"name":"Place %d","slug":"place-%d"}`, i, i)
	}
	list := func(items ...string) string { return `{"neighborhoods":[` + strings.Join(items, ",") + `]}` }
	for name, body := range map[string]string{
		"empty list":  `{"neighborhoods":[]}`,
		"no list":     `{}`,
		"too many":    list(many...),
		"bad status":  `{"neighborhoods":[{"name":"A","slug":"a"}],"status":"hidden"}`,
		"blank name":  list(`{"name":"  ","slug":"a"}`),
		"long name":   list(fmt.Sprintf(`{"name":%q,"slug":"a"}`, strings.Repeat("a", 101))),
		"nul name":    list(`{"name":"a\u0000b","slug":"a"}`),
		"blank slug":  list(`{"name":"A","slug":""}`),
		"double dash": list(`{"name":"A","slug":"a--b"}`),
	} {
		t.Run(name, func(t *testing.T) { assertStatus(t, p.handler, "POST", path, body, p.ownerCookie, 400) })
	}
	assertStatus(t, p.handler, "POST", path, list(many[:500]...), p.ownerCookie, 201)
}

func TestRenameNeighborhood(t *testing.T) {
	p := adminTest(t)
	slug := adminCityByID(t, p.svc, p.ashford.CityID).Slug
	other := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Taken", "taken")
	path := fmt.Sprintf("/api/admin/cities/%s/neighborhoods/%d", slug, p.ashford.ID)
	assertStatus(t, p.handler, "PATCH", path, `{"name":" New Name "}`, p.ownerCookie, 204)
	if got := reloadArea(t, p.svc.DB, p.ashford.ID); got.Name != "New Name" || got.Slug != p.ashford.Slug || got.Status != "open" {
		t.Fatalf("place = %+v", got)
	}
	assertStatus(t, p.handler, "PATCH", path, `{"name":" "}`, p.ownerCookie, 400)
	assertStatus(t, p.handler, "PATCH", path, fmt.Sprintf(`{"name":%q}`, other.Name), p.ownerCookie, 409)
	for _, id := range []string{fmt.Sprint(p.briar.ID), "0", "abc", "18446744073709551615"} {
		assertStatus(t, p.handler, "PATCH", "/api/admin/cities/"+slug+"/neighborhoods/"+id, `{"name":"X"}`, p.ownerCookie, 404)
	}
	if countActions(t, p.svc, "neighborhood_renamed", "New Name") != 1 {
		t.Error("the new name is not in the log")
	}
}

func TestDeleteNeighborhood_InUse(t *testing.T) {
	p := adminTest(t)
	slug := adminCityByID(t, p.svc, p.ashford.CityID).Slug
	path := func(id uint) string { return fmt.Sprintf("/api/admin/cities/%s/neighborhoods/%d", slug, id) }

	rated := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Rated", "rated")
	placesRate(t, p.svc, rated.ID, 4, 4, 4, 2, 4)
	written := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Written", "written")
	p.post(t, written.ID, "Hello")
	home := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Cat Home", "cat-home")
	if err := p.svc.DB.Create(&models.Cat{OwnerID: p.writer.ID, Breed: "lion", Name: "Mishi", NeighborhoodID: home.ID, Activity: "sleep"}).Error; err != nil {
		t.Fatalf("create cat: %v", err)
	}
	for _, area := range []models.Neighborhood{rated, written, home} {
		assertStatus(t, p.handler, "DELETE", path(area.ID), "", p.ownerCookie, 409)
		reloadArea(t, p.svc.DB, area.ID)
	}

	unused := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Unused", "unused")
	assertStatus(t, p.handler, "DELETE", path(p.briar.ID), "", p.ownerCookie, 404)
	assertStatus(t, p.handler, "DELETE", path(unused.ID), "", p.ownerCookie, 204)
	assertStatus(t, p.handler, "DELETE", path(unused.ID), "", p.ownerCookie, 404)
	if countActions(t, p.svc, "neighborhood_deleted", "Unused") != 1 {
		t.Error("the deletion is not in the log")
	}
}

func TestManagePlaces_Permissions(t *testing.T) {
	p := adminTest(t)
	ashford, briar := adminCityByID(t, p.svc, p.ashford.CityID), adminCityByID(t, p.svc, p.briar.CityID)
	unused := addAdminArea(t, p.svc.DB, ashford.ID, "Unused", "unused")
	local := p.admin(t, &ashford.ID, service.PermNeighborhoodsManage)
	add := `{"neighborhoods":[{"name":"Added","slug":"added"}]}`
	place := fmt.Sprintf("/api/admin/cities/%s/neighborhoods/%d", ashford.Slug, unused.ID)
	city := fmt.Sprintf("/api/admin/cities/%d", ashford.ID)
	requests := []struct{ method, path, body string }{
		{"POST", "/api/admin/cities/" + ashford.Slug + "/neighborhoods", add},
		{"PATCH", place, `{"name":"Renamed"}`},
		{"DELETE", place, ""},
		{"PATCH", city, `{"name":"Renamed"}`},
		{"DELETE", city, ""},
	}
	for _, one := range requests {
		assertStatus(t, p.handler, one.method, one.path, one.body, nil, 401)
		assertStatus(t, p.handler, one.method, one.path, one.body, userSession(t, p.svc, p.writer.ID), 403)
		assertStatus(t, p.handler, one.method, one.path, one.body, p.admin(t, &briar.ID, service.PermNeighborhoodsManage), 403)
	}
	// This permission is about places, not about cities.
	for _, one := range requests[3:] {
		assertStatus(t, p.handler, one.method, one.path, one.body, local, 403)
	}
	assertStatus(t, p.handler, "POST", "/api/admin/cities/"+briar.Slug+"/neighborhoods", add, local, 403)
	assertStatus(t, p.handler, "POST", "/api/admin/cities/nowhere/neighborhoods", add, local, 403)
	for i, want := range []int{201, 204, 204} {
		assertStatus(t, p.handler, requests[i].method, requests[i].path, requests[i].body, local, want)
	}
	assertStatus(t, p.handler, "PATCH", "/api/admin/cities/999999", `{"name":"X"}`, local, 403)
}

func TestRenameCity(t *testing.T) {
	p := adminTest(t)
	city, other := adminCityByID(t, p.svc, p.ashford.CityID), adminCityByID(t, p.svc, p.briar.CityID)
	path := fmt.Sprintf("/api/admin/cities/%d", city.ID)
	lat := 35.5
	if err := p.svc.DB.Model(&city).Update("center_lat", lat).Error; err != nil {
		t.Fatal(err)
	}
	assertStatus(t, p.handler, "PATCH", path, `{"name":"Better Name"}`, p.ownerCookie, 204)
	got := adminCityByID(t, p.svc, city.ID)
	if got.Name != "Better Name" || got.Slug != city.Slug || got.Status != "open" || got.CenterLat == nil || *got.CenterLat != lat {
		t.Fatalf("city = %+v", got)
	}
	assertStatus(t, p.handler, "PATCH", path, `{"name":"Both","status":"locked"}`, p.ownerCookie, 204)
	if got := adminCityByID(t, p.svc, city.ID); got.Name != "Both" || got.Status != "locked" {
		t.Fatalf("city = %+v", got)
	}
	assertStatus(t, p.handler, "PATCH", path, `{}`, p.ownerCookie, 400)
	assertStatus(t, p.handler, "PATCH", path, `{"name":""}`, p.ownerCookie, 400)
	assertStatus(t, p.handler, "PATCH", path, fmt.Sprintf(`{"name":%q}`, other.Name), p.ownerCookie, 409)
	if countActions(t, p.svc, "city_renamed", "Better Name") != 1 || countActions(t, p.svc, "city_locked", "Both") != 1 {
		t.Error("the changes are not in the log")
	}
}

func TestDeleteCity(t *testing.T) {
	p := adminTest(t)
	path := func(id uint) string { return fmt.Sprintf("/api/admin/cities/%d", id) }
	assertStatus(t, p.handler, "DELETE", path(p.ashford.CityID), "", p.ownerCookie, 409)

	granted := placesCity(t, p.svc, "Granted", "granted", "locked")
	p.admin(t, &granted.ID, service.PermNeighborhoodsManage)
	assertStatus(t, p.handler, "DELETE", path(granted.ID), "", p.ownerCookie, 409)

	empty := placesCity(t, p.svc, "Empty", "empty", "locked")
	resident := testutil.User(t, p.svc.DB)
	if err := p.svc.DB.Create(&models.UserCity{UserID: resident.ID, CityID: empty.ID, Relationship: "resident"}).Error; err != nil {
		t.Fatalf("link city: %v", err)
	}
	assertStatus(t, p.handler, "DELETE", path(empty.ID), "", p.ownerCookie, 204)
	assertStatus(t, p.handler, "DELETE", path(empty.ID), "", p.ownerCookie, 404)
	if countActions(t, p.svc, "city_deleted", "Empty") != 1 {
		t.Error("the deletion is not in the log")
	}
}

func TestActivity_ShowsPlaceChanges(t *testing.T) {
	p := adminTest(t)
	slug := adminCityByID(t, p.svc, p.ashford.CityID).Slug
	path := "/api/admin/cities/" + slug + "/neighborhoods"
	assertStatus(t, p.handler, "POST", path, `{"neighborhoods":[{"name":"Short","slug":"short"}]}`, p.ownerCookie, 201)
	var area models.Neighborhood
	if err := p.svc.DB.Where("slug = ?", "short").First(&area).Error; err != nil {
		t.Fatal(err)
	}
	one := fmt.Sprintf("%s/%d", path, area.ID)
	assertStatus(t, p.handler, "PATCH", one, `{"name":"Shorter"}`, p.ownerCookie, 204)
	assertStatus(t, p.handler, "DELETE", one, "", p.ownerCookie, 204)
	got := []string{}
	for _, row := range decodeRows(t, send(p.handler, "GET", "/api/admin/activity", "", p.ownerCookie)) {
		got = append(got, fmt.Sprint(row["action"], " ", row["target"]))
	}
	if want := "deleted Shorter, renamed_place Shorter, added Short"; !strings.HasPrefix(strings.Join(got, ", "), want) {
		t.Fatalf("activity = %v; want %s first", got, want)
	}
	for _, row := range decodeRows(t, send(p.handler, "GET", "/api/admin/activity", "", p.admin(t, &p.briar.CityID, service.PermStatsView))) {
		if row["target"] == "Shorter" {
			t.Fatal("an admin of another city sees the change")
		}
	}
}
