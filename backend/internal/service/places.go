package service

import (
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

// MapArea is a neighborhood together with its stored score, if any.
type MapArea struct {
	Neighborhood models.Neighborhood
	Score        *models.NeighborhoodScore
}

const (
	maxNameLen   = 100
	maxSlugLen   = 100
	statusOpen   = "open"
	statusLocked = "locked"
)

// slugRe validates city and neighborhood slugs.
var slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// SaveCity creates or updates one city inside a single transaction.
// Creating with ID 0 inserts; updating loads the existing row and returns an
// ErrNotFound when it is missing. Requires the cities.manage permission.
func (s *Service) SaveCity(actorID uint, city *models.City) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		return s.saveCity(tx, actorID, city)
	})
}

// saveCity is the transaction-scoped body of SaveCity, so callers that combine
// a city save with other writes (such as a status change and its log entry) can
// share one transaction. It still enforces cities.manage itself.
func (s *Service) saveCity(tx *gorm.DB, actorID uint, city *models.City) error {
	if err := s.can(tx, actorID, PermCitiesManage, nil); err != nil {
		return err
	}

	name := strings.TrimSpace(city.Name)
	slug := strings.TrimSpace(city.Slug)
	if name == "" || !validText(name) || utf8.RuneCountInString(name) > maxNameLen {
		return ErrInvalid
	}
	if slug == "" || utf8.RuneCountInString(slug) > maxSlugLen || !slugRe.MatchString(slug) {
		return ErrInvalid
	}
	if err := validateCenter(city.CenterLat, city.CenterLng); err != nil {
		return err
	}

	if city.ID == 0 {
		status := city.Status
		if status == "" {
			status = statusLocked
		}
		if status != statusOpen && status != statusLocked {
			return ErrInvalid
		}
		city.Name, city.Slug, city.Status = name, slug, status
		if err := tx.Create(city).Error; err != nil {
			return mapDBError(err)
		}
		// Reload so CreatedAt reflects the value persisted by the database
		// (timestamptz stores microseconds, Go's clock has nanoseconds).
		if err := tx.First(city, city.ID).Error; err != nil {
			return mapDBError(err)
		}
		return nil
	}

	status := city.Status
	if status != statusOpen && status != statusLocked {
		return ErrInvalid
	}

	var existing models.City
	if err := tx.First(&existing, city.ID).Error; err != nil {
		return mapDBError(err)
	}
	existing.Name = name
	existing.Slug = slug
	existing.Status = status
	existing.CenterLat = city.CenterLat
	existing.CenterLng = city.CenterLng
	if err := tx.Save(&existing).Error; err != nil {
		return mapDBError(err)
	}
	*city = existing
	return nil
}

// ListCities returns every city, locked ones included, ordered by name then id.
func (s *Service) ListCities() ([]models.City, error) {
	var cities []models.City
	if err := s.DB.Order("name ASC, id ASC").Find(&cities).Error; err != nil {
		return nil, mapDBError(err)
	}
	if cities == nil {
		cities = []models.City{}
	}
	return cities, nil
}

// SaveNeighborhood creates or updates one neighborhood inside a single
// transaction. Boundary is validated as GeoJSON Polygon/MultiPolygon or
// stored as SQL NULL when empty or JSON null.
func (s *Service) SaveNeighborhood(actorID uint, neighborhood *models.Neighborhood) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		name := strings.TrimSpace(neighborhood.Name)
		slug := strings.TrimSpace(neighborhood.Slug)
		if name == "" || utf8.RuneCountInString(name) > maxNameLen {
			return ErrInvalid
		}
		if slug == "" || utf8.RuneCountInString(slug) > maxSlugLen || !slugRe.MatchString(slug) {
			return ErrInvalid
		}

		boundary, err := normalizeBoundary(neighborhood.Boundary)
		if err != nil {
			return err
		}
		neighborhood.Boundary = boundary

		if neighborhood.ID == 0 {
			cityID := neighborhood.CityID
			if cityID == 0 {
				return ErrInvalid
			}
			var city models.City
			if err := tx.First(&city, cityID).Error; err != nil {
				return mapDBError(err)
			}
			if err := s.can(tx, actorID, PermNeighborhoodsManage, &cityID); err != nil {
				return err
			}
			if city.Status != statusOpen {
				return ErrNotAllowed
			}
			neighborhood.Name, neighborhood.Slug = name, slug
			neighborhood.CityID = cityID
			if err := tx.Create(neighborhood).Error; err != nil {
				return mapDBError(err)
			}
			return nil
		}

		var existing models.Neighborhood
		if err := tx.First(&existing, neighborhood.ID).Error; err != nil {
			return mapDBError(err)
		}
		if neighborhood.CityID != 0 && neighborhood.CityID != existing.CityID {
			return ErrInvalid
		}
		cityID := existing.CityID
		var city models.City
		if err := tx.First(&city, cityID).Error; err != nil {
			return mapDBError(err)
		}
		if err := s.can(tx, actorID, PermNeighborhoodsManage, &cityID); err != nil {
			return err
		}
		if city.Status != statusOpen {
			return ErrNotAllowed
		}

		existing.Name = name
		existing.Slug = slug
		existing.Description = neighborhood.Description
		existing.Boundary = boundary
		if err := tx.Save(&existing).Error; err != nil {
			return mapDBError(err)
		}
		*neighborhood = existing
		return nil
	})
}

