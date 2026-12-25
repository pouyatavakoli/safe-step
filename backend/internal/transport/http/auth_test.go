package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

const testPassword = "correct-password"

var testNow = time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)

// authTest returns the whole API over a fresh database with a fixed clock.
func authTest(t *testing.T) (http.Handler, *service.Service) {
	t.Helper()

	svc := service.New(testutil.NewDB(t))
	svc.Now = func() time.Time { return testNow }
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewHandler(logger, svc, true), svc
}

// send makes one request. A nil cookie sends none.
func send(handler http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestMe_Guest(t *testing.T) {
	handler, svc := authTest(t)
	user := testutil.User(t, svc.DB)
	expired, _, err := svc.CreateSession(user.ID, false)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	svc.Now = func() time.Time { return testNow.Add(8 * 24 * time.Hour) }

	for name, value := range map[string]string{
		"no cookie": "",
		"invalid":   "not-a-token",
		"unknown":   strings.Repeat("0", 64),
		"expired":   expired,
	} {
		t.Run(name, func(t *testing.T) {
			var cookie *http.Cookie
			if value != "" {
				cookie = &http.Cookie{Name: sessionCookieName, Value: value}
			}
			assertError(t, send(handler, http.MethodGet, "/api/me", "", cookie),
				http.StatusUnauthorized, "unauthorized")
		})
	}
}

func TestMe_ReturnsUser(t *testing.T) {
	handler, svc := authTest(t)
	user := testutil.User(t, svc.DB)
	token, _, err := svc.CreateSession(user.ID, false)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	rec := send(handler, http.MethodGet, "/api/me", "",
		&http.Cookie{Name: sessionCookieName, Value: token})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["email"] != user.Email || body["is_verified"] != false {
		t.Fatalf("body = %v", body)
	}
	if strings.Contains(rec.Body.String(), user.PasswordHash) ||
		strings.Contains(strings.ToLower(rec.Body.String()), "password") {
		t.Fatalf("response exposes the password hash: %q", rec.Body.String())
	}
}

const day = 24 * time.Hour

// registerUser creates an account with testPassword.
func registerUser(t *testing.T, svc *service.Service) models.User {
	t.Helper()

	user, err := svc.Register("sara@example.test", testPassword, "Sara")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	return user
}

func loginBody(email, password string) string {
	return `{"email":"` + email + `","password":"` + password + `"}`
}

// responseCookie returns the one session cookie of a response.
func responseCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != sessionCookieName {
		t.Fatalf("cookies = %v (status %d, body %q)", cookies, rec.Code, rec.Body.String())
	}
	return cookies[0]
}

// login logs sara in and returns the session cookie.
func login(t *testing.T, handler http.Handler, old *http.Cookie) *http.Cookie {
	t.Helper()

	rec := send(handler, http.MethodPost, "/api/auth/login",
		loginBody("sara@example.test", testPassword), old)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body %q", rec.Code, rec.Body.String())
	}
	return responseCookie(t, rec)
}

// assertLifetime checks that the cookie and the only session end together.
func assertLifetime(t *testing.T, svc *service.Service, cookie *http.Cookie, lifetime time.Duration) {
	t.Helper()

	want := testNow.Add(lifetime)
	if !cookie.Expires.Equal(want) {
		t.Fatalf("cookie expires %v, want %v", cookie.Expires, want)
	}
	var sessions []models.Session
	if err := svc.DB.Find(&sessions).Error; err != nil {
		t.Fatalf("load sessions: %v", err)
	}
	if len(sessions) != 1 || !sessions[0].ExpiresAt.Equal(want) {
		t.Fatalf("sessions = %+v, want one expiring %v", sessions, want)
	}
}

func TestRegister_LogsIn(t *testing.T) {
	handler, svc := authTest(t)
	body := `{"email":"sara@example.test","password":"` + testPassword + `","display_name":"Sara"}`

	rec := send(handler, http.MethodPost, "/api/auth/register", body, nil)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	cookie := responseCookie(t, rec)
	assertLifetime(t, svc, cookie, 7*day)
	if !strings.Contains(rec.Body.String(), `"is_verified":false`) ||
		strings.Contains(strings.ToLower(rec.Body.String()), "password") {
		t.Fatalf("body = %q", rec.Body.String())
	}
	if me := send(handler, http.MethodGet, "/api/me", "", cookie); me.Code != http.StatusOK {
		t.Fatalf("me status = %d", me.Code)
	}

	// The same email again is a conflict; bad input is invalid.
	assertError(t, send(handler, http.MethodPost, "/api/auth/register", body, nil),
		http.StatusConflict, "conflict")
	assertError(t, send(handler, http.MethodPost, "/api/auth/register", `{}`, nil),
		http.StatusBadRequest, "invalid")
}

