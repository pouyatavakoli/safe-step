package httpapi

import (
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// The handlers in this file change the account of the logged-in user, so
// RequireLogin must run before each of them.

type profileRequest struct {
	// A field that is missing keeps its value.
	DisplayName *string `json:"display_name"`
	Bio         *string `json:"bio"`
}

type changeEmailRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type changePasswordRequest struct {
	Current  string `json:"current"`
	Password string `json:"password"`
}

type deleteAccountRequest struct {
	Password string `json:"password"`
}

func (a *authAPI) updateProfile(w http.ResponseWriter, r *http.Request) {
	var req profileRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	user, err := a.service.UpdateProfile(user.ID, req.DisplayName, req.Bio, nil)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeMe(w, r, user)
}

func (a *authAPI) changeEmail(w http.ResponseWriter, r *http.Request) {
	var req changeEmailRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.ChangeEmail(user.ID, req.Email, req.Password); err != nil {
		a.writeError(w, err)
		return
	}
	// Like after registration, a mail failure must not undo the change.
	a.sendVerificationLink(r.Context(), req.Email)
	w.WriteHeader(http.StatusNoContent)
}

func (a *authAPI) changePassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.ChangePassword(user.ID, req.Current, req.Password, sessionToken(r)); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *authAPI) endOtherSessions(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	if err := a.service.DeleteOtherSessions(user.ID, sessionToken(r)); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *authAPI) deleteAccount(w http.ResponseWriter, r *http.Request) {
	var req deleteAccountRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.DeleteAccount(user.ID, req.Password); err != nil {
		a.writeError(w, err)
		return
	}
	clearSessionCookie(w, a.cookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

type linkCityRequest struct {
	Relationship string `json:"relationship"`
}

// ratedPlaceResponse matches the frontend RatedPlace type.
type ratedPlaceResponse struct {
	CitySlug         string      `json:"city_slug"`
	NeighborhoodSlug string      `json:"neighborhood_slug"`
	Rating           *ratingBody `json:"rating"`
	Open             bool        `json:"open"`
}

func (a *authAPI) linkCity(w http.ResponseWriter, r *http.Request) {
	cityID, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	var req linkCityRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	if _, err := a.service.SetCityRelationship(user.ID, cityID, req.Relationship); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *authAPI) unlinkCity(w http.ResponseWriter, r *http.Request) {
	cityID, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.RemoveCityRelationship(user.ID, cityID); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *authAPI) myRatings(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	ratings, err := a.service.RatingsByUser(user.ID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	places := make([]ratedPlaceResponse, 0, len(ratings))
	for _, rating := range ratings {
		places = append(places, ratedPlaceResponse{
			CitySlug:         rating.CitySlug,
			NeighborhoodSlug: rating.NeighborhoodSlug,
			Rating:           newRatingBody(rating.Rating),
			Open:             rating.Open,
		})
	}
	a.writeJSON(w, http.StatusOK, places)
}

type applicationRequest struct {
	Message string `json:"message"`
}

func (a *authAPI) apply(w http.ResponseWriter, r *http.Request) {
	var req applicationRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.Apply(user.ID, req.Message); err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, struct{}{})
}
