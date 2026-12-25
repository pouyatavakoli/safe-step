package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSessionCookie_SetAndClear(t *testing.T) {
	expiresAt := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)

	for _, secure := range []bool{true, false} {
		rec := httptest.NewRecorder()
		setSessionCookie(rec, "token", expiresAt, secure)
		clearSessionCookie(rec, secure)

		cookies := rec.Result().Cookies()
		if len(cookies) != 2 {
			t.Fatalf("got %d cookies, want 2", len(cookies))
		}
		for _, c := range cookies {
			if c.Name != sessionCookieName || c.Path != "/" || !c.HttpOnly ||
				c.Secure != secure || c.SameSite != http.SameSiteLaxMode {
				t.Fatalf("cookie = %+v (secure %v)", c, secure)
			}
		}
		if cookies[0].Value != "token" || !cookies[0].Expires.Equal(expiresAt) {
			t.Fatalf("set cookie = %+v", cookies[0])
		}
		if cookies[1].Value != "" || cookies[1].MaxAge >= 0 {
			t.Fatalf("cleared cookie = %+v", cookies[1])
		}
	}
}
