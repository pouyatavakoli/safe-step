package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func adminCityByID(t *testing.T, svc *service.Service, id uint) models.City {
	t.Helper()
	var city models.City
	if err := svc.DB.First(&city, id).Error; err != nil {
		t.Fatalf("find city %d: %v", id, err)
	}
	return city
}

func reloadArea(t *testing.T, db *gorm.DB, id uint) models.Neighborhood {
	t.Helper()
	var area models.Neighborhood
	if err := db.First(&area, id).Error; err != nil {
		t.Fatalf("find neighborhood %d: %v", id, err)
	}
	return area
}

func addAdminArea(t *testing.T, db *gorm.DB, cityID uint, name, slug string) models.Neighborhood {
	t.Helper()
	area := models.Neighborhood{CityID: cityID, Name: name, Slug: slug, Description: "test neighborhood", Status: "open"}
	if err := db.Create(&area).Error; err != nil {
		t.Fatalf("create neighborhood %s: %v", slug, err)
	}
	return area
}

func adminActivity(t *testing.T, handler http.Handler, cookie *http.Cookie) []map[string]any {
	t.Helper()
	return decodeRows(t, send(handler, http.MethodGet, "/api/admin/activity", "", cookie))
}

func TestAdminNeighborhoods_List(t *testing.T) {
	p := adminTest(t)
	city := adminCityByID(t, p.svc, p.ashford.CityID)
	rated := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Alpha Heights", "alpha-heights")
	for range 3 {
		placesRate(t, p.svc, rated.ID, 4, 5, 3, 2, 4)
	}
	// A locked neighborhood is still listed for admins of that city.
	locked := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Zulu Park", "zulu-park")
	if err := p.svc.DB.Model(&locked).Update("status", "locked").Error; err != nil {
		t.Fatalf("lock area: %v", err)
	}

	cookie := p.admin(t, &p.ashford.CityID, service.PermNeighborhoodsManage)
	rows := decodeRows(t, send(p.handler, http.MethodGet, "/api/admin/cities/"+city.Slug+"/neighborhoods", "", cookie))
	if len(rows) != 3 {
		t.Fatalf("got %d neighborhoods, want 3: %v", len(rows), rows)
	}

	byID := make(map[uint]map[string]any, len(rows))
	for _, row := range rows {
		assertKeys(t, row, "id", "slug", "name", "status", "score")
		byID[uint(row["id"].(float64))] = row
	}

	unrated := reloadArea(t, p.svc.DB, p.ashford.ID)
	if row := byID[rated.ID]; row["slug"] != rated.Slug || row["status"] != "open" {
		t.Fatalf("rated row = %v", row)
	}
	ratedScore, ok := byID[rated.ID]["score"].(map[string]any)
	if !ok {
		t.Fatalf("rated score = %v, want object", byID[rated.ID]["score"])
	}
	assertKeys(t, ratedScore, "overall", "day", "night", "theft_safety", "solo_comfort", "confidence", "rating_count")
	if ratedScore["overall"] != float64(4) || ratedScore["rating_count"] != float64(3) {
		t.Fatalf("rated score = %v, want overall 4 and rating_count 3", ratedScore)
	}
	if row := byID[unrated.ID]; row["slug"] != unrated.Slug || row["status"] != "open" || row["score"] != nil {
		t.Fatalf("unrated row = %v, want status open and score null", row)
	}
	if row := byID[locked.ID]; row["status"] != "locked" {
		t.Fatalf("locked row status = %v, want locked", row)
	}
	if _, found := byID[p.briar.ID]; found {
		t.Fatalf("neighborhood from another city leaked: %v", rows)
	}

	emptyCity := placesCity(t, p.svc, "Empty City", "empty-city", "open")
	emptyRows := decodeRows(t, send(p.handler, http.MethodGet, "/api/admin/cities/"+emptyCity.Slug+"/neighborhoods", "", p.ownerCookie))
	if emptyRows == nil || len(emptyRows) != 0 {
		t.Fatalf("empty city neighborhoods = %v, want []", emptyRows)
	}
	// A global neighborhoods.manage grant covers a city without its own grant.
	globalRows := decodeRows(t, send(p.handler, http.MethodGet, "/api/admin/cities/"+city.Slug+"/neighborhoods", "", p.admin(t, nil, service.PermNeighborhoodsManage)))
	if len(globalRows) != 3 {
		t.Fatalf("global admin got %d rows, want 3", len(globalRows))
	}
}

