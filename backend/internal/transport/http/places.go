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
	Name   string         `json:"name"`
	Status string         `json:"status"`
	Score  *scoreResponse `json:"score"`
}

func newScoreResponse(score *models.NeighborhoodScore) *scoreResponse {
	// Scoring leaves all value pointers nil below min_ratings; the API sends
	// null for the whole score in that case.
	if score == nil || score.Overall == nil {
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

// ratingBody matches the frontend Rating type, in requests and in responses.
// A missing field stays 0, which the service refuses.
type ratingBody struct {
	Overall     int `json:"overall"`
	DaySafety   int `json:"day_safety"`
	NightSafety int `json:"night_safety"`
	TheftRisk   int `json:"theft_risk"`
	SoloComfort int `json:"solo_comfort"`
	Familiarity int `json:"familiarity"`
}

func newRatingBody(rating models.Rating) *ratingBody {
	return &ratingBody{
		Overall:     rating.Overall,
		DaySafety:   rating.DaySafety,
		NightSafety: rating.NightSafety,
		TheftRisk:   rating.TheftRisk,
		SoloComfort: rating.SoloComfort,
		Familiarity: rating.Familiarity,
	}
}

// safetyLineResponse matches the frontend SafetyLine type.
type safetyLineResponse struct {
	OptionIDs  []uint `json:"option_ids"`
	Supporters int    `json:"supporters"`
	Opposers   int    `json:"opposers"`
	Confirmed  bool   `json:"confirmed"`
}

// neighborhoodResponse matches the frontend NeighborhoodDetail type.
type neighborhoodResponse struct {
	mapAreaResponse
	CitySlug string               `json:"city_slug"`
	Safety   []safetyLineResponse `json:"safety"`
	MyRating *ratingBody          `json:"my_rating"`
}

// openNeighborhood returns the neighbourhood in the path. Otherwise it answers
// the request and returns false.
func (p *placesAPI) openNeighborhood(w http.ResponseWriter, r *http.Request) (models.Neighborhood, bool) {
	neighborhood, err := p.service.OpenNeighborhood(r.PathValue("city"), r.PathValue("slug"))
	if err != nil {
		p.writeError(w, err)
		return models.Neighborhood{}, false
	}
	return neighborhood, true
}

func (p *placesAPI) neighborhood(w http.ResponseWriter, r *http.Request) {
	if neighborhood, ok := p.openNeighborhood(w, r); ok {
		p.writeNeighborhood(w, r, neighborhood.ID)
	}
}

// writeNeighborhood sends the detail as the current visitor sees it.
func (p *placesAPI) writeNeighborhood(w http.ResponseWriter, r *http.Request, id uint) {
	detail, err := p.service.NeighborhoodDetail(id)
	if err != nil {
		p.writeError(w, err)
		return
	}
	// A guest has ID 0.
	user, _ := currentUser(r.Context())
	rating, err := p.service.RatingOf(user.ID, id)
	if err != nil {
		p.writeError(w, err)
		return
	}

	response := neighborhoodResponse{
		mapAreaResponse: mapAreaResponse{
			ID:     detail.Neighborhood.ID,
			Slug:   detail.Neighborhood.Slug,
			Name:   detail.Neighborhood.Name,
			Status: "open",
			Score:  newScoreResponse(detail.Score),
		},
		CitySlug: r.PathValue("city"),
		Safety:   make([]safetyLineResponse, 0, len(detail.Safety)),
	}
	for _, line := range detail.Safety {
		response.Safety = append(response.Safety, safetyLineResponse{
			OptionIDs:  line.OptionIDs,
			Supporters: line.Supporters,
			Opposers:   line.Opposers,
			Confirmed:  line.Confirmed,
		})
	}
	if rating != nil {
		response.MyRating = newRatingBody(*rating)
	}
	p.writeJSON(w, http.StatusOK, response)
}

func (p *placesAPI) saveRating(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	neighborhood, ok := p.openNeighborhood(w, r)
	if !ok {
		return
	}
	var body ratingBody
	if err := readJSON(w, r, &body); err != nil {
		p.writeError(w, err)
		return
	}
	if err := p.service.SaveRating(models.Rating{
		UserID:         user.ID,
		NeighborhoodID: neighborhood.ID,
		Overall:        body.Overall,
		DaySafety:      body.DaySafety,
		NightSafety:    body.NightSafety,
		TheftRisk:      body.TheftRisk,
		SoloComfort:    body.SoloComfort,
		Familiarity:    body.Familiarity,
	}); err != nil {
		p.writeError(w, err)
		return
	}
	p.writeNeighborhood(w, r, neighborhood.ID)
}

func (p *placesAPI) deleteRating(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	neighborhood, ok := p.openNeighborhood(w, r)
	if !ok {
		return
	}
	if err := p.service.DeleteRating(user.ID, neighborhood.ID); err != nil {
		p.writeError(w, err)
		return
	}
	p.writeNeighborhood(w, r, neighborhood.ID)
}