func TestLogin_SetsSecureCookie(t *testing.T) {
	handler, svc := authTest(t)
	registerUser(t, svc)

	cookie := login(t, handler, nil)

	if !cookie.HttpOnly || !cookie.Secure || cookie.Path != "/" ||
		cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie = %+v", cookie)
	}
	assertLifetime(t, svc, cookie, 7*day)
}

func TestLogin_StaySignedIn(t *testing.T) {
	handler, svc := authTest(t)
	registerUser(t, svc)
	body := `{"email":"sara@example.test","password":"` + testPassword + `","stay_signed_in":true}`

	rec := send(handler, http.MethodPost, "/api/auth/login", body, nil)

	assertLifetime(t, svc, responseCookie(t, rec), 30*day)
}

func TestLogin_SameErrorForUnknownAndWrong(t *testing.T) {
	handler, svc := authTest(t)
	registerUser(t, svc)

	unknown := send(handler, http.MethodPost, "/api/auth/login",
		loginBody("nobody@example.test", testPassword), nil)
	wrong := send(handler, http.MethodPost, "/api/auth/login",
		loginBody("sara@example.test", "wrong-password"), nil)

	assertError(t, unknown, http.StatusUnauthorized, "unauthorized")
	assertError(t, wrong, http.StatusUnauthorized, "unauthorized")
	if unknown.Body.String() != wrong.Body.String() {
		t.Fatalf("bodies differ: %q and %q", unknown.Body.String(), wrong.Body.String())
	}
	if len(unknown.Result().Cookies())+len(wrong.Result().Cookies()) != 0 {
		t.Fatal("a failed login set a cookie")
	}
}

func TestLogin_ReplacesOldSession(t *testing.T) {
	handler, svc := authTest(t)
	registerUser(t, svc)
	old := login(t, handler, nil)

	fresh := login(t, handler, old)

	if fresh.Value == old.Value {
		t.Fatal("login kept the old token")
	}
	assertError(t, send(handler, http.MethodGet, "/api/me", "", old),
		http.StatusUnauthorized, "unauthorized")
	if rec := send(handler, http.MethodGet, "/api/me", "", fresh); rec.Code != http.StatusOK {
		t.Fatalf("new session status = %d", rec.Code)
	}
}

func TestLogout_EndsSession(t *testing.T) {
	handler, svc := authTest(t)
	registerUser(t, svc)
	cookie := login(t, handler, nil)

	// The second logout and the one without a cookie also succeed.
	for _, sent := range []*http.Cookie{cookie, cookie, nil} {
		rec := send(handler, http.MethodPost, "/api/auth/logout", "", sent)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("logout status = %d, body %q", rec.Code, rec.Body.String())
		}
		if cleared := responseCookie(t, rec); cleared.Value != "" || cleared.MaxAge >= 0 {
			t.Fatalf("cookie not cleared: %+v", cleared)
		}
	}

	assertError(t, send(handler, http.MethodGet, "/api/me", "", cookie),
		http.StatusUnauthorized, "unauthorized")
}

func TestLogin_BannedUser(t *testing.T) {
	handler, svc := authTest(t)
	user := registerUser(t, svc)
	testutil.Ban(t, svc.DB, user, nil)

	cookie := login(t, handler, nil)

	if rec := send(handler, http.MethodGet, "/api/me", "", cookie); rec.Code != http.StatusOK {
		t.Fatalf("me status = %d", rec.Code)
	}
}

func TestMe_RoleAndPermissions(t *testing.T) {
	handler, svc := authTest(t)
	owner := testutil.Owner(t, svc.DB)
	admin := testutil.Admin(t, svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView,
		GrantedByID:   owner.ID,
	})
	user := testutil.User(t, svc.DB)

	for _, tc := range []struct {
		name      string
		userID    uint
		wantRole  string
		wantCount int
	}{
		{"user", user.ID, "user", 0},
		{"admin", admin.ID, "admin", 1},
		{"owner", owner.ID, "owner", 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token, _, err := svc.CreateSession(tc.userID, false)
			if err != nil {
				t.Fatalf("CreateSession: %v", err)
			}
			rec := send(handler, http.MethodGet, "/api/me", "",
				&http.Cookie{Name: sessionCookieName, Value: token})
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
			}
			var body struct {
				Role        string                    `json:"role"`
				Permissions []service.PermissionGrant `json:"permissions"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if body.Role != tc.wantRole {
				t.Fatalf("role = %q, want %q", body.Role, tc.wantRole)
			}
			if body.Permissions == nil {
				t.Fatal("permissions is null, want []")
			}
			if len(body.Permissions) != tc.wantCount {
				t.Fatalf("permissions = %v, want %d", body.Permissions, tc.wantCount)
			}
			if tc.name == "admin" {
				grant := body.Permissions[0]
				if grant.Key != service.PermStatsView || grant.CityID != nil {
					t.Fatalf("admin grant = %+v, want global stats.view", grant)
				}
			}
		})
	}
}