func TestAdminNeighborhoods_ScoreBelowMinRatings(t *testing.T) {
	p := adminTest(t)
	city := adminCityByID(t, p.svc, p.ashford.CityID)
	unrated := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Gamma Zero", "gamma-zero")
	oneRated := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Alpha One", "alpha-one")
	placesRate(t, p.svc, oneRated.ID, 4, 5, 3, 2, 4)
	twoRated := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Beta Two", "beta-two")
	placesRate(t, p.svc, twoRated.ID, 4, 5, 3, 2, 4)
	placesRate(t, p.svc, twoRated.ID, 5, 4, 4, 1, 5)
	lockedOne := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Delta Locked", "delta-locked")
	placesRate(t, p.svc, lockedOne.ID, 3, 4, 2, 3, 4)
	if err := p.svc.DB.Model(&lockedOne).Update("status", "locked").Error; err != nil {
		t.Fatalf("lock area: %v", err)
	}

	cookie := p.admin(t, &p.ashford.CityID, service.PermNeighborhoodsManage)
	rows := decodeRows(t, send(p.handler, http.MethodGet, "/api/admin/cities/"+city.Slug+"/neighborhoods", "", cookie))
	byID := make(map[uint]map[string]any, len(rows))
	for _, row := range rows {
		byID[uint(row["id"].(float64))] = row
	}

	for _, tc := range []struct {
		area  models.Neighborhood
		count float64
	}{
		{oneRated, 1},
		{twoRated, 2},
		{lockedOne, 1},
	} {
		row := byID[tc.area.ID]
		score, ok := row["score"].(map[string]any)
		if !ok {
			t.Fatalf("area %d score = %v, want object below min_ratings", tc.area.ID, row["score"])
		}
		assertKeys(t, score, "overall", "day", "night", "theft_safety", "solo_comfort", "confidence", "rating_count")
		if score["rating_count"] != tc.count {
			t.Fatalf("area %d rating_count = %v, want %v", tc.area.ID, score["rating_count"], tc.count)
		}
		for _, key := range []string{"overall", "day", "night", "theft_safety", "solo_comfort"} {
			if score[key] != nil {
				t.Fatalf("area %d %s = %v, want null below min_ratings", tc.area.ID, key, score[key])
			}
		}
		if confidence, ok := score["confidence"].(float64); !ok || confidence <= 0 {
			t.Fatalf("area %d confidence = %v, want positive number", tc.area.ID, score["confidence"])
		}
	}
	if row := byID[unrated.ID]; row == nil || row["score"] != nil {
		t.Fatalf("unrated row = %v, want score null", row)
	}

	// The public map still hides scores below min_ratings.
	mapRows := decodeRows(t, send(p.handler, http.MethodGet, "/api/cities/"+city.Slug+"/map", "", nil))
	mapByID := make(map[uint]map[string]any, len(mapRows))
	for _, row := range mapRows {
		mapByID[uint(row["id"].(float64))] = row
	}
	for _, area := range []models.Neighborhood{oneRated, twoRated, lockedOne} {
		if row := mapByID[area.ID]; row == nil || row["score"] != nil {
			t.Fatalf("public map row for area %d = %v, want score null below min_ratings", area.ID, row)
		}
	}
}

func TestAdminNeighborhoods_NoPermission(t *testing.T) {
	p := adminTest(t)
	path := "/api/admin/cities/ashford/neighborhoods"
	otherPath := "/api/admin/cities/briar/neighborhoods"
	unknownPath := "/api/admin/cities/no-such-city/neighborhoods"

	otherPerm := p.admin(t, nil, service.PermStatsView)
	otherCityAdmin := p.admin(t, &p.briar.CityID, service.PermNeighborhoodsManage)
	globalNeighborhoodsAdmin := p.admin(t, nil, service.PermNeighborhoodsManage)
	banned := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{PermissionKey: service.PermNeighborhoodsManage, GrantedByID: p.owner.ID})
	testutil.Ban(t, p.svc.DB, banned, nil)

	for _, method := range []string{http.MethodGet, http.MethodPatch} {
		body := ""
		if method == http.MethodPatch {
			body = fmt.Sprintf(`{"ids":[%d],"status":"locked"}`, p.ashford.ID)
		}
		assertError(t, send(p.handler, method, path, body, nil), http.StatusUnauthorized, "unauthorized")
		for name, cookie := range map[string]*http.Cookie{
			"ordinary user":     userSession(t, p.svc, p.writer.ID),
			"other permission":  otherPerm,
			"other city admin":  otherCityAdmin,
			"banned admin":      userSession(t, p.svc, banned.ID),
			"global wrong perm": p.admin(t, nil, service.PermCitiesManage),
		} {
			t.Run(method+" "+name, func(t *testing.T) {
				assertError(t, send(p.handler, method, path, body, cookie), http.StatusForbidden, "not_allowed")
				assertError(t, send(p.handler, method, unknownPath, body, cookie), http.StatusForbidden, "not_allowed")
			})
		}
		// City-scoped admin can manage their own city path.
		if method == http.MethodGet {
			if rec := send(p.handler, method, otherPath, body, otherCityAdmin); rec.Code != http.StatusOK {
				t.Fatalf("city admin own city GET = %d, body %q", rec.Code, rec.Body.String())
			}
		} else {
			assertDone(t, p.handler, method, otherPath, fmt.Sprintf(`{"ids":[%d],"status":"locked"}`, p.briar.ID), otherCityAdmin)
		}
		// Unknown city slug has no grant even for a global neighborhoods admin.
		assertError(t, send(p.handler, method, unknownPath, body, globalNeighborhoodsAdmin), http.StatusForbidden, "not_allowed")
	}
}

