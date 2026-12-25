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
