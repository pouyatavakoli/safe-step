package httpapi

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// authAPI serves the account and session endpoints.
type authAPI struct {
	*api
	service      *service.Service
	cookieSecure bool
	mailer       mail.Mailer
	appURL       string
	background   sync.WaitGroup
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

type meResponse struct {
	userResponse
	Role        service.Role              `json:"role"`
	Permissions []service.PermissionGrant `json:"permissions"`
}

func (a *authAPI) me(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r.Context())
	if !ok {
		a.writeErrorStatus(w, http.StatusUnauthorized, "unauthorized", "login required")
		return
	}
	access, err := a.service.Access(user.ID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, meResponse{
		userResponse: newUserResponse(user),
		Role:         access.Role,
		Permissions:  access.Permissions,
	})
}

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type loginRequest struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	StaySignedIn bool   `json:"stay_signed_in"`
}

func (a *authAPI) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}

	user, err := a.service.Register(req.Email, req.Password, req.DisplayName)
	if err != nil {
		a.writeError(w, err)
		return
	}

	// Registration always gives the short session.
	if err := a.startSession(w, r, user.ID, false); err != nil {
		a.writeError(w, err)
		return
	}
	// A mail failure must never undo a completed registration.
	a.sendVerifyEmail(r.Context(), user.ID, user.Email)
	a.writeJSON(w, http.StatusCreated, newUserResponse(user))
}

func (a *authAPI) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}

	user, err := a.service.Authenticate(req.Email, req.Password)
	if errors.Is(err, service.ErrNotAllowed) {
		// One message, so that login does not reveal who has an account.
		a.writeErrorStatus(w, http.StatusUnauthorized, "unauthorized", "invalid email or password")
		return
	}
	if err != nil {
		a.writeError(w, err)
		return
	}

	if err := a.startSession(w, r, user.ID, req.StaySignedIn); err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, newUserResponse(user))
}

// startSession gives the browser a new session and ends the one it had.
func (a *authAPI) startSession(w http.ResponseWriter, r *http.Request, userID uint, staySignedIn bool) error {
	token, expiresAt, err := a.service.CreateSession(userID, staySignedIn)
	if err != nil {
		return err
	}
	// The old session goes only after the new one exists.
	if err := a.service.DeleteSession(sessionToken(r)); err != nil {
		return err
	}
	setSessionCookie(w, token, expiresAt, a.cookieSecure)
	return nil
}

func (a *authAPI) logout(w http.ResponseWriter, r *http.Request) {
	// DeleteSession accepts a missing or unknown token.
	if err := a.service.DeleteSession(sessionToken(r)); err != nil {
		a.writeError(w, err)
		return
	}
	clearSessionCookie(w, a.cookieSecure)
	w.WriteHeader(http.StatusNoContent)
}
