package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// contentAPI serves posts, notes, photos and their replies.
type contentAPI struct {
	*api
	service *service.Service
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

func newContentResponse(item service.ContentItem) contentResponse {
	c := item.Content
	var author *contentAuthor
	if c.Status == models.ContentStatusVisible {
		author = &contentAuthor{ID: c.AuthorID, DisplayName: item.AuthorName}
	}
	return contentResponse{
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
	}
}

func newContentList(items []service.ContentItem) []contentResponse {
	list := make([]contentResponse, 0, len(items))
	for _, item := range items {
		list = append(list, newContentResponse(item))
	}
	return list
}

func newContentsResponse(items []service.ContentItem, total int) contentsResponse {
	return contentsResponse{Items: newContentList(items), Total: total}
}

// visibleContent returns the visible content item in the path, as the current
// visitor sees it. Otherwise it answers the request and returns false.
func (c *contentAPI) visibleContent(w http.ResponseWriter, r *http.Request) (service.ContentItem, bool) {
	id, ok := userPathID(r)
	if !ok {
		c.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
		return service.ContentItem{}, false
	}
	viewer, _ := currentUser(r.Context())
	item, err := c.service.Content(id, viewer.ID)
	if err != nil {
		c.writeError(w, err)
		return service.ContentItem{}, false
	}
	return item, true
}

// writeContent sends one content item as the current visitor sees it.
func (c *contentAPI) writeContent(w http.ResponseWriter, r *http.Request, status int, id uint) {
	viewer, _ := currentUser(r.Context())
	item, err := c.service.Content(id, viewer.ID)
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, status, newContentResponse(item))
}

func (c *contentAPI) list(w http.ResponseWriter, r *http.Request) {
	neighborhood, err := c.service.OpenNeighborhood(r.PathValue("city"), r.PathValue("slug"))
	if err != nil {
		c.writeError(w, err)
		return
	}
	query := r.URL.Query()
	limit, offset := parsePage(query)
	viewer, _ := currentUser(r.Context())
	items, total, err := c.service.ListContent(neighborhood.ID, viewer.ID, service.ContentQuery{
		Kind:   query.Get("kind"),
		Sort:   query.Get("sort"),
		Search: query.Get("query"),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, http.StatusOK, newContentsResponse(items, total))
}

type createContentRequest struct {
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	URL       string `json:"url"`
	OptionIDs []uint `json:"option_ids"`
}

func (c *contentAPI) create(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	neighborhood, err := c.service.OpenNeighborhood(r.PathValue("city"), r.PathValue("slug"))
	if err != nil {
		c.writeError(w, err)
		return
	}
	var req createContentRequest
	if err := readJSON(w, r, &req); err != nil {
		c.writeError(w, err)
		return
	}

	if req.Kind == models.ContentKindNote {
		// A note has no title and no address.
		note, err := c.service.CreateNote(user.ID, neighborhood.ID, req.OptionIDs, req.Body)
		if err != nil {
			c.writeError(w, err)
			return
		}
		c.writeContent(w, r, http.StatusCreated, note.ID)
		return
	}

	content := models.Content{
		Kind:           req.Kind,
		NeighborhoodID: neighborhood.ID,
		Title:          req.Title,
		Body:           req.Body,
	}
	// Only a photo has an address.
	if req.Kind == models.ContentKindPhoto {
		content.URL = req.URL
	}
	if err := c.service.CreateContent(user.ID, &content); err != nil {
		c.writeError(w, err)
		return
	}
	c.writeContent(w, r, http.StatusCreated, content.ID)
}

// get sends one post. A comment has no page of its own.
func (c *contentAPI) get(w http.ResponseWriter, r *http.Request) {
	item, ok := c.visibleContent(w, r)
	if !ok {
		return
	}
	if item.Content.Kind == models.ContentKindComment {
		c.writeError(w, service.ErrNotFound)
		return
	}
	c.writeJSON(w, http.StatusOK, newContentResponse(item))
}

func (c *contentAPI) thread(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		c.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
		return
	}
	viewer, _ := currentUser(r.Context())
	replies, err := c.service.Thread(id, viewer.ID)
	if errors.Is(err, service.ErrNotAllowed) {
		// A locked city hides what is in it.
		err = service.ErrNotFound
	}
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, http.StatusOK, newContentList(replies))
}

type replyRequest struct {
	Body string `json:"body"`
}

func (c *contentAPI) reply(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	parent, ok := c.visibleContent(w, r)
	if !ok {
		return
	}
	var req replyRequest
	if err := readJSON(w, r, &req); err != nil {
		c.writeError(w, err)
		return
	}
	comment, err := c.service.Reply(user.ID, parent.Content.ID, req.Body)
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeContent(w, r, http.StatusCreated, comment.ID)
}

// neighborResponse matches the frontend PostNeighbor type.
type neighborResponse struct {
	ID    uint   `json:"id"`
	Title string `json:"title"`
	Kind  string `json:"kind"`
}

// neighborsResponse matches the frontend PostNeighbors type.
type neighborsResponse struct {
	Previous *neighborResponse `json:"previous"`
	Next     *neighborResponse `json:"next"`
}

func newNeighborResponse(post *models.Content) *neighborResponse {
	if post == nil {
		return nil
	}
	return &neighborResponse{ID: post.ID, Title: post.Title, Kind: post.Kind}
}

func (c *contentAPI) neighbors(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		c.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
		return
	}
	previous, next, err := c.service.Neighbors(id)
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, http.StatusOK, neighborsResponse{
		Previous: newNeighborResponse(previous),
		Next:     newNeighborResponse(next),
	})
}

type editContentRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (c *contentAPI) edit(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	item, ok := c.visibleContent(w, r)
	if !ok {
		return
	}
	var req editContentRequest
	if err := readJSON(w, r, &req); err != nil {
		c.writeError(w, err)
		return
	}
	content := item.Content
	if content.Kind == models.ContentKindNote || content.Kind == models.ContentKindComment {
		req.Title = ""
	}
	// The address of a photo cannot change.
	if err := c.service.Edit(user.ID, content.ID, req.Title, req.Body, content.URL); err != nil {
		c.writeError(w, err)
		return
	}
	c.writeContent(w, r, http.StatusOK, content.ID)
}

func (c *contentAPI) remove(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	item, ok := c.visibleContent(w, r)
	if !ok {
		return
	}
	if err := c.service.Delete(user.ID, item.Content.ID); err != nil {
		c.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type voteRequest struct {
	// A pointer, because a missing value must not clear the vote.
	Value *int `json:"value"`
}

type voteResponse struct {
	Score  int `json:"score"`
	MyVote int `json:"my_vote"`
}

func (c *contentAPI) vote(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	item, ok := c.visibleContent(w, r)
	if !ok {
		return
	}
	var req voteRequest
	if err := readJSON(w, r, &req); err != nil {
		c.writeError(w, err)
		return
	}
	if req.Value == nil {
		c.writeError(w, service.ErrInvalid)
		return
	}
	if err := c.service.Vote(user.ID, item.Content.ID, *req.Value); err != nil {
		c.writeError(w, err)
		return
	}
	item, err := c.service.Content(item.Content.ID, user.ID)
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, http.StatusOK, voteResponse{Score: item.Content.Score, MyVote: item.MyVote})
}
