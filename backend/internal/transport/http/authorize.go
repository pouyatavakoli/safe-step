package httpapi

import (
	"context"
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// accessKey is the context key for the access resolved by RequireAdmin.
type accessKey struct{}

// RequireLogin returns 401 for guests.
func (a *authAPI) RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentUser(r.Context()); !ok {
			a.writeErrorStatus(w, http.StatusUnauthorized, "unauthorized", "login required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAdmin returns 403 for ordinary users and 401 for guests.
func (a *authAPI) RequireAdmin(next http.Handler) http.Handler {
	return a.RequireLogin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := currentUser(r.Context())
		access, err := a.service.Access(user.ID)
		if err != nil {
			a.writeError(w, err)
			return
		}
		if access.Role != "admin" && access.Role != "owner" {
			a.writeErrorStatus(w, http.StatusForbidden, "not_allowed", "admin access required")
			return
		}
		// Reuse the access loaded for this request in the handler.
		ctx := context.WithValue(r.Context(), accessKey{}, access)
		next.ServeHTTP(w, r.WithContext(ctx))
	}))
}

// RequirePermission returns 403 if a platform-wide permission is missing.
// City-scoped checks stay in the service layer. It reuses the existing can guard.
func (a *authAPI) RequirePermission(key string, next http.Handler) http.Handler {
	return a.RequireLogin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := currentUser(r.Context())
		if err := a.service.Can(user.ID, key, nil); err != nil {
			a.writeError(w, err)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func (a *authAPI) adminMe(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r.Context())
	if !ok {
		a.writeErrorStatus(w, http.StatusUnauthorized, "unauthorized", "login required")
		return
	}
	access, ok := r.Context().Value(accessKey{}).(service.Access)
	if !ok {
		var err error
		access, err = a.service.Access(user.ID)
		if err != nil {
			a.writeError(w, err)
			return
		}
	}
	a.writeJSON(w, http.StatusOK, map[string]any{
		"user":        newUserResponse(user),
		"role":        access.Role,
		"permissions": access.Permissions,
	})
}
