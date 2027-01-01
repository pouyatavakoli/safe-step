package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

var catShapeKeys = []string{"id", "breed", "name", "city_slug", "neighborhood_slug", "activity", "owner", "ends_at"}

func httpCat(t *testing.T, svc *service.Service, owner models.User, area models.Neighborhood, name string, anonymous bool, ends time.Time) models.Cat {
	t.Helper()
	return models.Cat{
		OwnerID: owner.ID, Breed: "lion", Name: name, NeighborhoodID: area.ID,
		Activity: "walk", Anonymous: anonymous, EndsAt: &ends,
		CreatedAt: testNow, UpdatedAt: testNow,
	}
}

func TestCatShop_Shape(t *testing.T) {
	handler, svc := authTest(t)
	city := placesCity(t, svc, "Ashford", "ashford", "open")
	area := placesLockedArea(t, svc, city, "Market", "market")
	if err := svc.DB.Model(&area).Update("status", "open").Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.DB.Create(&models.CatPrice{Breed: "lion", WeeklyPrice: 80000}).Error; err != nil {
		t.Fatal(err)
	}
	body := decodeObject(t, send(handler, http.MethodGet, "/api/cats/shop", "", nil), http.StatusOK)
	assertKeys(t, body, "cats", "stays", "min_gift", "max_gift", "homes")
	if len(body["cats"].([]any)) != 1 || len(body["stays"].([]any)) != 3 || len(body["homes"].([]any)) != 1 {
		t.Fatalf("shop lists = cats:%v stays:%v homes:%v", body["cats"], body["stays"], body["homes"])
	}
	assertKeys(t, body["cats"].([]any)[0].(map[string]any), "breed", "weekly_price")
	assertKeys(t, body["stays"].([]any)[0].(map[string]any), "days", "weeks_paid")
	home := body["homes"].([]any)[0].(map[string]any)
	assertKeys(t, home, "city_slug", "neighborhood_slug", "free")
}

func TestCityCats_Shape(t *testing.T) {
	handler, svc := authTest(t)
	city := placesCity(t, svc, "Ashford", "ashford", "open")
	area := placesLockedArea(t, svc, city, "Market", "market")
	if err := svc.DB.Model(&area).Update("status", "open").Error; err != nil {
		t.Fatal(err)
	}
	owner := testutil.User(t, svc.DB)
	ends := testNow.Add(time.Hour)
	cat := httpCat(t, svc, owner, area, "Milo", true, ends)
	if err := svc.DB.Create(&cat).Error; err != nil {
		t.Fatal(err)
	}
	rec := send(handler, http.MethodGet, "/api/cities/ashford/cats", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if rows == nil || len(rows) != 1 {
		t.Fatalf("cats = %#v, want one cat in a non-null list", rows)
	}
	assertKeys(t, rows[0], catShapeKeys...)
	if rows[0]["owner"] != nil || rows[0]["name"] != "Milo" {
		t.Fatalf("anonymous cat = %v", rows[0])
	}
	if _, exists := rows[0]["owner_id"]; exists {
		t.Fatalf("public cat exposes owner_id: %v", rows[0])
	}
}

func TestCatFriends_Shape(t *testing.T) {
	handler, svc := authTest(t)
	city := placesCity(t, svc, "Ashford", "ashford", "open")
	area := placesLockedArea(t, svc, city, "Market", "market")
	if err := svc.DB.Model(&area).Update("status", "open").Error; err != nil {
		t.Fatal(err)
	}
	owner := testutil.User(t, svc.DB)
	ends := testNow.Add(time.Hour)
	cat := httpCat(t, svc, owner, area, "Milo", true, ends)
	if err := svc.DB.Create(&cat).Error; err != nil {
		t.Fatal(err)
	}
	donation := models.Donation{UserID: owner.ID, Kind: "gift", Status: "paid", Amount: 20000, CreatedAt: testNow}
	if err := svc.DB.Create(&donation).Error; err != nil {
		t.Fatal(err)
	}
	body := decodeObject(t, send(handler, http.MethodGet, "/api/cats/friends", "", nil), http.StatusOK)
	assertKeys(t, body, "cats", "people")
	if body["cats"] == nil || body["people"] == nil {
		t.Fatalf("friends lists must be arrays: %v", body)
	}
	if len(body["cats"].([]any)) != 1 {
		t.Fatalf("cats = %v", body["cats"])
	}
	assertKeys(t, body["cats"].([]any)[0].(map[string]any), catShapeKeys...)
	if body["cats"].([]any)[0].(map[string]any)["owner"] != nil {
		t.Fatalf("anonymous owner leaked: %v", body["cats"])
	}
	if len(body["people"].([]any)) != 1 {
		t.Fatalf("people = %v", body["people"])
	}
	assertKeys(t, body["people"].([]any)[0].(map[string]any), "id", "display_name")
}

func TestCats_UnnamedOwner(t *testing.T) {
	handler, svc := authTest(t)
	city := placesCity(t, svc, "Ashford", "ashford", "open")
	area := placesLockedArea(t, svc, city, "Market", "market")
	if err := svc.DB.Model(&area).Update("status", "open").Error; err != nil {
		t.Fatal(err)
	}
	user := testutil.User(t, svc.DB)
	cat := httpCat(t, svc, user, area, "Milo", true, testNow.Add(time.Hour))
	if err := svc.DB.Create(&cat).Error; err != nil {
		t.Fatal(err)
	}
	rec := send(handler, http.MethodGet, "/api/me/cats", "", userSession(t, svc, user.ID))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("own cats = %v", rows)
	}
	assertKeys(t, rows[0], append(catShapeKeys, "anonymous", "hidden_reason")...)
	if rows[0]["owner"] != nil || rows[0]["anonymous"] != true {
		t.Fatalf("own anonymous cat = %v", rows[0])
	}
}

