package httpapi

import (
	"net/http"
	"time"
)

// sessionCookieName is the cookie that holds the raw session token.
const sessionCookieName = "session"

// sessionCookie returns the session cookie with the settings of docs/AUTH.md.
func sessionCookie(value string, secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
}

// setSessionCookie sends a cookie that expires together with its session.
func setSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time, secure bool) {
	cookie := sessionCookie(token, secure)
	cookie.Expires = expiresAt
	http.SetCookie(w, cookie)
}

// clearSessionCookie tells the browser to delete the session cookie.
func clearSessionCookie(w http.ResponseWriter, secure bool) {
	cookie := sessionCookie("", secure)
	cookie.MaxAge = -1
	http.SetCookie(w, cookie)
}

// sessionToken returns the token the request carries, or "" if it has none.
func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}
