package httpapi

import (
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// placesAPI serves the public city and map endpoints.
type placesAPI struct {
	*api
	service *service.Service
}

// cityResponse matches the frontend City type.
type cityResponse struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	Status     string `json:"status"`
	OpenCount  int    `json:"open_count"`
	TotalCount int    `json:"total_count"`
}

// aspectScoreResponse matches the frontend AspectScore type.
type aspectScoreResponse struct {
	AspectID    uint    `json:"aspect_id"`
	Key         string  `json:"key"`
	Label       string  `json:"label"`
	Score       float64 `json:"score"`
	ReviewCount int     `json:"review_count"`
	Enough      bool    `json:"enough"`
}

// scoreResponse matches the frontend Score type.
type scoreResponse struct {
	Overall     float64               `json:"overall"`
	Enough      bool                  `json:"enough"`
	Confidence  float64               `json:"confidence"`
	ReviewCount int                   `json:"review_count"`
	Aspects     []aspectScoreResponse `json:"aspects"`
}

// mapAreaResponse matches the frontend MapArea type.
type mapAreaResponse struct {
	ID     uint           `json:"id"`
	Slug   string         `json:"slug"`
	Name   string         `json:"name"`
	Status string         `json:"status"`
	Score  *scoreResponse `json:"score"`
}

// newScoreResponse returns nil, which encodes as null, while no review rates
// anything there.
func newScoreResponse(score *service.Score) *scoreResponse {
	if score == nil || score.Overall == nil {
		return nil
	}
	response := &scoreResponse{
		Overall:     *score.Overall,
		Enough:      score.Enough,
		Confidence:  score.Confidence,
		ReviewCount: score.ReviewCount,
		Aspects:     make([]aspectScoreResponse, 0, len(score.Aspects)),
	}
	for _, aspect := range score.Aspects {
		response.Aspects = append(response.Aspects, aspectScoreResponse{
			AspectID:    aspect.AspectID,
			Key:         aspect.Key,
			Label:       aspect.Label,
			Score:       aspect.Score,
			ReviewCount: aspect.ReviewCount,
			Enough:      aspect.Enough,
		})
	}
	return response
}

func (p *placesAPI) listCities(w http.ResponseWriter, _ *http.Request) {
	cities, err := p.service.ListCities()
	if err != nil {
		p.writeError(w, err)
		return
	}
	totalByCity, err := p.service.NeighborhoodCounts()
	if err != nil {
		p.writeError(w, err)
		return
	}
	openByCity, err := p.service.OpenNeighborhoodCounts()
	if err != nil {
		p.writeError(w, err)
		return
	}

	response := make([]cityResponse, 0, len(cities))
	for _, city := range cities {
		// A neighbourhood counts as open only while both it and its city are open.
		openCount := 0
		if city.Status == "open" {
			openCount = openByCity[city.ID]
		}
		response = append(response, cityResponse{
			ID:         city.ID,
			Name:       city.Name,
			Slug:       city.Slug,
			Status:     city.Status,
			OpenCount:  openCount,
			TotalCount: totalByCity[city.ID],
		})
	}
	p.writeJSON(w, http.StatusOK, response)
}

func (p *placesAPI) mapAreas(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	cities, err := p.service.ListCities()
	if err != nil {
		p.writeError(w, err)
		return
	}
	var city *models.City
	for i := range cities {
		if cities[i].Slug == slug && cities[i].Status == "open" {
			city = &cities[i]
			break
		}
	}
	if city == nil {
		p.writeErrorStatus(w, http.StatusNotFound, "not_found", "not found")
		return
	}

	areas, err := p.service.CityMap(city.ID)
	if err != nil {
		p.writeError(w, err)
		return
	}

	response := make([]mapAreaResponse, 0)
	for _, area := range areas {
		var score *scoreResponse
		if area.Neighborhood.Status == "open" {
			score = newScoreResponse(area.Score)
		}
		response = append(response, mapAreaResponse{
			ID:     area.Neighborhood.ID,
			Slug:   area.Neighborhood.Slug,
			Name:   area.Neighborhood.Name,
			Status: area.Neighborhood.Status,
			Score:  score,
		})
	}
	if len(response) == 0 {
		p.writeErrorStatus(w, http.StatusNotFound, "not_found", "not found")
		return
	}
	p.writeJSON(w, http.StatusOK, response)
}

// neighborhoodResponse matches the frontend NeighborhoodDetail type.
type neighborhoodResponse struct {
	mapAreaResponse
	CitySlug string `json:"city_slug"`
}

func (p *placesAPI) neighborhood(w http.ResponseWriter, r *http.Request) {
	neighborhood, err := p.service.OpenNeighborhood(r.PathValue("city"), r.PathValue("slug"))
	if err != nil {
		p.writeError(w, err)
		return
	}
	detail, err := p.service.NeighborhoodDetail(neighborhood.ID)
	if err != nil {
		p.writeError(w, err)
		return
	}
	p.writeJSON(w, http.StatusOK, neighborhoodResponse{
		mapAreaResponse: mapAreaResponse{
			ID:     detail.Neighborhood.ID,
			Slug:   detail.Neighborhood.Slug,
			Name:   detail.Neighborhood.Name,
			Status: "open",
			Score:  newScoreResponse(detail.Score),
		},
		CitySlug: r.PathValue("city"),
	})
}