func TestAdminNeighborhoods_OpenLock(t *testing.T) {
	p := adminTest(t)
	city := adminCityByID(t, p.svc, p.ashford.CityID)
	market := reloadArea(t, p.svc.DB, p.ashford.ID)
	second := addAdminArea(t, p.svc.DB, p.ashford.CityID, "Second Hill", "second-hill")
	for range 3 {
		placesRate(t, p.svc, market.ID, 4, 5, 3, 2, 4)
	}

	manager := testutil.Admin(t, p.svc.DB)
	testutil.Grant(t, p.svc.DB, manager, testutil.AdminGrantSpec{
		PermissionKey: service.PermNeighborhoodsManage, GrantedByID: p.owner.ID, CityID: &p.ashford.CityID,
	})
	manageCookie := userSession(t, p.svc, manager.ID)
	path := "/api/admin/cities/" + city.Slug + "/neighborhoods"
	marketPublicPath := "/api/cities/" + city.Slug + "/neighborhoods/" + market.Slug

	assertStats(t, p.handler, p.ownerCookie, 0, 0, 3, 0)
	writerCookie := userSession(t, p.svc, p.writer.ID)
	decodeObject(t, send(p.handler, http.MethodPut, marketPublicPath+"/rating", goodRating, writerCookie), http.StatusOK)

	// 1. Single lock closes only that neighborhood publicly, and keeps it on the map.
	assertDone(t, p.handler, http.MethodPatch, path, fmt.Sprintf(`{"ids":[%d],"status":"locked"}`, market.ID), manageCookie)
	if got := reloadArea(t, p.svc.DB, market.ID).Status; got != "locked" {
		t.Fatalf("market status = %q, want locked", got)
	}
	if got := reloadArea(t, p.svc.DB, second.ID).Status; got != "open" {
		t.Fatalf("second status = %q, want open", got)
	}

	mapRows := decodeRows(t, send(p.handler, http.MethodGet, "/api/cities/"+city.Slug+"/map", "", nil))
	if len(mapRows) != 2 {
		t.Fatalf("map rows = %d, want 2 (locked tiles stay on the map)", len(mapRows))
	}
	for _, row := range mapRows {
		switch uint(row["id"].(float64)) {
		case market.ID:
			if row["status"] != "locked" || row["score"] != nil {
				t.Fatalf("locked map tile = %v, want status locked and score null", row)
			}
		case second.ID:
			if row["status"] != "open" {
				t.Fatalf("open map tile = %v, want status open", row)
			}
		default:
			t.Fatalf("unexpected map tile %v", row)
		}
	}
	assertError(t, send(p.handler, http.MethodGet, marketPublicPath, "", nil), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodPut, marketPublicPath+"/rating", goodRating, userSession(t, p.svc, testutil.User(t, p.svc.DB).ID)), http.StatusNotFound, "not_found")

	// A second rating attempt on a locked neighborhood fails and my_ratings marks it closed.
	assertError(t, send(p.handler, http.MethodPut, marketPublicPath+"/rating", goodRating, writerCookie), http.StatusNotFound, "not_found")
	myRatings := decodeRows(t, send(p.handler, http.MethodGet, "/api/me/ratings", "", writerCookie))
	if len(myRatings) != 1 || myRatings[0]["open"] != false {
		t.Fatalf("my_ratings = %v, want single entry with open false", myRatings)
	}

	// open_count on /api/cities and stats.open_neighborhoods follow open neighborhoods.
	citiesRows := decodeRows(t, send(p.handler, http.MethodGet, "/api/cities", "", nil))
	foundAshford := false
	for _, row := range citiesRows {
		if row["slug"] == city.Slug {
			foundAshford = true
			if row["open_count"] != float64(1) || row["total_count"] != float64(2) {
				t.Fatalf("city counts = %v, want open_count 1 and total_count 2", row)
			}
		}
	}
	if !foundAshford {
		t.Fatalf("city %s missing from /api/cities", city.Slug)
	}
	assertStats(t, p.handler, p.ownerCookie, 0, 0, 2, 0)
	ashfordStats := p.admin(t, &p.ashford.CityID, service.PermStatsView)
	assertStats(t, p.handler, ashfordStats, 0, 0, 1, 0)

	// Admin list reflects the new status and still returns the stored score.
	adminRows := decodeRows(t, send(p.handler, http.MethodGet, path, "", manageCookie))
	for _, row := range adminRows {
		if uint(row["id"].(float64)) == market.ID && row["status"] != "locked" {
			t.Fatalf("admin list status = %v, want locked", row)
		}
	}

	// 2. Batch open, 3. Single open, plus one lock in briar by the owner.
	assertDone(t, p.handler, http.MethodPatch, path, fmt.Sprintf(`{"ids":[%d,%d],"status":"open"}`, market.ID, second.ID), manageCookie)
	if got := reloadArea(t, p.svc.DB, market.ID).Status; got != "open" {
		t.Fatalf("market status after batch open = %q, want open", got)
	}
	if rec := send(p.handler, http.MethodGet, marketPublicPath, "", nil); rec.Code != http.StatusOK {
		t.Fatalf("reopened neighborhood detail = %d, body %q", rec.Code, rec.Body.String())
	}
	assertDone(t, p.handler, http.MethodPatch, path, fmt.Sprintf(`{"ids":[%d],"status":"open"}`, market.ID), manageCookie)
	assertDone(t, p.handler, http.MethodPatch, "/api/admin/cities/briar/neighborhoods", fmt.Sprintf(`{"ids":[%d],"status":"locked"}`, p.briar.ID), p.ownerCookie)

	// Activity feed: one log per request, newest first, sample-shaped target and place.
	activity := adminActivity(t, p.handler, p.ownerCookie)
	briarArea := reloadArea(t, p.svc.DB, p.briar.ID)
	wantTop := []struct {
		action, target, actor string
		citySlug, areaSlug    string
		wantNull              bool
	}{
		{action: "locked", target: briarArea.Name, actor: p.owner.DisplayName, citySlug: "briar", areaSlug: briarArea.Slug},
		{action: "opened", target: market.Name, actor: manager.DisplayName, citySlug: city.Slug, areaSlug: market.Slug},
		{action: "opened", target: "2", actor: manager.DisplayName, wantNull: true},
		{action: "locked", target: market.Name, actor: manager.DisplayName, citySlug: city.Slug, areaSlug: market.Slug},
	}
	if len(activity) < len(wantTop) {
		t.Fatalf("activity has %d rows, want at least %d", len(activity), len(wantTop))
	}
	for i, want := range wantTop {
		item := activity[i]
		assertKeys(t, item, "id", "actor", "action", "target", "place", "created_at")
		if item["action"] != want.action || item["target"] != want.target || item["actor"] != want.actor {
			t.Fatalf("activity[%d] = %v %v by %v, want %s %s by %s", i, item["action"], item["target"], item["actor"], want.action, want.target, want.actor)
		}
		if want.wantNull {
			if item["place"] != nil {
				t.Fatalf("activity[%d] place = %v, want null", i, item["place"])
			}
			continue
		}
		place, ok := item["place"].(map[string]any)
		if !ok {
			t.Fatalf("activity[%d] place = %v, want place object", i, item["place"])
		}
		assertKeys(t, place, "city_slug", "neighborhood_slug")
		if place["city_slug"] != want.citySlug || place["neighborhood_slug"] != want.areaSlug {
			t.Fatalf("activity[%d] place = %v, want %s/%s", i, place, want.citySlug, want.areaSlug)
		}
	}

	// City-scoped stats.view sees its own single-place logs, not another city's.
	ashfordActivity := adminActivity(t, p.handler, ashfordStats)
	ashfordSawSingle := false
	for _, item := range ashfordActivity {
		if place, ok := item["place"].(map[string]any); ok {
			if place["city_slug"] != city.Slug {
				t.Fatalf("ashford stats admin saw place outside city: %v", item)
			}
			ashfordSawSingle = true
		}
	}
	if !ashfordSawSingle {
		t.Fatalf("ashford stats admin missed ashford place activity: %v", ashfordActivity)
	}
}

