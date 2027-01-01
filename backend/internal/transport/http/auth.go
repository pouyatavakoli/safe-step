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

type banResponse struct {
	ID       uint       `json:"id"`
	Reason   string     `json:"reason"`
	StartsAt time.Time  `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
}

// newBanResponse returns nil without a ban.
func newBanResponse(ban *models.Ban) *banResponse {
	if ban == nil {
		return nil
	}
	return &banResponse{ID: ban.ID, Reason: ban.Reason, StartsAt: ban.StartsAt, EndsAt: ban.EndsAt}
}

type userCityResponse struct {
	CityID       uint   `json:"city_id"`
	Relationship string `json:"relationship"`
}

// meResponse matches the frontend Me type.
type meResponse struct {
	publicUserResponse
	Email        string                    `json:"email"`
	IsVerified   bool                      `json:"is_verified"`
	Role         service.Role              `json:"role"`
	Permissions  []service.PermissionGrant `json:"permissions"`
	TrustScore   float64                   `json:"trust_score"`
	Ban          *banResponse              `json:"ban"`
	Cities       []userCityResponse        `json:"cities"`
	Application  *string                   `json:"application"`
	KarmaToApply int                       `json:"karma_to_apply"`
	UnreadCount  int                       `json:"unread_count"`
}

// me sends the logged-in user. RequireLogin or RequireAdmin must run first.
func (a *authAPI) me(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	a.writeMe(w, r, user)
}

func (a *authAPI) writeMe(w http.ResponseWriter, r *http.Request, user models.User) {
	// RequireAdmin has already loaded the access.
	access, ok := r.Context().Value(accessKey{}).(service.Access)
	if !ok {
		var err error
		if access, err = a.service.Access(user.ID); err != nil {
			a.writeError(w, err)
			return
		}
	}
	account, err := a.service.Account(user)
	if err != nil {
		a.writeError(w, err)
		return
	}
	unreadCount, err := a.service.UnreadCount(user.ID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	cities := make([]userCityResponse, 0, len(account.Cities))
	for _, city := range account.Cities {
		cities = append(cities, userCityResponse{CityID: city.CityID, Relationship: city.Relationship})
	}
	a.writeJSON(w, http.StatusOK, meResponse{
		publicUserResponse: newPublicUserResponse(user, account.ContributionCount),
		Email:              user.Email,
		IsVerified:         user.IsVerified,
		Role:               access.Role,
		Permissions:        access.Permissions,
		TrustScore:         account.TrustScore,
		Ban:                newBanResponse(account.Ban),
		Cities:             cities,
		Application:        account.Application,
		KarmaToApply:       account.KarmaToApply,
		UnreadCount:        unreadCount,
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
