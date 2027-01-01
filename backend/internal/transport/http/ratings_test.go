package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

const (
	marketPath = "/api/cities/ashford/neighborhoods/market"
	goodRating = `{"overall":4,"day_safety":5,"night_safety":3,"theft_risk":2,"solo_comfort":4,"familiarity":2}`
)

// decodeObject returns the JSON object of a response with this status.
func decodeObject(t *testing.T, rec *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body %q", rec.Code, status, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return body
}

// seededOptionIDs seeds the safety options and returns the IDs of these keys.
func seededOptionIDs(t *testing.T, svc *service.Service, keys ...string) []uint {
	t.Helper()
	if _, err := svc.Seed("owner@example.test", testPassword); err != nil {
		t.Fatalf("Seed: %v", err)
	}
	ids := make([]uint, len(keys))
	for i, key := range keys {
		var option models.SafetyOption
		if err := svc.DB.Where("key = ?", key).First(&option).Error; err != nil {
			t.Fatalf("find option %s: %v", key, err)
		}
		ids[i] = option.ID
	}
	return ids
}

func assertDetailKeys(t *testing.T, body map[string]any) {
	t.Helper()
	assertKeys(t, body, "id", "slug", "name", "status", "score", "city_slug", "safety", "my_rating")
}

func TestNeighborhoodDetail_Found(t *testing.T) {
	handler, svc := authTest(t)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	// The same slug in another city must not be found by mistake.
	userTestPlace(t, svc, "open", "briar", "market")
	user := testutil.User(t, svc.DB)
	options := seededOptionIDs(t, svc, "theft", "high")
	if _, err := svc.CreateNote(user.ID, area.ID, options, ""); err != nil {
		t.Fatalf("CreateNote: %v", err)
	}
	cookie := userSession(t, svc, user.ID)
	if rec := send(handler, http.MethodPut, marketPath+"/rating", goodRating, cookie); rec.Code != http.StatusOK {
		t.Fatalf("rate: status = %d, body %q", rec.Code, rec.Body.String())
	}
	for i := 0; i < 2; i++ {
		placesRate(t, svc, area.ID, 4, 5, 3, 2, 4)
	}

	body := decodeObject(t, send(handler, http.MethodGet, marketPath, "", cookie), http.StatusOK)
	assertDetailKeys(t, body)
	if body["id"] != float64(area.ID) || body["slug"] != "market" || body["city_slug"] != "ashford" || body["status"] != "open" {
		t.Fatalf("detail = %v", body)
	}
	score, ok := body["score"].(map[string]any)
	if !ok || score["overall"] != float64(4) || score["theft_safety"] != float64(4) || score["rating_count"] != float64(3) {
		t.Fatalf("score = %v", body["score"])
	}
	safety, ok := body["safety"].([]any)
	if !ok || len(safety) != 1 {
		t.Fatalf("safety = %v, want one line", body["safety"])
	}
	line := safety[0].(map[string]any)
	assertKeys(t, line, "option_ids", "supporters", "opposers", "confirmed")
	if fmt.Sprint(line["option_ids"]) != fmt.Sprint(options) || line["supporters"] != float64(1) ||
		line["opposers"] != float64(0) || line["confirmed"] != false {
		t.Fatalf("safety line = %v, want options %v", line, options)
	}
	rating, ok := body["my_rating"].(map[string]any)
	if !ok {
		t.Fatalf("my_rating = %v", body["my_rating"])
	}
	assertKeys(t, rating, "overall", "day_safety", "night_safety", "theft_risk", "solo_comfort", "familiarity")
	if rating["day_safety"] != float64(5) || rating["theft_risk"] != float64(2) || rating["familiarity"] != float64(2) {
		t.Fatalf("my_rating = %v", rating)
	}
}

func TestNeighborhoodDetail_Guest(t *testing.T) {
	handler, svc := authTest(t)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	placesRate(t, svc, area.ID, 4, 5, 3, 2, 4)

	body := decodeObject(t, send(handler, http.MethodGet, marketPath, "", nil), http.StatusOK)
	assertDetailKeys(t, body)
	safety, isList := body["safety"].([]any)
	// One rating is below min_ratings, so there is no score yet.
	if body["my_rating"] != nil || body["score"] != nil || !isList || len(safety) != 0 {
		t.Fatalf("detail = %v, want no rating, no score and an empty safety list", body)
	}
}

func TestNeighborhoodDetail_LockedNeighborhood(t *testing.T) {
	handler, svc := authTest(t)
	userTestPlace(t, svc, "locked", "ashford", "market")
	userTestPlace(t, svc, "open", "briar", "old-gate")
	cookie := userSession(t, svc, testutil.User(t, svc.DB).ID)

	for _, path := range []string{
		marketPath,
		"/api/cities/briar/neighborhoods/market",
		"/api/cities/atlantis/neighborhoods/old-gate",
		"/api/cities/briar/neighborhoods/old%00gate",
	} {
		assertError(t, send(handler, http.MethodGet, path, "", nil), http.StatusNotFound, "not_found")
		assertError(t, send(handler, http.MethodPut, path+"/rating", goodRating, cookie), http.StatusNotFound, "not_found")
		assertError(t, send(handler, http.MethodDelete, path+"/rating", "", cookie), http.StatusNotFound, "not_found")
	}
}