// DeleteNeighborhood removes one neighborhood and its stored score inside a
// single transaction, unless the neighborhood has ratings or contents.
func (s *Service) DeleteNeighborhood(actorID, neighborhoodID uint) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var neighborhood models.Neighborhood
		if err := tx.First(&neighborhood, neighborhoodID).Error; err != nil {
			return mapDBError(err)
		}

		var city models.City
		if err := tx.First(&city, neighborhood.CityID).Error; err != nil {
			return mapDBError(err)
		}

		if err := s.can(tx, actorID, PermNeighborhoodsManage, &neighborhood.CityID); err != nil {
			return err
		}
		if city.Status != statusOpen {
			return ErrNotAllowed
		}

		var ratingsCount int64
		if err := tx.Model(&models.Rating{}).
			Where("neighborhood_id = ?", neighborhoodID).Count(&ratingsCount).Error; err != nil {
			return mapDBError(err)
		}
		if ratingsCount > 0 {
			return ErrConflict
		}
		var contentsCount int64
		if err := tx.Model(&models.Content{}).
			Where("neighborhood_id = ?", neighborhoodID).Count(&contentsCount).Error; err != nil {
			return mapDBError(err)
		}
		if contentsCount > 0 {
			return ErrConflict
		}

		if err := tx.Where("neighborhood_id = ?", neighborhoodID).
			Delete(&models.NeighborhoodScore{}).Error; err != nil {
			return mapDBError(err)
		}
		if err := tx.Delete(&neighborhood).Error; err != nil {
			return mapDBError(err)
		}
		return nil
	})
}

// OpenNeighborhood finds a neighborhood by its slug and the slug of its city.
// It returns ErrNotFound when either is unknown, the city is locked, or the
// neighborhood itself is locked.
func (s *Service) OpenNeighborhood(citySlug, slug string) (models.Neighborhood, error) {
	// PostgreSQL refuses such text, and no slug contains it.
	if !validText(citySlug) || !validText(slug) {
		return models.Neighborhood{}, ErrNotFound
	}
	neighborhood, err := repository.GetOpenNeighborhood(s.DB, citySlug, slug)
	if err != nil {
		return models.Neighborhood{}, mapDBError(err)
	}
	return neighborhood, nil
}

// MapAreas returns neighborhoods of open cities with their stored score when
// present, ordered by name then id. A trimmed, non-empty search filters by
// case-insensitive substring of name or slug.
func (s *Service) MapAreas(search string) ([]MapArea, error) {
	neighborhoods, err := repository.ListOpenCityNeighborhoods(s.DB, search)
	if err != nil {
		return nil, mapDBError(err)
	}

	ids := make([]uint, 0, len(neighborhoods))
	for _, n := range neighborhoods {
		ids = append(ids, n.ID)
	}
	scores, err := repository.ScoresForNeighborhoods(s.DB, ids)
	if err != nil {
		return nil, mapDBError(err)
	}
	scoreByID := make(map[uint]*models.NeighborhoodScore, len(scores))
	for i := range scores {
		scoreByID[scores[i].NeighborhoodID] = &scores[i]
	}

	areas := make([]MapArea, 0, len(neighborhoods))
	for _, n := range neighborhoods {
		areas = append(areas, MapArea{
			Neighborhood: n,
			Score:        scoreByID[n.ID],
		})
	}
	return areas, nil
}

// NeighborhoodCounts returns the number of neighborhoods per city, including
// neighborhoods of locked cities. Cities without neighborhoods are absent.
func (s *Service) NeighborhoodCounts() (map[uint]int, error) {
	counts, err := repository.NeighborhoodCountsByCity(s.DB)
	if err != nil {
		return nil, mapDBError(err)
	}
	return counts, nil
}

