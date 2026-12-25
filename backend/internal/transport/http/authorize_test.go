package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func TestRequireLogin_Guest(t *testing.T) {
	handler, _ := authTest(t)

	// Guest (no cookie) -> 401
	assertError(t, send(handler, http.MethodGet, "/api/admin/me", "", nil),
		http.StatusUnauthorized, "unauthorized")
}

func TestRequireAdmin_User(t *testing.T) {
	handler, svc := authTest(t)
	user := testutil.User(t, svc.DB)
	token, _, err := svc.CreateSession(user.ID, false)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	// Ordinary logged-in user -> 403
	assertError(t, send(handler, http.MethodGet, "/api/admin/me", "",
		&http.Cookie{Name: sessionCookieName, Value: token}),
		http.StatusForbidden, "not_allowed")
}

func TestRequirePermission_MissingAndHeld(t *testing.T) {
	svc := service.New(testutil.NewDB(t))
	svc.Now = func() time.Time { return testNow }
	a := &api{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	auth := &authAPI{api: a, service: svc, cookieSecure: true}

	owner := testutil.Owner(t, svc.DB)
	admin := testutil.Admin(t, svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView,
		GrantedByID:   owner.ID,
	})
	user := testutil.User(t, svc.DB)

	// Mount a test-only endpoint protected by RequirePermission.
	mux := http.NewServeMux()
	mux.Handle("GET /protected", auth.RequirePermission(service.PermStatsView, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.writeJSON(w, http.StatusOK, map[string]string{"ok": "yes"})
	})))
	protected := a.middleware(auth.loadUser(a.routes(mux)))

	adminToken, _, err := svc.CreateSession(admin.ID, false)
	if err != nil {
		t.Fatalf("CreateSession admin: %v", err)
	}
	userToken, _, err := svc.CreateSession(user.ID, false)
	if err != nil {
		t.Fatalf("CreateSession user: %v", err)
	}
	ownerToken, _, err := svc.CreateSession(owner.ID, false)
	if err != nil {
		t.Fatalf("CreateSession owner: %v", err)
	}

	// Missing permission (ordinary user) -> 403
	assertError(t, send(protected, http.MethodGet, "/protected", "",
		&http.Cookie{Name: sessionCookieName, Value: userToken}),
		http.StatusForbidden, "not_allowed")

	// Held permission (admin with global grant) -> 200
	rec := send(protected, http.MethodGet, "/protected", "",
		&http.Cookie{Name: sessionCookieName, Value: adminToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("admin with permission status = %d body=%q", rec.Code, rec.Body.String())
	}

	// Owner has all permissions -> 200
	rec = send(protected, http.MethodGet, "/protected", "",
		&http.Cookie{Name: sessionCookieName, Value: ownerToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("owner status = %d body=%q", rec.Code, rec.Body.String())
	}

	// Guest -> 401
	assertError(t, send(protected, http.MethodGet, "/protected", "", nil),
		http.StatusUnauthorized, "unauthorized")
}

func TestAdminMe_AdminAndOwner(t *testing.T) {
	handler, svc := authTest(t)
	owner := testutil.Owner(t, svc.DB)
	admin := testutil.Admin(t, svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermReportsReview,
		GrantedByID:   owner.ID,
	})

	adminToken, _, err := svc.CreateSession(admin.ID, false)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	ownerToken, _, err := svc.CreateSession(owner.ID, false)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	for name, token := range map[string]string{"admin": adminToken, "owner": ownerToken} {
		t.Run(name, func(t *testing.T) {
			rec := send(handler, http.MethodGet, "/api/admin/me", "",
				&http.Cookie{Name: sessionCookieName, Value: token})
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d body=%q", rec.Code, rec.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if body["role"] == nil || body["permissions"] == nil || body["user"] == nil {
				t.Fatalf("body missing fields: %v", body)
			}
		})
	}
}

