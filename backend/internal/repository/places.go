package repository

import (
	"strings"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

// ListOpenCityNeighborhoods returns every neighborhood of an open city,
// ordered by name then id. When search is non-empty it is trimmed and matched
// as a case-insensitive substring of name or slug, with %, _ and backslash
// matched literally.
func ListOpenCityNeighborhoods(tx *gorm.DB, search string) ([]models.Neighborhood, error) {
	search = strings.TrimSpace(search)
	var neighborhoods []models.Neighborhood

	query := tx.Model(&models.Neighborhood{}).
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Where("cities.status = ?", "open").
		Order("neighborhoods.name ASC, neighborhoods.id ASC")

	if search != "" {
		like := "%" + escapeLike(search) + "%"
		query = query.Where(
			"neighborhoods.name ILIKE ? ESCAPE '\\' OR neighborhoods.slug ILIKE ? ESCAPE '\\'",
			like, like,
		)
	}

	if err := query.Find(&neighborhoods).Error; err != nil {
		return nil, err
	}
	if neighborhoods == nil {
		neighborhoods = []models.Neighborhood{}
	}
	return neighborhoods, nil
}

// GetOpenNeighborhood returns the open neighborhood with this slug in the open
// city with this slug, or gorm.ErrRecordNotFound.
func GetOpenNeighborhood(tx *gorm.DB, citySlug, slug string) (models.Neighborhood, error) {
	var neighborhood models.Neighborhood
	err := tx.
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Where("cities.slug = ? AND cities.status = ? AND neighborhoods.slug = ? AND neighborhoods.status = ?", citySlug, "open", slug, "open").
		First(&neighborhood).Error
	return neighborhood, err
}

// ScoresForNeighborhoods returns the stored scores for the given ids.
func ScoresForNeighborhoods(tx *gorm.DB, ids []uint) ([]models.NeighborhoodScore, error) {
	var scores []models.NeighborhoodScore
	if len(ids) == 0 {
		return []models.NeighborhoodScore{}, nil
	}
	if err := tx.Where("neighborhood_id IN ?", ids).Find(&scores).Error; err != nil {
		return nil, err
	}
	if scores == nil {
		scores = []models.NeighborhoodScore{}
	}
	return scores, nil
}

// NeighborhoodCountsByCity returns the number of neighborhoods in each city,
// including neighborhoods of locked cities. Cities with none are absent.
func NeighborhoodCountsByCity(tx *gorm.DB) (map[uint]int, error) {
	var rows []struct {
		CityID uint
		Count  int
	}
	if err := tx.Model(&models.Neighborhood{}).
		Select("city_id, count(*) AS count").
		Group("city_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := make(map[uint]int, len(rows))
	for _, row := range rows {
		counts[row.CityID] = row.Count
	}
	return counts, nil
}

// OpenNeighborhoodCountsByCity returns the number of open neighborhoods in each
// open city. Cities with none are absent.
func OpenNeighborhoodCountsByCity(tx *gorm.DB) (map[uint]int, error) {
	var rows []struct {
		CityID uint
		Count  int
	}
	if err := tx.Model(&models.Neighborhood{}).
		Select("neighborhoods.city_id, count(*) AS count").
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Where("cities.status = ? AND neighborhoods.status = ?", "open", "open").
		Group("neighborhoods.city_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := make(map[uint]int, len(rows))
	for _, row := range rows {
		counts[row.CityID] = row.Count
	}
	return counts, nil
}

func escapeLike(term string) string {
	term = strings.ReplaceAll(term, `\`, `\\`)
	term = strings.ReplaceAll(term, `%`, `\%`)
	term = strings.ReplaceAll(term, `_`, `\_`)
	return term
}