// OpenNeighborhoodCounts returns the number of open neighborhoods per open city.
// Cities without open neighborhoods are absent.
func (s *Service) OpenNeighborhoodCounts() (map[uint]int, error) {
	counts, err := repository.OpenNeighborhoodCountsByCity(s.DB)
	if err != nil {
		return nil, mapDBError(err)
	}
	return counts, nil
}

// AdminNeighborhoods returns every neighborhood of the city with this slug,
// ordered by name then id, with its stored score when present. Requires
// neighborhoods.manage for that city; an unknown city slug has no grant, so it
// fails with ErrNotAllowed.
func (s *Service) AdminNeighborhoods(actorID uint, citySlug string) ([]MapArea, error) {
	if !validText(citySlug) {
		return nil, ErrNotAllowed
	}
	areas := []MapArea{}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var city models.City
		err := tx.Where("slug = ?", citySlug).First(&city).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotAllowed
		}
		if err != nil {
			return mapDBError(err)
		}
		if err := s.can(tx, actorID, PermNeighborhoodsManage, &city.ID); err != nil {
			return err
		}

		neighborhoods := []models.Neighborhood{}
		if err := tx.Where("city_id = ?", city.ID).
			Order("name ASC, id ASC").Find(&neighborhoods).Error; err != nil {
			return mapDBError(err)
		}
		ids := make([]uint, 0, len(neighborhoods))
		for _, n := range neighborhoods {
			ids = append(ids, n.ID)
		}
		scores, err := repository.ScoresForNeighborhoods(tx, ids)
		if err != nil {
			return mapDBError(err)
		}
		scoreByID := make(map[uint]*models.NeighborhoodScore, len(scores))
		for i := range scores {
			scoreByID[scores[i].NeighborhoodID] = &scores[i]
		}
		areas = make([]MapArea, 0, len(neighborhoods))
		for _, n := range neighborhoods {
			areas = append(areas, MapArea{
				Neighborhood: n,
				Score:        scoreByID[n.ID],
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return areas, nil
}

// maxStatusChanges is how many neighborhoods one request can open or lock. It is
// above the size of every city.
const maxStatusChanges = 2000

// SetNeighborhoodsStatus opens or locks neighborhoods of the city with this slug
// in one batch inside a single transaction, and writes one moderation log entry.
// Every distinct ID in ids must belong to that city or nothing changes
// (ErrInvalid). Works in locked cities too, because a city's neighborhoods can be
// prepared before or after opening it. Requires neighborhoods.manage for that city.
func (s *Service) SetNeighborhoodsStatus(actorID uint, citySlug string, ids []uint, status string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if !validText(citySlug) {
			return ErrNotAllowed
		}
		var city models.City
		err := tx.Where("slug = ?", citySlug).First(&city).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotAllowed
		}
		if err != nil {
			return mapDBError(err)
		}
		if err := s.can(tx, actorID, PermNeighborhoodsManage, &city.ID); err != nil {
			return err
		}

		if status != statusOpen && status != statusLocked {
			return ErrInvalid
		}
		uniqueIDs := make([]uint, 0, len(ids))
		seen := make(map[uint]bool, len(ids))
		for _, id := range ids {
			// An ID that does not fit in a PostgreSQL bigint belongs to no neighborhood.
			if id > math.MaxInt64 {
				return ErrInvalid
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			uniqueIDs = append(uniqueIDs, id)
		}
		if len(uniqueIDs) == 0 || len(uniqueIDs) > maxStatusChanges {
			return ErrInvalid
		}

		neighborhoods := []models.Neighborhood{}
		if err := tx.Where("city_id = ? AND id IN ?", city.ID, uniqueIDs).
			Order("id ASC").Find(&neighborhoods).Error; err != nil {
			return mapDBError(err)
		}
		if len(neighborhoods) != len(uniqueIDs) {
			return ErrInvalid
		}

		if err := tx.Model(&models.Neighborhood{}).
			Where("city_id = ? AND id IN ?", city.ID, uniqueIDs).
			Update("status", status).Error; err != nil {
			return mapDBError(err)
		}

		action := "neighborhood_locked"
		if status == statusOpen {
			action = "neighborhood_opened"
		}
		entry := models.ModerationAction{
			ActorID:   actorID,
			Action:    action,
			CityID:    &city.ID,
			Reason:    strconv.Itoa(len(neighborhoods)),
			CreatedAt: s.Now(),
		}
		if len(neighborhoods) == 1 {
			entry.NeighborhoodID = &neighborhoods[0].ID
			entry.Reason = neighborhoods[0].Name
		}
		return s.logAction(tx, entry)
	})
}

