package httpapi

import (
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// aspectsAPI serves the aspects that a review can rate.
type aspectsAPI struct {
	*api
	service *service.Service
}

// aspectResponse matches the frontend Aspect type.
type aspectResponse struct {
	ID        uint   `json:"id"`
	Key       string `json:"key"`
	Label     string `json:"label"`
	IsActive  bool   `json:"is_active"`
	SortOrder int    `json:"sort_order"`
}

func newAspectsResponse(aspects []models.Aspect) []aspectResponse {
	list := make([]aspectResponse, 0, len(aspects))
	for _, aspect := range aspects {
		list = append(list, aspectResponse(aspect))
	}
	return list
}

func (a *aspectsAPI) list(w http.ResponseWriter, _ *http.Request) {
	aspects, err := a.service.Aspects()
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, newAspectsResponse(aspects))
}