func TestAdminNeighborhoods_WrongCity(t *testing.T) {
	p := adminTest(t)
	city := adminCityByID(t, p.svc, p.ashford.CityID)
	path := "/api/admin/cities/" + city.Slug + "/neighborhoods"
	cookie := p.admin(t, &p.ashford.CityID, service.PermNeighborhoodsManage)

	badBodies := []string{
		// One own ID and one ID from another city must reject the whole batch.
		fmt.Sprintf(`{"ids":[%d,%d],"status":"locked"}`, p.ashford.ID, p.briar.ID),
		fmt.Sprintf(`{"ids":[%d],"status":"open"}`, p.briar.ID),
		`{"ids":[999999],"status":"open"}`,
		`{"ids":[],"status":"open"}`,
		`{"ids":null,"status":"open"}`,
		`{"status":"open"}`,
		fmt.Sprintf(`{"ids":[%d],"status":"closed"}`, p.ashford.ID),
		fmt.Sprintf(`{"ids":[%d]}`, p.ashford.ID),
		fmt.Sprintf(`{"ids":["%d"],"status":"open"}`, p.ashford.ID),
	}
	for _, body := range badBodies {
		assertError(t, send(p.handler, http.MethodPatch, path, body, cookie), http.StatusBadRequest, "invalid")
	}
	// Malformed JSON is also 400.
	assertError(t, send(p.handler, http.MethodPatch, path, `{"ids":[`, cookie), http.StatusBadRequest, "invalid")

	// Atomic rejection: nothing changed and nothing logged.
	for _, id := range []uint{p.ashford.ID, p.briar.ID} {
		if got := reloadArea(t, p.svc.DB, id).Status; got != "open" {
			t.Fatalf("area %d status = %q after rejected batch, want open", id, got)
		}
	}
	var logs int64
	if err := p.svc.DB.Model(&models.ModerationAction{}).Count(&logs).Error; err != nil {
		t.Fatalf("count logs: %v", err)
	}
	if logs != 0 {
		t.Fatalf("wrote %d moderation logs on failed batches, want 0", logs)
	}

	// Permission is checked before body semantics (403 beats 400 from service).
	assertError(t, send(p.handler, http.MethodPatch, path, `{"ids":[],"status":"bad"}`, p.admin(t, &p.briar.CityID, service.PermNeighborhoodsManage)), http.StatusForbidden, "not_allowed")

	// Duplicate IDs name the same set of neighborhoods, as in the sample handler.
	assertDone(t, p.handler, http.MethodPatch, path, fmt.Sprintf(`{"ids":[%d,%d],"status":"locked"}`, p.ashford.ID, p.ashford.ID), cookie)
	if got := reloadArea(t, p.svc.DB, p.ashford.ID).Status; got != "locked" {
		t.Fatalf("duplicate IDs lock status = %q, want locked", got)
	}
}

