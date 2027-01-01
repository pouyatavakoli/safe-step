package repository

import (
	"encoding/json"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Everything that changes a score takes its locks in this order, so that two
// transactions never wait for each other: the person (LockUserModeration), the
// aspects, the neighborhoods, the contents and then the rows of users. Within
// one of these, the lowest ID comes first. Notifications come after all of them,
// see LockRecipient.

// LockNeighborhoodForScore lets only one transaction at a time change the
// reviews and the scores of a neighborhood.
func LockNeighborhoodForScore(tx *gorm.DB, neighborhoodID uint) error {
	var neighborhood models.Neighborhood

	return tx.Clauses(clause.Locking{
		Strength: "NO KEY UPDATE",
	}).
		Select("id").
		Where("id = ?", neighborhoodID).
		First(&neighborhood).Error
}

// LockAuthorsForScore locks the users who wrote a review with stars in these
// neighborhoods, because a new score also stores their trust.
func LockAuthorsForScore(tx *gorm.DB, neighborhoodIDs []uint) error {
	if len(neighborhoodIDs) == 0 {
		return nil
	}
	var ids []uint
	return tx.Raw(`
		SELECT id FROM users
		WHERE id IN (
			SELECT contents.author_id FROM contents
			WHERE contents.neighborhood_id IN ?
			  AND EXISTS (SELECT 1 FROM review_aspects WHERE review_aspects.content_id = contents.id)
		)
		ORDER BY id
		FOR NO KEY UPDATE
	`, neighborhoodIDs).Scan(&ids).Error
}

// LockAuthor locks one user in the same way, deleted ones too.
func LockAuthor(tx *gorm.DB, userID uint) error {
	var id uint
	return tx.Raw("SELECT id FROM users WHERE id = ? FOR NO KEY UPDATE", userID).Scan(&id).Error
}

// HasStars reports whether a review rates at least one aspect.
func HasStars(tx *gorm.DB, contentID uint) (bool, error) {
	var found bool
	err := tx.Raw("SELECT EXISTS (SELECT 1 FROM review_aspects WHERE content_id = ?)", contentID).
		Scan(&found).Error
	return found, err
}

// CountedStars is one star rating that counts for the score of a neighborhood,
// with what the formula needs to know about its review and the author.
type CountedStars struct {
	ContentID, AspectID uint
	Stars               int
	Net                 int
	CreatedAt           time.Time
	AuthorID            uint
	AuthorCreatedAt     time.Time
	AuthorIsVerified    bool
	AuthorKarma         int
}

// ListCountedStars returns the stars for active aspects in the visible reviews
// of a neighborhood whose author has no active ban at now. The rows of a review
// are next to each other. Authors who deleted their account count too.
func ListCountedStars(tx *gorm.DB, neighborhoodID uint, now time.Time) ([]CountedStars, error) {
	rows := []CountedStars{}
	err := tx.Table("contents").
		Select(`contents.id AS content_id, review_aspects.aspect_id, review_aspects.stars,
			contents.score AS net, contents.created_at, contents.author_id,
			users.created_at AS author_created_at, users.is_verified AS author_is_verified,
			users.post_karma + users.comment_karma AS author_karma`).
		Joins("JOIN users ON users.id = contents.author_id").
		Joins("JOIN review_aspects ON review_aspects.content_id = contents.id").
		Joins("JOIN aspects ON aspects.id = review_aspects.aspect_id AND aspects.is_active").
		Where("contents.neighborhood_id = ? AND contents.kind = ? AND contents.status = ?",
			neighborhoodID, models.ContentKindReview, models.ContentStatusVisible).
		Where(`NOT EXISTS (
			SELECT 1 FROM bans
			WHERE bans.user_id = contents.author_id
			  AND bans.lifted_at IS NULL
			  AND (bans.ends_at IS NULL OR bans.ends_at > ?)
		)`, now).
		Order("contents.id, review_aspects.aspect_id").
		Scan(&rows).Error
	return rows, err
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

// SaveTrustScores stores the trust of many users, by user ID, in one query.
func SaveTrustScores(tx *gorm.DB, trust map[uint]float64) error {
	if len(trust) == 0 {
		return nil
	}
	data, err := json.Marshal(trust)
	if err != nil {
		return err
	}
	return tx.Exec(`
		UPDATE users SET trust_score = new.value::double precision
		FROM json_each_text(?::json) AS new
		WHERE users.id = new.key::bigint
	`, string(data)).Error
}

// SaveScores stores the scores of a neighborhood. Aspects that are not in the
// list lose the score they had.
func SaveScores(tx *gorm.DB, score models.NeighborhoodScore, aspects []models.AspectScore) error {
	if err := tx.Omit(clause.Associations).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "neighborhood_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"overall", "confidence", "review_count", "computed_at"}),
	}).Create(&score).Error; err != nil {
		return err
	}
	if err := tx.Where("neighborhood_id = ?", score.NeighborhoodID).
		Delete(&models.AspectScore{}).Error; err != nil {
		return err
	}
	if len(aspects) == 0 {
		return nil
	}
	return tx.Omit(clause.Associations).Create(&aspects).Error
}

