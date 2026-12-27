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

// scoreResponse matches the frontend Score type. Nil pointers encode as null.
type scoreResponse struct {
	Overall     *float64 `json:"overall"`
	Day         *float64 `json:"day"`
	Night       *float64 `json:"night"`
	TheftSafety *float64 `json:"theft_safety"`
	SoloComfort *float64 `json:"solo_comfort"`
	Confidence  float64  `json:"confidence"`
	RatingCount int      `json:"rating_count"`
}

// mapAreaResponse matches the frontend MapArea type.
type mapAreaResponse struct {
	ID     uint           `json:"id"`
	Slug   string         `json:"slug"`
	Status string         `json:"status"`
	Score  *scoreResponse `json:"score"`
}

func newScoreResponse(score *models.NeighborhoodScore) *scoreResponse {
	if score == nil {
		return nil
	}
	return &scoreResponse{
		Overall:     score.Overall,
		Day:         score.Day,
		Night:       score.Night,
		TheftSafety: score.TheftSafety,
		SoloComfort: score.SoloComfort,
		Confidence:  score.Confidence,
		RatingCount: score.RatingCount,
	}
}

func (p *placesAPI) listCities(w http.ResponseWriter, _ *http.Request) {
	cities, err := p.service.ListCities()
	if err != nil {
		p.writeError(w, err)
		return
	}
	areas, err := p.service.MapAreas("")
	if err != nil {
		p.writeError(w, err)
		return
	}

	// MapAreas only covers neighbourhoods of open cities, which are the open ones
	// in this schema. Totals come from all neighbourhood rows, including those of
	// locked cities, so locked cities still report how many areas they have.
	openByCity := make(map[uint]int, len(cities))
	for _, area := range areas {
		openByCity[area.Neighborhood.CityID]++
	}
	var totals []struct {
		CityID uint
		Count  int
	}
	if err := p.service.DB.Model(&models.Neighborhood{}).
		Select("city_id, count(*) AS count").
		Group("city_id").
		Scan(&totals).Error; err != nil {
		p.writeError(w, err)
		return
	}
	totalByCity := make(map[uint]int, len(totals))
	for _, row := range totals {
		totalByCity[row.CityID] = row.Count
	}

	response := make([]cityResponse, 0, len(cities))
	for _, city := range cities {
		response = append(response, cityResponse{
			ID:         city.ID,
			Name:       city.Name,
			Slug:       city.Slug,
			Status:     city.Status,
			OpenCount:  openByCity[city.ID],
			TotalCount: totalByCity[city.ID],
		})
	}
	p.writeJSON(w, http.StatusOK, response)
}

func (p *placesAPI) mapAreas(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	// MapAreas takes a name/slug search rather than a city slug, so resolve the
	// city first and filter its areas by city ID.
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

	areas, err := p.service.MapAreas("")
	if err != nil {
		p.writeError(w, err)
		return
	}

	response := make([]mapAreaResponse, 0)
	for _, area := range areas {
		if area.Neighborhood.CityID != city.ID {
			continue
		}
		response = append(response, mapAreaResponse{
			ID:     area.Neighborhood.ID,
			Slug:   area.Neighborhood.Slug,
			Status: "open",
			Score:  newScoreResponse(area.Score),
		})
	}
	if len(response) == 0 {
		p.writeErrorStatus(w, http.StatusNotFound, "not_found", "not found")
		return
	}
	p.writeJSON(w, http.StatusOK, response)
}