func TestAdminNeighborhoods_LockedCity(t *testing.T) {
	p := adminTest(t)
	lockedCity := placesCity(t, p.svc, "Sleepy City", "sleepy-city", "locked")
	area := placesLockedArea(t, p.svc, lockedCity, "Sleepy Gate", "sleepy-gate")
	cookie := p.admin(t, &lockedCity.ID, service.PermNeighborhoodsManage)
	path := "/api/admin/cities/" + lockedCity.Slug + "/neighborhoods"

	// Locking/unlocking neighborhoods does not require an open city, and keeps city status.
	assertDone(t, p.handler, http.MethodPatch, path, fmt.Sprintf(`{"ids":[%d],"status":"open"}`, area.ID), cookie)
	if got := reloadArea(t, p.svc.DB, area.ID).Status; got != "open" {
		t.Fatalf("area status = %q, want open", got)
	}
	if got := adminCityByID(t, p.svc, lockedCity.ID).Status; got != "locked" {
		t.Fatalf("city status = %q, want still locked", got)
	}
	assertError(t, send(p.handler, http.MethodGet, "/api/cities/sleepy-city/neighborhoods/sleepy-gate", "", nil), http.StatusNotFound, "not_found")
	assertDone(t, p.handler, http.MethodPatch, path, fmt.Sprintf(`{"ids":[%d],"status":"locked"}`, area.ID), cookie)
}

func TestAdminNeighborhoods_LockedAreaBlocksContent(t *testing.T) {
	p := adminTest(t)
	city := adminCityByID(t, p.svc, p.ashford.CityID)
	manager := p.admin(t, &p.ashford.CityID, service.PermNeighborhoodsManage)
	writer := userSession(t, p.svc, p.writer.ID)
	marketPublic := "/api/cities/" + city.Slug + "/neighborhoods/" + p.ashford.Slug

	post := decodeObject(t, send(p.handler, http.MethodPost, marketPublic+"/contents", `{"kind":"post","title":"Quiet street","body":"Calm at noon"}`, writer), http.StatusCreated)
	postID := uint(post["id"].(float64))

	assertDone(t, p.handler, http.MethodPatch, "/api/admin/cities/"+city.Slug+"/neighborhoods", fmt.Sprintf(`{"ids":[%d],"status":"locked"}`, p.ashford.ID), manager)

	assertError(t, send(p.handler, http.MethodGet, contentPath(postID, ""), "", nil), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodGet, contentPath(postID, "/thread"), "", nil), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodGet, contentPath(postID, "/neighbors"), "", nil), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodGet, marketPublic+"/contents", "", nil), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodPost, marketPublic+"/contents", `{"kind":"post","title":"Another","body":"Post"}`, writer), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodPost, contentPath(postID, "/replies"), `{"body":"Reply"}`, writer), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodPut, contentPath(postID, "/vote"), `{"value":1}`, writer), http.StatusNotFound, "not_found")

	userContents := decodeObject(t, send(p.handler, http.MethodGet, fmt.Sprintf("/api/users/%d/contents", p.writer.ID), "", nil), http.StatusOK)
	if userContents["total"] != float64(0) {
		t.Fatalf("user contents in locked area still listed: %v", userContents)
	}

	// Reopening restores public access to the neighbourhood and its post.
	assertDone(t, p.handler, http.MethodPatch, "/api/admin/cities/"+city.Slug+"/neighborhoods", fmt.Sprintf(`{"ids":[%d],"status":"open"}`, p.ashford.ID), manager)
	decodeObject(t, send(p.handler, http.MethodGet, contentPath(postID, ""), "", nil), http.StatusOK)
}