// ScoresForNeighborhoods returns the stored scores of these neighborhoods.
func ScoresForNeighborhoods(tx *gorm.DB, ids []uint) ([]models.NeighborhoodScore, error) {
	scores := []models.NeighborhoodScore{}
	if len(ids) == 0 {
		return scores, nil
	}
	err := tx.Where("neighborhood_id IN ?", ids).Find(&scores).Error
	return scores, err
}

// AspectScoreRow is the stored score of an aspect with its key and label.
type AspectScoreRow struct {
	NeighborhoodID, AspectID uint
	Key, Label               string
	Score                    float64
	ReviewCount              int
}

// AspectScoresForNeighborhoods returns the stored aspect scores of these
// neighborhoods in one query, in the order of the aspects.
func AspectScoresForNeighborhoods(tx *gorm.DB, ids []uint) (map[uint][]AspectScoreRow, error) {
	scores := make(map[uint][]AspectScoreRow, len(ids))
	if len(ids) == 0 {
		return scores, nil
	}
	rows := []AspectScoreRow{}
	err := tx.Table("aspect_scores").
		Select(`aspect_scores.neighborhood_id, aspect_scores.aspect_id, aspects.key, aspects.label,
			aspect_scores.score, aspect_scores.review_count`).
		Joins("JOIN aspects ON aspects.id = aspect_scores.aspect_id").
		Where("aspect_scores.neighborhood_id IN ?", ids).
		Order("aspects.sort_order, aspects.id").
		Scan(&rows).Error
	for _, row := range rows {
		scores[row.NeighborhoodID] = append(scores[row.NeighborhoodID], row)
	}
	return scores, err
}

// neighborhoodsWithStars starts a query over the neighborhoods that have a
// review with stars, also a removed one, because an admin can show it again.
func neighborhoodsWithStars(tx *gorm.DB) *gorm.DB {
	return tx.Table("contents").
		Joins("JOIN review_aspects ON review_aspects.content_id = contents.id").
		Distinct("contents.neighborhood_id").
		Order("contents.neighborhood_id")
}

// ListRatedNeighborhoodIDs returns every neighborhood that has reviews with stars.
func ListRatedNeighborhoodIDs(tx *gorm.DB) ([]uint, error) {
	var ids []uint
	err := neighborhoodsWithStars(tx).Scan(&ids).Error
	return ids, err
}

// ListRatedNeighborhoodIDsByUser returns where a person wrote reviews with stars.
func ListRatedNeighborhoodIDsByUser(tx *gorm.DB, userID uint) ([]uint, error) {
	var ids []uint
	err := neighborhoodsWithStars(tx).Where("contents.author_id = ?", userID).Scan(&ids).Error
	return ids, err
}

// ListRatedNeighborhoodIDsByAspect returns where a review rates this aspect.
func ListRatedNeighborhoodIDsByAspect(tx *gorm.DB, aspectID uint) ([]uint, error) {
	var ids []uint
	err := neighborhoodsWithStars(tx).Where("review_aspects.aspect_id = ?", aspectID).Scan(&ids).Error
	return ids, err
}

// ListUnscoredNeighborhoodIDs returns the neighborhoods that have reviews with
// stars, but no stored score yet.
func ListUnscoredNeighborhoodIDs(tx *gorm.DB) ([]uint, error) {
	var ids []uint
	err := neighborhoodsWithStars(tx).
		Where(`NOT EXISTS (SELECT 1 FROM neighborhood_scores
			WHERE neighborhood_scores.neighborhood_id = contents.neighborhood_id)`).
		Scan(&ids).Error
	return ids, err
}