func TestUpdateCat_Statuses(t *testing.T) {
	valid := `{"name":"Milo Two","city_slug":"ashford","neighborhood_slug":"market","activity":"sleep","anonymous":true}`
	for _, field := range []string{"name", "city_slug", "neighborhood_slug", "activity", "anonymous"} {
		t.Run("missing_"+field, func(t *testing.T) {
			handler, svc := authTest(t)
			owner := testutil.User(t, svc.DB)
			city := placesCity(t, svc, "Ashford", "ashford", "open")
			area := placesLockedArea(t, svc, city, "Market", "market")
			cat := httpCat(t, svc, owner, area, "Milo", false, testNow.Add(time.Hour))
			if err := svc.DB.Create(&cat).Error; err != nil {
				t.Fatal(err)
			}
			var body map[string]any
			if err := json.Unmarshal([]byte(valid), &body); err != nil {
				t.Fatal(err)
			}
			delete(body, field)
			encoded, _ := json.Marshal(body)
			assertError(t, send(handler, http.MethodPatch, fmt.Sprintf("/api/cats/%d", cat.ID), string(encoded), userSession(t, svc, owner.ID)), http.StatusBadRequest, "invalid")
		})
	}
	t.Run("statuses", func(t *testing.T) {
		handler, svc := authTest(t)
		owner, other := testutil.User(t, svc.DB), testutil.User(t, svc.DB)
		city := placesCity(t, svc, "Ashford", "ashford", "open")
		area := placesLockedArea(t, svc, city, "Market", "market")
		otherArea := placesLockedArea(t, svc, city, "Station", "station")
		cat := httpCat(t, svc, owner, area, "Milo", false, testNow.Add(time.Hour))
		if err := svc.DB.Create(&cat).Error; err != nil {
			t.Fatal(err)
		}
		if got := send(handler, http.MethodPatch, fmt.Sprintf("/api/cats/%d", cat.ID), valid, userSession(t, svc, owner.ID)); got.Code != http.StatusOK {
			t.Fatalf("update status = %d, body %q", got.Code, got.Body.String())
		}
		assertError(t, send(handler, http.MethodPatch, "/api/cats/999999", valid, userSession(t, svc, owner.ID)), http.StatusNotFound, "not_found")
		assertError(t, send(handler, http.MethodPatch, fmt.Sprintf("/api/cats/%d", cat.ID), valid, userSession(t, svc, other.ID)), http.StatusNotFound, "not_found")
		assertError(t, send(handler, http.MethodPatch, fmt.Sprintf("/api/cats/%d", cat.ID), valid, nil), http.StatusUnauthorized, "unauthorized")
		banned := testutil.User(t, svc.DB)
		testutil.Ban(t, svc.DB, banned, nil)
		assertError(t, send(handler, http.MethodPatch, fmt.Sprintf("/api/cats/%d", cat.ID), valid, userSession(t, svc, banned.ID)), http.StatusForbidden, "not_allowed")
		for i := 0; i < 3; i++ {
			full := httpCat(t, svc, owner, otherArea, fmt.Sprintf("Full%d", i), false, testNow.Add(time.Hour))
			if err := svc.DB.Create(&full).Error; err != nil {
				t.Fatal(err)
			}
		}
		fullMove := `{"name":"Milo","city_slug":"ashford","neighborhood_slug":"station","activity":"walk","anonymous":false}`
		assertError(t, send(handler, http.MethodPatch, fmt.Sprintf("/api/cats/%d", cat.ID), fullMove, userSession(t, svc, owner.ID)), http.StatusConflict, "conflict")
	})
}
