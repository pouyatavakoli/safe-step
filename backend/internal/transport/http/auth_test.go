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