func TestAdminMe_BannedOrRemovedAdmin(t *testing.T) {
	handler, svc := authTest(t)
	owner := testutil.Owner(t, svc.DB)

	banned := testutil.Admin(t, svc.DB, testutil.AdminGrantSpec{PermissionKey: service.PermStatsView, GrantedByID: owner.ID})
	testutil.Ban(t, svc.DB, banned, nil)
	bannedToken, _, err := svc.CreateSession(banned.ID, false)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	removed := testutil.Admin(t, svc.DB, testutil.AdminGrantSpec{PermissionKey: service.PermStatsView, GrantedByID: owner.ID})
	removedAt := testNow.Add(-time.Hour)
	if err := svc.DB.Model(&models.User{}).Where("id = ?", removed.ID).Update("removed_at", removedAt).Error; err != nil {
		t.Fatalf("remove: %v", err)
	}
	removedToken, _, err := svc.CreateSession(removed.ID, false)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	// Banned admin: still an admin record (role=admin) but has no permissions.
	rec := send(handler, http.MethodGet, "/api/admin/me", "", &http.Cookie{Name: sessionCookieName, Value: bannedToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("banned admin status = %d body=%q", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	perms, _ := body["permissions"].([]any)
	if len(perms) != 0 {
		t.Fatalf("banned admin permissions = %v; want empty", perms)
	}

	// Removed admin is no longer active admin -> role becomes user -> 403.
	assertError(t, send(handler, http.MethodGet, "/api/admin/me", "", &http.Cookie{Name: sessionCookieName, Value: removedToken}),
		http.StatusForbidden, "not_allowed")
}

func TestRequirePermission_CityGrantIsNotEnough(t *testing.T) {
	svc := service.New(testutil.NewDB(t))
	svc.Now = func() time.Time { return testNow }
	a := &api{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	auth := &authAPI{api: a, service: svc, cookieSecure: true}

	owner := testutil.Owner(t, svc.DB)
	city := testutil.City(t, svc.DB, "open")
	admin := testutil.Admin(t, svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView,
		GrantedByID:   owner.ID,
		CityID:        &city.ID,
	})

	mux := http.NewServeMux()
	mux.Handle("GET /protected", auth.RequirePermission(service.PermStatsView, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.writeJSON(w, http.StatusOK, map[string]string{"ok": "yes"})
	})))
	protected := a.middleware(auth.loadUser(a.routes(mux)))

	token, _, err := svc.CreateSession(admin.ID, false)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	// A city-scoped grant must fail a platform-wide check.
	assertError(t, send(protected, http.MethodGet, "/protected", "",
		&http.Cookie{Name: sessionCookieName, Value: token}),
		http.StatusForbidden, "not_allowed")
}

func TestAdminMe_RevocationAppliesImmediately(t *testing.T) {
	handler, svc := authTest(t)
	owner := testutil.Owner(t, svc.DB)
	grant := testutil.Admin(t, svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView,
		GrantedByID:   owner.ID,
	})
	token, _, err := svc.CreateSession(grant.ID, false)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	cookie := &http.Cookie{Name: sessionCookieName, Value: token}

	rec := send(handler, http.MethodGet, "/api/admin/me", "", cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("status before revocation = %d body=%q", rec.Code, rec.Body.String())
	}
	var body struct {
		Permissions []service.PermissionGrant `json:"permissions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Permissions) != 1 {
		t.Fatalf("permissions before revocation = %v", body.Permissions)
	}

	// Revoking the grant must apply on the next request, with no stale context cache.
	if err := svc.DB.Model(&models.AdminGrant{}).
		Where("admin_id = ?", grant.ID).
		Update("revoked_at", testNow).Error; err != nil {
		t.Fatalf("revoke grant: %v", err)
	}
	rec = send(handler, http.MethodGet, "/api/admin/me", "", cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("status after revocation = %d body=%q", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Permissions) != 0 {
		t.Fatalf("permissions after revocation = %v; want empty", body.Permissions)
	}

	// Removing the admin must end admin access on the next request too.
	if err := svc.DB.Model(&models.User{}).
		Where("id = ?", grant.ID).
		Update("removed_at", testNow).Error; err != nil {
		t.Fatalf("remove admin: %v", err)
	}
	assertError(t, send(handler, http.MethodGet, "/api/admin/me", "", cookie),
		http.StatusForbidden, "not_allowed")
}