func TestCreateCity_Valid(t *testing.T) {
	p := adminTest(t)
	cookie := p.admin(t, nil, service.PermCitiesManage)

	body := decodeObject(t, send(p.handler, http.MethodPost, "/api/admin/cities", `{"name":"Isfahan","slug":"isfahan"}`, cookie), http.StatusCreated)
	assertKeys(t, body)

	var city models.City
	if err := p.svc.DB.Where("slug = ?", "isfahan").First(&city).Error; err != nil {
		t.Fatalf("created city not found: %v", err)
	}
	if city.Name != "Isfahan" || city.Slug != "isfahan" || city.Status != "locked" {
		t.Fatalf("created city = %+v, want locked Isfahan", city)
	}

	// Trimmed input, 1-char bounds and 100-character bounds are accepted.
	longName := strings.Repeat("ش", 100)
	for _, tc := range []struct{ body, name, slug string }{
		{`{"name":"  Kashan  ","slug":"  kashan  "}`, "Kashan", "kashan"},
		{`{"name":"Q","slug":"q"}`, "Q", "q"},
		{fmt.Sprintf(`{"name":%q,"slug":%q}`, longName, strings.Repeat("a", 100)), longName, strings.Repeat("a", 100)},
	} {
		decodeObject(t, send(p.handler, http.MethodPost, "/api/admin/cities", tc.body, cookie), http.StatusCreated)
		var saved models.City
		if err := p.svc.DB.Where("slug = ?", tc.slug).First(&saved).Error; err != nil {
			t.Fatalf("find %s: %v", tc.slug, err)
		}
		if saved.Name != tc.name || saved.Status != "locked" {
			t.Fatalf("saved city = %+v, want name %q locked", saved, tc.name)
		}
	}

	// Owner passes without a cities.manage grant row.
	decodeObject(t, send(p.handler, http.MethodPost, "/api/admin/cities", `{"name":"Owner City","slug":"owner-city"}`, p.ownerCookie), http.StatusCreated)

	// Each new city is in the activity log.
	rows := adminActivity(t, p.handler, p.ownerCookie)
	if len(rows) == 0 || rows[0]["action"] != "added" || rows[0]["target"] != "Owner City" {
		t.Fatalf("activity = %v; want the added city first", rows)
	}
}

func TestCreateCity_DuplicateSlug(t *testing.T) {
	p := adminTest(t)
	cookie := p.admin(t, nil, service.PermCitiesManage)
	existing := adminCityByID(t, p.svc, p.ashford.CityID)

	assertError(t, send(p.handler, http.MethodPost, "/api/admin/cities", fmt.Sprintf(`{"name":"Another Name","slug":%q}`, existing.Slug), cookie), http.StatusConflict, "conflict")
	// Name uniqueness is required too (spec 12).
	assertError(t, send(p.handler, http.MethodPost, "/api/admin/cities", fmt.Sprintf(`{"name":%q,"slug":"fresh-slug"}`, existing.Name), cookie), http.StatusConflict, "conflict")
	assertError(t, send(p.handler, http.MethodPost, "/api/admin/cities", fmt.Sprintf(`{"name":"Padded","slug":" %s "}`, existing.Slug), cookie), http.StatusConflict, "conflict")

	var count int64
	if err := p.svc.DB.Model(&models.City{}).Count(&count).Error; err != nil {
		t.Fatalf("count cities: %v", err)
	}
	if count != 2 {
		t.Fatalf("cities count = %d, want 2 (ashford and briar unchanged)", count)
	}
}

func TestCreateCity_InvalidName(t *testing.T) {
	p := adminTest(t)
	cookie := p.admin(t, nil, service.PermCitiesManage)

	assertError(t, send(p.handler, http.MethodPost, "/api/admin/cities", `{"name":"a\u0000b","slug":"nul"}`, cookie), http.StatusBadRequest, "invalid")

	var count int64
	if err := p.svc.DB.Model(&models.City{}).Count(&count).Error; err != nil {
		t.Fatalf("count cities: %v", err)
	}
	if count != 2 {
		t.Fatalf("cities count = %d, want 2 (no new city saved)", count)
	}
}

