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

type contentAuthor struct {
	ID          uint   `json:"id"`
	DisplayName string `json:"display_name"`
}

// contentResponse matches the frontend Content type.
type contentResponse struct {
	ID               uint           `json:"id"`
	Kind             string         `json:"kind"`
	Author           *contentAuthor `json:"author"`
	CitySlug         string         `json:"city_slug"`
	NeighborhoodSlug string         `json:"neighborhood_slug"`
	ParentID         *uint          `json:"parent_id"`
	RootID           *uint          `json:"root_id"`
	Depth            int            `json:"depth"`
	Title            string         `json:"title"`
	Body             string         `json:"body"`
	URL              string         `json:"url"`
	OptionIDs        []uint         `json:"option_ids"`
	Status           string         `json:"status"`
	Score            int            `json:"score"`
	MyVote           int            `json:"my_vote"`
	ReplyCount       int            `json:"reply_count"`
	EditedAt         *time.Time     `json:"edited_at"`
	CreatedAt        time.Time      `json:"created_at"`
}

type contentsResponse struct {
	Items []contentResponse `json:"items"`
	Total int               `json:"total"`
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
	u.writeJSON(w, http.StatusOK, publicUserResponse{
		ID:                user.ID,
		DisplayName:       user.DisplayName,
		Bio:               user.Bio,
		PostKarma:         user.PostKarma,
		CommentKarma:      user.CommentKarma,
		ContributionCount: count,
		CreatedAt:         user.CreatedAt,
	})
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

	viewerID := uint(0)
	if viewer, ok := currentUser(r.Context()); ok {
		viewerID = viewer.ID
	}
	items, total, err := u.service.ContentByUser(id, viewerID, kind, limit, offset)
	if err != nil {
		u.writeError(w, err)
		return
	}

	response := contentsResponse{
		Items: make([]contentResponse, 0, len(items)),
		Total: total,
	}
	for _, item := range items {
		c := item.Content
		var author *contentAuthor
		if c.Status == models.ContentStatusVisible {
			author = &contentAuthor{ID: c.AuthorID, DisplayName: item.AuthorName}
		}
		response.Items = append(response.Items, contentResponse{
			ID:               c.ID,
			Kind:             c.Kind,
			Author:           author,
			CitySlug:         item.CitySlug,
			NeighborhoodSlug: item.NeighborhoodSlug,
			ParentID:         c.ParentID,
			RootID:           c.RootID,
			Depth:            c.Depth,
			Title:            c.Title,
			Body:             c.Body,
			URL:              c.URL,
			OptionIDs:        item.OptionIDs,
			Status:           c.Status,
			Score:            c.Score,
			MyVote:           item.MyVote,
			ReplyCount:       item.ReplyCount,
			EditedAt:         c.EditedAt,
			CreatedAt:        c.CreatedAt,
		})
	}
	u.writeJSON(w, http.StatusOK, response)
}
