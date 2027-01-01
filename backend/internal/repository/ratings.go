package repository

import (
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func LockNeighborhoodForScore(tx *gorm.DB, neighborhoodID uint) error {
	var neighborhood models.Neighborhood

	return tx.Clauses(clause.Locking{
		Strength: "NO KEY UPDATE",
	}).
		Select("id").
		Where("id = ?", neighborhoodID).
		First(&neighborhood).Error
}

func UpsertRating(tx *gorm.DB, rating *models.Rating) error {
	return tx.Omit(clause.Associations).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "user_id"},
			{Name: "neighborhood_id"},
		},
		DoUpdates: clause.AssignmentColumns([]string{
			"overall",
			"day_safety",
			"night_safety",
			"theft_risk",
			"solo_comfort",
			"familiarity",
			"updated_at",
		}),
	}).Create(rating).Error
}

func DeleteRating(tx *gorm.DB, userID, neighborhoodID uint) (int64, error) {
	result := tx.Where(
		"user_id = ? AND neighborhood_id = ?",
		userID,
		neighborhoodID,
	).Delete(&models.Rating{})

	return result.RowsAffected, result.Error
}

// GetRating returns the rating of one user, or gorm.ErrRecordNotFound.
func GetRating(tx *gorm.DB, userID, neighborhoodID uint) (models.Rating, error) {
	var rating models.Rating
	err := tx.Where("user_id = ? AND neighborhood_id = ?", userID, neighborhoodID).
		First(&rating).Error
	return rating, err
}

// UserRating is a rating together with the place it is about.
type UserRating struct {
	models.Rating
	CitySlug         string
	NeighborhoodSlug string
	// Open is false while the city or the neighborhood is locked.
	Open bool
}

// ListRatingsByUser returns every rating of a user, in locked cities and locked neighborhoods too.
func ListRatingsByUser(db *gorm.DB, userID uint) ([]UserRating, error) {
	ratings := []UserRating{}

	err := db.Table("ratings").
		Select("ratings.*, cities.slug AS city_slug, neighborhoods.slug AS neighborhood_slug, (cities.status = 'open' AND neighborhoods.status = 'open') AS open").
		Joins("JOIN neighborhoods ON neighborhoods.id = ratings.neighborhood_id").
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Where("ratings.user_id = ?", userID).
		Order("ratings.neighborhood_id ASC").
		Scan(&ratings).Error

	return ratings, err
}

func ListRatingsByNeighborhood(
	tx *gorm.DB,
	neighborhoodID uint,
) ([]models.Rating, error) {
	var ratings []models.Rating

	err := tx.Where("neighborhood_id = ?", neighborhoodID).
		Order("user_id ASC").
		Find(&ratings).Error

	return ratings, err
}

func UpsertNeighborhoodScore(
	tx *gorm.DB,
	score *models.NeighborhoodScore,
) error {
	return tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "neighborhood_id"},
		},
		DoUpdates: clause.AssignmentColumns([]string{
			"overall",
			"day",
			"night",
			"theft_safety",
			"solo_comfort",
			"confidence",
			"rating_count",
			"computed_at",
		}),
	}).Create(score).Error
}

func ListEligibleRatingsByNeighborhood(
	tx *gorm.DB,
	neighborhoodID uint,
	now time.Time,
) ([]models.Rating, error) {
	var ratings []models.Rating

	err := tx.
		Where("neighborhood_id = ?", neighborhoodID).
		Where(`
			NOT EXISTS (
				SELECT 1
				FROM bans
				WHERE bans.user_id = ratings.user_id
				  AND bans.lifted_at IS NULL
				  AND (bans.ends_at IS NULL OR bans.ends_at > ?)
			)
		`, now).
		Preload("User").
		Order("user_id ASC").
		Find(&ratings).Error

	return ratings, err
}

// TrustContent is how many visible and removed contributions a user has.
type TrustContent struct {
	Contributions int
	Removed       int
}

// CountTrustContent counts the contributions of these users in one query. A
// user without any is not in the map.
func CountTrustContent(tx *gorm.DB, userIDs []uint) (map[uint]TrustContent, error) {
	counts := make(map[uint]TrustContent, len(userIDs))
	if len(userIDs) == 0 {
		return counts, nil
	}

	var rows []struct {
		AuthorID uint
		TrustContent
	}
	err := tx.Model(&models.Content{}).
		Select(`author_id,
			COUNT(*) FILTER (WHERE status = 'visible') AS contributions,
			COUNT(*) FILTER (WHERE status = 'removed') AS removed`).
		Where("author_id IN ?", userIDs).
		Group("author_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		counts[row.AuthorID] = row.TrustContent
	}
	return counts, nil
}

func UpdateUserTrustScore(
	tx *gorm.DB,
	userID uint,
	trust float64,
) error {
	result := tx.Model(&models.User{}).
		Where("id = ?", userID).
		UpdateColumn("trust_score", trust)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func ListRatedNeighborhoodIDsByUser(
	tx *gorm.DB,
	userID uint,
) ([]uint, error) {
	var ids []uint

	err := tx.Model(&models.Rating{}).
		Where("user_id = ?", userID).
		Order("neighborhood_id ASC").
		Pluck("neighborhood_id", &ids).Error

	return ids, err
}

func LockRatersForScore(tx *gorm.DB, neighborhoodIDs []uint) error {
	if len(neighborhoodIDs) == 0 {
		return nil
	}

	var ids []uint

	return tx.Raw(`
		SELECT id FROM users
		WHERE id IN (
			SELECT user_id FROM ratings
			WHERE neighborhood_id IN ?
		)
		ORDER BY id
		FOR NO KEY UPDATE
	`, neighborhoodIDs).Scan(&ids).Error
}
