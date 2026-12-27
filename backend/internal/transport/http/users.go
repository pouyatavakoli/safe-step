package httpapi

import (
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// usersAPI serves the public user profile endpoints.
type usersAPI struct {
	*api
	service *service.Service
}

// publicUserResponse matches the frontend PublicUser type.
type publicUserResponse struct {
	ID                uint      `json:"id"`
	DisplayName       string    `json:"display_name"`
	Bio               string    `json:"bio"`
	PostKarma         int       `json:"post_karma"`
	CommentKarma      int       `json:"comment_karma"`
	ContributionCount int       `json:"contribution_count"`
	CreatedAt         time.Time `json:"created_at"`
}

func newPublicUserResponse(user models.User, contributions int) publicUserResponse {
	return publicUserResponse{
		ID:                user.ID,
		DisplayName:       user.DisplayName,
		Bio:               user.Bio,
		PostKarma:         user.PostKarma,
		CommentKarma:      user.CommentKarma,
		ContributionCount: contributions,
		CreatedAt:         user.CreatedAt,
	}
}

// userPathID reads the ID in the path. It takes 63 bits, because a PostgreSQL
// bigint holds no more and a larger value would end as a 500.
func userPathID(r *http.Request) (uint, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 63)
	if err != nil {
		return 0, false
	}
	return uint(id), true
}

func parsePage(query url.Values) (limit, offset int) {
	limit = 20
	if raw := query.Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	if raw := query.Get("offset"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			offset = n
		}
	}
	return limit, offset
}

func (u *usersAPI) profile(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		u.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
		return
	}
	user, err := u.service.Profile(id)
	if err != nil {
		u.writeError(w, err)
		return
	}
	count, err := u.service.ContributionCount(user.ID)
	if err != nil {
		u.writeError(w, err)
		return
	}
	u.writeJSON(w, http.StatusOK, newPublicUserResponse(user, count))
}

func (u *usersAPI) contents(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		u.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
		return
	}
	kind := r.URL.Query().Get("kind")
	if kind == "" {
		kind = "posts"
	}
	limit, offset := parsePage(r.URL.Query())

	// A guest has ID 0.
	viewer, _ := currentUser(r.Context())
	items, total, err := u.service.ContentByUser(id, viewer.ID, kind, limit, offset)
	if err != nil {
		u.writeError(w, err)
		return
	}

	u.writeJSON(w, http.StatusOK, newContentsResponse(items, total))
}
