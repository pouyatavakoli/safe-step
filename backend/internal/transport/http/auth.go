package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// authAPI serves the account and session endpoints.
type authAPI struct {
	*api
	service      *service.Service
	cookieSecure bool
}

// userResponse is what the API says about the logged-in user. It is separate
// from models.User so that a new column is never exposed by accident.
type userResponse struct {
	ID           uint      `json:"id"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"display_name"`
	Bio          string    `json:"bio"`
	AvatarURL    string    `json:"avatar_url"`
	IsVerified   bool      `json:"is_verified"`
	IsAdmin      bool      `json:"is_admin"`
	IsOwner      bool      `json:"is_owner"`
	PostKarma    int       `json:"post_karma"`
	CommentKarma int       `json:"comment_karma"`
	CreatedAt    time.Time `json:"created_at"`
}

func newUserResponse(user models.User) userResponse {
	return userResponse{
		ID:           user.ID,
		Email:        user.Email,
		DisplayName:  user.DisplayName,
		Bio:          user.Bio,
		AvatarURL:    user.AvatarURL,
		IsVerified:   user.IsVerified,
		IsAdmin:      user.IsAdmin && user.RemovedAt == nil,
		IsOwner:      user.IsOwner != nil && *user.IsOwner,
		PostKarma:    user.PostKarma,
		CommentKarma: user.CommentKarma,
		CreatedAt:    user.CreatedAt,
	}
}

// userKey is the context key of the logged-in user.
type userKey struct{}

// currentUser returns the logged-in user, and false for a guest.
func currentUser(ctx context.Context) (models.User, bool) {
	user, ok := ctx.Value(userKey{}).(models.User)
	return user, ok
}

// loadUser puts the user of the session cookie in the request context. A
// request without a usable session continues as a guest.
func (a *authAPI) loadUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token := sessionToken(r); token != "" {
			user, err := a.service.SessionUser(token)
			switch {
			case err == nil:
				r = r.WithContext(context.WithValue(r.Context(), userKey{}, user))
			case !errors.Is(err, service.ErrNotFound):
				a.writeError(w, err)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (a *authAPI) me(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r.Context())
	if !ok {
		a.writeErrorStatus(w, http.StatusUnauthorized, "unauthorized", "login required")
		return
	}
	a.writeJSON(w, http.StatusOK, newUserResponse(user))
}