func TestCreateCity_Validation(t *testing.T) {
	p := adminTest(t)
	cookie := p.admin(t, nil, service.PermCitiesManage)
	cityScopedCitiesAdmin := p.admin(t, &p.ashford.CityID, service.PermCitiesManage)
	banned := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{PermissionKey: service.PermCitiesManage, GrantedByID: p.owner.ID})
	testutil.Ban(t, p.svc.DB, banned, nil)

	for name, c := range map[string]*http.Cookie{
		"ordinary user":    userSession(t, p.svc, p.writer.ID),
		"wrong perm":       p.admin(t, nil, service.PermNeighborhoodsManage),
		"city scoped perm": cityScopedCitiesAdmin,
		"banned admin":     userSession(t, p.svc, banned.ID),
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, send(p.handler, http.MethodPost, "/api/admin/cities", `{"name":"Nope","slug":"nope"}`, c), http.StatusForbidden, "not_allowed")
			// Permission precedes validation in SaveCity.
			assertError(t, send(p.handler, http.MethodPost, "/api/admin/cities", `{"name":"","slug":"BAD"}`, c), http.StatusForbidden, "not_allowed")
		})
	}
	assertError(t, send(p.handler, http.MethodPost, "/api/admin/cities", `{"name":"Nope","slug":"nope"}`, nil), http.StatusUnauthorized, "unauthorized")

	badBodies := []string{
		`{}`,
		`{"name":"Only Name"}`,
		`{"slug":"only-slug"}`,
		`{"name":"","slug":"valid-slug"}`,
		`{"name":"   ","slug":"valid-slug"}`,
		`{"name":"` + strings.Repeat("a", 101) + `","slug":"valid-slug"}`,
		`{"name":"Good Name","slug":""}`,
		`{"name":"Good Name","slug":"Uppercase"}`,
		`{"name":"Good Name","slug":"has space"}`,
		`{"name":"Good Name","slug":"under_score"}`,
		`{"name":"Good Name","slug":"-lead"}`,
		`{"name":"Good Name","slug":"trail-"}`,
		`{"name":"Good Name","slug":"double--hyphen"}`,
		`{"name":"Good Name","slug":"شهر"}`,
		`{"name":"Good Name","slug":"` + strings.Repeat("a", 101) + `"}`,
	}
	for _, body := range badBodies {
		assertError(t, send(p.handler, http.MethodPost, "/api/admin/cities", body, cookie), http.StatusBadRequest, "invalid")
	}
	assertError(t, send(p.handler, http.MethodPost, "/api/admin/cities", `{"name":`, cookie), http.StatusBadRequest, "invalid")

	var count int64
	if err := p.svc.DB.Model(&models.City{}).Count(&count).Error; err != nil {
		t.Fatalf("count cities: %v", err)
	}
	if count != 2 {
		t.Fatalf("invalid creates added cities: count = %d, want 2", count)
	}
}

func TestOpenCity_NoNeighborhoods(t *testing.T) {
	p := adminTest(t)
	cookie := p.admin(t, nil, service.PermCitiesManage)
	empty := placesCity(t, p.svc, "Nowhere", "nowhere", "locked")
	path := fmt.Sprintf("/api/admin/cities/%d", empty.ID)

	assertError(t, send(p.handler, http.MethodPatch, path, `{"status":"open"}`, cookie), http.StatusConflict, "conflict")
	assertError(t, send(p.handler, http.MethodPatch, path, `{"status":"open"}`, p.ownerCookie), http.StatusConflict, "conflict")
	if got := adminCityByID(t, p.svc, empty.ID).Status; got != "locked" {
		t.Fatalf("empty city status = %q, want still locked", got)
	}
	// Locked is still allowed on an empty city, and failed opens write no log.
	assertDone(t, p.handler, http.MethodPatch, path, `{"status":"locked"}`, cookie)
	for _, item := range adminActivity(t, p.handler, p.ownerCookie) {
		if item["action"] == "opened" {
			t.Fatalf("unexpected opened log for empty city: %v", item)
		}
	}

	// Adding a neighborhood makes opening possible.
	placesLockedArea(t, p.svc, empty, "First Gate", "first-gate")
	assertDone(t, p.handler, http.MethodPatch, path, `{"status":"open"}`, cookie)
	if got := adminCityByID(t, p.svc, empty.ID).Status; got != "open" {
		t.Fatalf("city status after adding area = %q, want open", got)
	}
}