// SetCityStatus opens or locks one city and logs the action in one transaction.
// A city without neighborhoods cannot be opened (ErrConflict). Requires
// cities.manage.
func (s *Service) SetCityStatus(actorID uint, cityID uint, status string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermCitiesManage, nil); err != nil {
			return err
		}
		if cityID == 0 {
			return ErrNotFound
		}
		var city models.City
		if err := tx.First(&city, cityID).Error; err != nil {
			return mapDBError(err)
		}
		if status != statusOpen && status != statusLocked {
			return ErrInvalid
		}
		if status == statusOpen {
			var count int64
			if err := tx.Model(&models.Neighborhood{}).
				Where("city_id = ?", city.ID).Count(&count).Error; err != nil {
				return mapDBError(err)
			}
			if count == 0 {
				return ErrConflict
			}
		}

		updated := city
		updated.Status = status
		if err := s.saveCity(tx, actorID, &updated); err != nil {
			return err
		}
		action := "city_locked"
		if status == statusOpen {
			action = "city_opened"
		}
		return s.logAction(tx, models.ModerationAction{
			ActorID:   actorID,
			Action:    action,
			CityID:    &city.ID,
			Reason:    city.Name,
			CreatedAt: s.Now(),
		})
	})
}

// normalizeBoundary returns nil (SQL NULL) for empty or JSON null input, and
// validates GeoJSON Polygon/MultiPolygon boundaries otherwise.
func normalizeBoundary(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if strings.TrimSpace(string(raw)) == "null" {
		return nil, nil
	}
	if err := validateGeoJSON(raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func validateGeoJSON(raw json.RawMessage) error {
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return ErrInvalid
	}
	geom, ok := decoded.(map[string]any)
	if !ok {
		return ErrInvalid
	}
	kind, _ := geom["type"].(string)
	coordinates, ok := geom["coordinates"]
	if !ok || coordinates == nil {
		return ErrInvalid
	}
	var valid bool
	switch kind {
	case "Polygon":
		valid = validatePolygon(coordinates)
	case "MultiPolygon":
		valid = validateMultiPolygon(coordinates)
	}
	if !valid {
		return ErrInvalid
	}
	return nil
}

func validatePolygon(coordinates any) bool {
	rings, ok := coordinates.([]any)
	if !ok || len(rings) < 1 {
		return false
	}
	for _, ring := range rings {
		if !validateRing(ring) {
			return false
		}
	}
	return true
}

func validateMultiPolygon(coordinates any) bool {
	polygons, ok := coordinates.([]any)
	if !ok || len(polygons) < 1 {
		return false
	}
	for _, polygon := range polygons {
		if !validatePolygon(polygon) {
			return false
		}
	}
	return true
}

func validateRing(ring any) bool {
	positions, ok := ring.([]any)
	if !ok || len(positions) < 4 {
		return false
	}
	for _, position := range positions {
		if !validatePosition(position) {
			return false
		}
	}
	first := positions[0].([]any)
	last := positions[len(positions)-1].([]any)
	if len(first) != len(last) {
		return false
	}
	for i := range first {
		if first[i] != last[i] {
			return false
		}
	}
	return true
}

func validatePosition(position any) bool {
	ordinates, ok := position.([]any)
	if !ok || len(ordinates) < 2 || len(ordinates) > 3 {
		return false
	}
	for i := 0; i < 2; i++ {
		value, ok := ordinates[i].(float64)
		if !ok || !isFinite(value) {
			return false
		}
	}
	lng := ordinates[0].(float64)
	lat := ordinates[1].(float64)
	if lng < -180 || lng > 180 || lat < -90 || lat > 90 {
		return false
	}
	if len(ordinates) == 3 {
		if altitude, ok := ordinates[2].(float64); !ok || !isFinite(altitude) {
			return false
		}
	}
	return true
}

func isFinite(value float64) bool {
	return !math.IsInf(value, 0) && !math.IsNaN(value)
}

// validateCenter rejects latitude outside -90..90 or longitude outside
// -180..180, and NaN/Inf values. Nil pointers are allowed.
func validateCenter(lat, lng *float64) error {
	if lat != nil {
		if math.IsNaN(*lat) || math.IsInf(*lat, 0) || *lat < -90 || *lat > 90 {
			return ErrInvalid
		}
	}
	if lng != nil {
		if math.IsNaN(*lng) || math.IsInf(*lng, 0) || *lng < -180 || *lng > 180 {
			return ErrInvalid
		}
	}
	return nil
}