func TestSaveRating_Valid(t *testing.T) {
	handler, svc := authTest(t)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	for i := 0; i < 2; i++ {
		placesRate(t, svc, area.ID, 4, 4, 4, 4, 4)
	}
	cookie := userSession(t, svc, testutil.User(t, svc.DB).ID)

	body := decodeObject(t, send(handler, http.MethodPut, marketPath+"/rating", goodRating, cookie), http.StatusOK)
	assertDetailKeys(t, body)
	if score, ok := body["score"].(map[string]any); !ok || score["rating_count"] != float64(3) {
		t.Fatalf("score = %v, want 3 ratings", body["score"])
	}

	// A second rating replaces the first.
	changed := strings.Replace(goodRating, `"overall":4`, `"overall":1`, 1)
	body = decodeObject(t, send(handler, http.MethodPut, marketPath+"/rating", changed, cookie), http.StatusOK)
	if body["my_rating"].(map[string]any)["overall"] != float64(1) || body["score"].(map[string]any)["rating_count"] != float64(3) {
		t.Fatalf("detail after a change = %v", body)
	}
}

func TestSaveRating_InvalidFields(t *testing.T) {
	handler, svc := authTest(t)
	userTestPlace(t, svc, "open", "ashford", "market")
	cookie := userSession(t, svc, testutil.User(t, svc.DB).ID)

	for name, body := range map[string]string{
		"empty":            ``,
		"no fields":        `{}`,
		"missing field":    strings.Replace(goodRating, `"theft_risk":2,`, ``, 1),
		"null field":       strings.Replace(goodRating, `"theft_risk":2`, `"theft_risk":null`, 1),
		"too low":          strings.Replace(goodRating, `"overall":4`, `"overall":0`, 1),
		"too high":         strings.Replace(goodRating, `"solo_comfort":4`, `"solo_comfort":6`, 1),
		"familiarity high": strings.Replace(goodRating, `"familiarity":2`, `"familiarity":4`, 1),
		"not whole":        strings.Replace(goodRating, `"overall":4`, `"overall":3.5`, 1),
		"text":             strings.Replace(goodRating, `"overall":4`, `"overall":"4"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, send(handler, http.MethodPut, marketPath+"/rating", body, cookie),
				http.StatusBadRequest, "invalid")
		})
	}
}

func TestSaveRating_Banned(t *testing.T) {
	handler, svc := authTest(t)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	user := testutil.User(t, svc.DB)
	cookie := userSession(t, svc, user.ID)
	if err := svc.SaveRating(models.Rating{
		UserID: user.ID, NeighborhoodID: area.ID,
		Overall: 4, DaySafety: 4, NightSafety: 4, TheftRisk: 4, SoloComfort: 4, Familiarity: 2,
	}); err != nil {
		t.Fatalf("SaveRating: %v", err)
	}
	testutil.Ban(t, svc.DB, user, nil)

	assertError(t, send(handler, http.MethodPut, marketPath+"/rating", goodRating, cookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(handler, http.MethodDelete, marketPath+"/rating", "", cookie), http.StatusForbidden, "not_allowed")

	// Guests must log in first.
	assertError(t, send(handler, http.MethodPut, marketPath+"/rating", goodRating, nil), http.StatusUnauthorized, "unauthorized")
	assertError(t, send(handler, http.MethodDelete, marketPath+"/rating", "", nil), http.StatusUnauthorized, "unauthorized")
}

func TestDeleteRating_Exists(t *testing.T) {
	handler, svc := authTest(t)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	for i := 0; i < 3; i++ {
		placesRate(t, svc, area.ID, 4, 4, 4, 4, 4)
	}
	cookie := userSession(t, svc, testutil.User(t, svc.DB).ID)
	decodeObject(t, send(handler, http.MethodPut, marketPath+"/rating", goodRating, cookie), http.StatusOK)

	body := decodeObject(t, send(handler, http.MethodDelete, marketPath+"/rating", "", cookie), http.StatusOK)
	assertDetailKeys(t, body)
	if body["my_rating"] != nil || body["score"].(map[string]any)["rating_count"] != float64(3) {
		t.Fatalf("detail after deleting = %v", body)
	}
}

func TestDeleteRating_NotExists(t *testing.T) {
	handler, svc := authTest(t)
	userTestPlace(t, svc, "open", "ashford", "market")
	cookie := userSession(t, svc, testutil.User(t, svc.DB).ID)

	assertError(t, send(handler, http.MethodDelete, marketPath+"/rating", "", cookie), http.StatusNotFound, "not_found")
}