func TestOpenCity_Valid(t *testing.T) {
	p := adminTest(t)
	cookie := p.admin(t, nil, service.PermCitiesManage)
	locked := placesCity(t, p.svc, "Birch Town", "birch-town", "locked")
	placesLockedArea(t, p.svc, locked, "Birch Square", "birch-square")
	path := fmt.Sprintf("/api/admin/cities/%d", locked.ID)

	assertDone(t, p.handler, http.MethodPatch, path, `{"status":"open"}`, cookie)
	if got := adminCityByID(t, p.svc, locked.ID).Status; got != "open" {
		t.Fatalf("city status = %q, want open", got)
	}
	mapRows := decodeRows(t, send(p.handler, http.MethodGet, "/api/cities/birch-town/map", "", nil))
	if len(mapRows) != 1 || mapRows[0]["status"] != "open" {
		t.Fatalf("opened city map = %v, want one open area", mapRows)
	}

	activity := adminActivity(t, p.handler, p.ownerCookie)
	if len(activity) == 0 {
		t.Fatal("expected an activity entry after opening city")
	}
	top := activity[0]
	if top["action"] != "opened" || top["target"] != locked.Name || top["place"] != nil {
		t.Fatalf("city open activity = %v, want opened %s with place null", top, locked.Name)
	}

	assertDone(t, p.handler, http.MethodPatch, path, `{"status":"locked"}`, cookie)
	if got := adminCityByID(t, p.svc, locked.ID).Status; got != "locked" {
		t.Fatalf("city status after lock = %q, want locked", got)
	}
	activity = adminActivity(t, p.handler, p.ownerCookie)
	if activity[0]["action"] != "locked" || activity[0]["target"] != locked.Name || activity[0]["place"] != nil {
		t.Fatalf("city lock activity = %v, want locked %s with place null", activity[0], locked.Name)
	}
}

func TestCityStatus_ValidationAndPermission(t *testing.T) {
	p := adminTest(t)
	city := adminCityByID(t, p.svc, p.briar.CityID)
	path := fmt.Sprintf("/api/admin/cities/%d", city.ID)
	cookie := p.admin(t, nil, service.PermCitiesManage)

	for _, body := range []string{`{"status":"closed"}`, `{}`, `{"status":""}`, `{"status":123}`} {
		assertError(t, send(p.handler, http.MethodPatch, path, body, cookie), http.StatusBadRequest, "invalid")
	}
	if got := adminCityByID(t, p.svc, city.ID).Status; got != "open" {
		t.Fatalf("invalid status changed city to %q", got)
	}

	for _, badPath := range []string{"/api/admin/cities/999999", "/api/admin/cities/abc", "/api/admin/cities/0", "/api/admin/cities/-1"} {
		assertError(t, send(p.handler, http.MethodPatch, badPath, `{"status":"locked"}`, cookie), http.StatusNotFound, "not_found")
	}

	noPerm := p.admin(t, &p.briar.CityID, service.PermCitiesManage)
	assertError(t, send(p.handler, http.MethodPatch, path, `{"status":"locked"}`, userSession(t, p.svc, p.writer.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPatch, path, `{"status":"locked"}`, noPerm), http.StatusForbidden, "not_allowed")
	// Permission is checked before existence and status validation in the service.
	assertError(t, send(p.handler, http.MethodPatch, "/api/admin/cities/999999", `{"status":"open"}`, noPerm), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPatch, path, `{"status":"bad"}`, noPerm), http.StatusForbidden, "not_allowed")
}

func TestAdminReports_LockedNeighborhoodCount(t *testing.T) {
	p := adminTest(t)
	city := adminCityByID(t, p.svc, p.ashford.CityID)
	other := addAdminArea(t, p.svc.DB, city.ID, "Harbour Road", "harbour-road")
	p.post(t, p.ashford.ID, "First post")
	p.post(t, other.ID, "Second post")
	report := p.report(t, nil, &p.writer.ID, "Unkind", 0)

	counts := func() (float64, float64) {
		t.Helper()
		rows := assertReports(t, p.handler, "", p.ownerCookie, report)
		adminUser, ok := rows[0]["user"].(map[string]any)
		if !ok {
			t.Fatalf("report user = %v, want object", rows[0]["user"])
		}
		profile := decodeObject(t, send(p.handler, http.MethodGet, fmt.Sprintf("/api/users/%d", p.writer.ID), "", nil), http.StatusOK)
		adminCount, ok := adminUser["contribution_count"].(float64)
		if !ok {
			t.Fatalf("admin contribution_count = %v", adminUser["contribution_count"])
		}
		profileCount, ok := profile["contribution_count"].(float64)
		if !ok {
			t.Fatalf("profile contribution_count = %v", profile["contribution_count"])
		}
		return profileCount, adminCount
	}

	if profileCount, adminCount := counts(); profileCount != 2 || adminCount != 2 {
		t.Fatalf("before locking: profile count = %v, admin count = %v, want 2 and 2", profileCount, adminCount)
	}

	manager := p.admin(t, &city.ID, service.PermNeighborhoodsManage)
	assertDone(t, p.handler, http.MethodPatch, "/api/admin/cities/"+city.Slug+"/neighborhoods", fmt.Sprintf(`{"ids":[%d],"status":"locked"}`, other.ID), manager)

	profileCount, adminCount := counts()
	if profileCount != 1 || adminCount != profileCount {
		t.Fatalf("after locking: profile count = %v, admin count = %v, want 1 and equal", profileCount, adminCount)
	}
}
