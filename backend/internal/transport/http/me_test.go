package httpapi

import (
	"fmt"
	"math"
	"net/http"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

// meKeys are the fields of the frontend Me type.
var meKeys = []string{
	"id", "display_name", "bio", "post_karma", "comment_karma", "contribution_count", "created_at",
	"email", "is_verified", "role", "permissions", "trust_score", "ban", "cities", "application",
	"karma_to_apply", "unread_count",
}

func getMe(t *testing.T, handler http.Handler, cookie *http.Cookie) map[string]any {
	t.Helper()
	return decodeObject(t, send(handler, http.MethodGet, "/api/me", "", cookie), http.StatusOK)
}

func TestMe_FullShape(t *testing.T) {
	handler, svc := authTest(t)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	user := userTestUser(t, svc)
	userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, models.ContentStatusVisible, testNow)
	userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, models.ContentStatusRemoved, testNow)

	me := getMe(t, handler, userSession(t, svc, user.ID))

	assertKeys(t, me, meKeys...)
	for key, want := range map[string]any{
		"id": float64(user.ID), "display_name": "Mina", "email": user.Email, "bio": "Hello", "is_verified": false,
		"post_karma": 42.0, "comment_karma": 10.0, "contribution_count": 1.0, "role": "user",
		"ban": nil, "application": nil, "karma_to_apply": 100.0, "unread_count": 0.0,
	} {
		if me[key] != want {
			t.Errorf("%s = %v, want %v", key, me[key], want)
		}
	}
	// Empty lists, never null.
	if fmt.Sprint(me["cities"], me["permissions"]) != "[] []" {
		t.Errorf("cities = %v, permissions = %v; want empty lists", me["cities"], me["permissions"])
	}

	if err := svc.DB.Create(&models.ScoringSetting{Key: "min_karma_to_apply", Value: 250}).Error; err != nil {
		t.Fatalf("save setting: %v", err)
	}
	if me := getMe(t, handler, userSession(t, svc, user.ID)); me["karma_to_apply"] != 250.0 {
		t.Errorf("karma_to_apply = %v, want 250", me["karma_to_apply"])
	}
}

func TestMe_WithBan(t *testing.T) {
	handler, svc := authTest(t)
	user := testutil.User(t, svc.DB)
	cookie := userSession(t, svc, user.ID)
	past := testNow.Add(-time.Hour)
	testutil.Ban(t, svc.DB, user, &past)
	if me := getMe(t, handler, cookie); me["ban"] != nil {
		t.Fatalf("ended ban = %v, want none", me["ban"])
	}

	active := testutil.Ban(t, svc.DB, user, nil)
	ban, _ := getMe(t, handler, cookie)["ban"].(map[string]any)
	assertKeys(t, ban, "id", "reason", "starts_at", "ends_at")
	if ban["id"] != float64(active.ID) || ban["reason"] != "test ban" || ban["ends_at"] != nil {
		t.Fatalf("ban = %v", ban)
	}
}

func TestMe_WithCities(t *testing.T) {
	handler, svc := authTest(t)
	user, other := testutil.User(t, svc.DB), testutil.User(t, svc.DB)
	first, second := testutil.City(t, svc.DB, "open"), testutil.City(t, svc.DB, "open")
	for _, link := range []models.UserCity{
		{UserID: user.ID, CityID: second.ID, Relationship: "tourist"},
		{UserID: user.ID, CityID: first.ID, Relationship: "resident"},
		{UserID: other.ID, CityID: first.ID, Relationship: "tourist"},
	} {
		if err := svc.DB.Create(&link).Error; err != nil {
			t.Fatalf("link city: %v", err)
		}
	}

	cities := getMe(t, handler, userSession(t, svc, user.ID))["cities"]
	want := []any{
		map[string]any{"city_id": float64(first.ID), "relationship": "resident"},
		map[string]any{"city_id": float64(second.ID), "relationship": "tourist"},
	}
	if fmt.Sprint(cities) != fmt.Sprint(want) {
		t.Fatalf("cities = %v, want %v", cities, want)
	}
}

func TestMe_AdminPermissions(t *testing.T) {
	handler, svc := authTest(t)
	owner := testutil.Owner(t, svc.DB)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	admin := testutil.Admin(t, svc.DB,
		testutil.AdminGrantSpec{PermissionKey: service.PermStatsView, GrantedByID: owner.ID},
		testutil.AdminGrantSpec{PermissionKey: service.PermReportsReview, GrantedByID: owner.ID, CityID: &area.CityID},
	)

	for _, path := range []string{"/api/me", "/api/admin/me"} {
		me := decodeObject(t, send(handler, http.MethodGet, path, "", userSession(t, svc, admin.ID)), http.StatusOK)
		assertKeys(t, me, meKeys...)
		permissions := me["permissions"].([]any)
		if len(permissions) != 2 {
			t.Fatalf("permissions = %v, want 2", permissions)
		}
		city, everywhere := permissions[0].(map[string]any), permissions[1].(map[string]any)
		assertKeys(t, city, "id", "key", "city_id", "city_slug")
		if city["key"] != service.PermReportsReview || city["city_id"] != float64(area.CityID) || city["city_slug"] != "ashford" {
			t.Fatalf("city permission = %v", city)
		}
		if everywhere["key"] != service.PermStatsView || everywhere["city_id"] != nil || everywhere["city_slug"] != nil || everywhere["id"] == city["id"] {
			t.Fatalf("permission for every city = %v", everywhere)
		}
	}
}

func TestMe_ApplicationStatus(t *testing.T) {
	handler, svc := authTest(t)
	user := testutil.User(t, svc.DB)
	cookie := userSession(t, svc, user.ID)
	for i, status := range []string{"rejected", "pending"} {
		if err := svc.DB.Create(&models.AdminApplication{
			UserID: user.ID, Message: "Please", Status: status, CreatedAt: testNow.Add(time.Duration(i) * time.Hour),
		}).Error; err != nil {
			t.Fatalf("create application: %v", err)
		}
		if got := getMe(t, handler, cookie)["application"]; got != status {
			t.Fatalf("application = %v, want %s", got, status)
		}
	}
}

func TestMe_TrustScore(t *testing.T) {
	handler, svc := authTest(t)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	user := testutil.User(t, svc.DB)
	if err := svc.DB.Model(&user).Updates(map[string]any{
		"is_verified": true, "post_karma": 60, "comment_karma": 39, "created_at": testNow.Add(-73 * day),
	}).Error; err != nil {
		t.Fatalf("update user: %v", err)
	}
	for range 4 {
		userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, models.ContentStatusVisible, testNow)
	}
	userTestPost(t, svc, user.ID, area.ID, models.ContentKindReview, models.ContentStatusRemoved, testNow)

	// Age 73 of 365 days, verified, karma 99, 4 of 20 contributions, 1 removed.
	want := 1 + 0.5*0.2 + 0.5 + 2.0/3 + 0.25*0.2 - 0.25
	got, _ := getMe(t, handler, userSession(t, svc, user.ID))["trust_score"].(float64)
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("trust_score = %v, want %v", got, want)
	}
}
