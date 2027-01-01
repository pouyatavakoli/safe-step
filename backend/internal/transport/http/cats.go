package httpapi

import (
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// catsAPI serves the cat map, shop, friends and profile endpoints.
type catsAPI struct {
	*api
	service *service.Service
}

func (c *catsAPI) listShop(w http.ResponseWriter, _ *http.Request) {
	shop, err := c.service.CatShop()
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, http.StatusOK, shop)
}

func (c *catsAPI) listCityCats(w http.ResponseWriter, r *http.Request) {
	cats, err := c.service.CityCats(r.PathValue("city"))
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, http.StatusOK, cats)
}

func (c *catsAPI) listFriends(w http.ResponseWriter, _ *http.Request) {
	friends, err := c.service.CatFriends()
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, http.StatusOK, friends)
}

// updateCatRequest requires every field, so a missing anonymous is detected
// instead of silently defaulting to false.
type updateCatRequest struct {
	Name             *string `json:"name"`
	CitySlug         *string `json:"city_slug"`
	NeighborhoodSlug *string `json:"neighborhood_slug"`
	Activity         *string `json:"activity"`
	Anonymous        *bool   `json:"anonymous"`
}

func (c *catsAPI) updateCat(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	id, ok := userPathID(r)
	if !ok {
		c.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
		return
	}
	var req updateCatRequest
	if err := readJSON(w, r, &req); err != nil {
		c.writeError(w, err)
		return
	}
	if req.Name == nil || req.CitySlug == nil || req.NeighborhoodSlug == nil ||
		req.Activity == nil || req.Anonymous == nil {
		c.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
		return
	}
	myCat, err := c.service.UpdateCat(user.ID, id, service.UpdateCatRequest{
		Name:             *req.Name,
		CitySlug:         *req.CitySlug,
		NeighborhoodSlug: *req.NeighborhoodSlug,
		Activity:         *req.Activity,
		Anonymous:        *req.Anonymous,
	})
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, http.StatusOK, myCat)
}

func (c *catsAPI) myCats(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	cats, err := c.service.MyCats(user.ID)
	if err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, http.StatusOK, cats)
}
