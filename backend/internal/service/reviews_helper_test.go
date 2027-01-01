package service

import (
	"math"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// aspectIDs returns the IDs of the first aspects, and creates the missing ones.
// They have the keys day, night, phone and theft.
func aspectIDs(tx *gorm.DB) ([]uint, error) {
	var ids []uint
	for i, key := range []string{"day", "night", "phone", "theft"} {
		aspect := models.Aspect{}
		if err := tx.Where(models.Aspect{Key: key}).
			Attrs(models.Aspect{Label: key + " safety", IsActive: true, SortOrder: i + 1}).
			FirstOrCreate(&aspect).Error; err != nil {
			return nil, err
		}
		ids = append(ids, aspect.ID)
	}
	return ids, nil
}

func testAspects(t *testing.T, tx *gorm.DB) []uint {
	t.Helper()
	ids, err := aspectIDs(tx)
	requireNoError(t, err)
	return ids
}

// stars rates the first aspects with these numbers of stars. 0 leaves one out.
func stars(ids []uint, values ...int) []AspectStars {
	ratings := []AspectStars{}
	for i, value := range values {
		if value != 0 {
			ratings = append(ratings, AspectStars{AspectID: ids[i], Stars: value})
		}
	}
	return ratings
}

// rate publishes a review that gives two aspects this number of stars.
func rate(s *Service, userID, neighborhoodID uint, value int) error {
	ids, err := aspectIDs(s.DB)
	if err != nil {
		return err
	}
	_, err = s.CreateReview(userID, neighborhoodID, ReviewDraft{Aspects: stars(ids, value, value)})
	return err
}

// createReview publishes the text of c and gives the review the title of c, as
// older reviews have one.
func createReview(s *Service, authorID uint, c *models.Content) error {
	body := c.Body
	if body == "" {
		body = "Body"
	}
	review, err := s.CreateReview(authorID, c.NeighborhoodID, ReviewDraft{Body: body})
	if err != nil {
		return err
	}
	review.Title = c.Title
	if err := s.DB.Model(review).UpdateColumn("title", c.Title).Error; err != nil {
		return err
	}
	*c = *review
	return nil
}

func storedScore(t *testing.T, tx *gorm.DB, neighborhoodID uint) models.NeighborhoodScore {
	t.Helper()
	var score models.NeighborhoodScore
	requireNoError(t, tx.First(&score, "neighborhood_id = ?", neighborhoodID).Error)
	return score
}

func requireFloatClose(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("got %v; want %v", got, want)
	}
}

// requireScores checks the stored scores of a neighborhood. want holds the score
// of each aspect, in the order of aspectIDs, and 0 for one that has none.
func requireScores(t *testing.T, tx *gorm.DB, neighborhoodID uint, count int, overall float64, want ...float64) {
	t.Helper()
	score := storedScore(t, tx, neighborhoodID)
	if score.ReviewCount != count {
		t.Fatalf("review count = %d; want %d", score.ReviewCount, count)
	}
	if (score.Overall != nil) != (count > 0) {
		t.Fatalf("overall = %v with %d reviews", score.Overall, count)
	}
	if score.Overall != nil {
		requireFloatClose(t, *score.Overall, overall)
	}

	var rows []models.AspectScore
	requireNoError(t, tx.Where("neighborhood_id = ?", neighborhoodID).Find(&rows).Error)
	got := map[uint]float64{}
	for _, row := range rows {
		got[row.AspectID] = row.Score
	}
	ids := testAspects(t, tx)
	for i, value := range want {
		if _, ok := got[ids[i]]; ok != (value != 0) {
			t.Fatalf("aspect %d: has a score = %t; want %v", i, ok, value)
		}
		requireFloatClose(t, got[ids[i]], value)
		delete(got, ids[i])
	}
	if len(got) != 0 {
		t.Fatalf("unexpected aspect scores: %v", got)
	}
}

const accountPassword = "AccountPassword123!"

// setPassword lets a user of the factory delete their account.
func setPassword(t *testing.T, tx *gorm.DB, userID uint) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(accountPassword), bcrypt.MinCost)
	requireNoError(t, err)
	requireNoError(t, tx.Model(&models.User{}).Where("id = ?", userID).
		UpdateColumn("password_hash", string(hash)).Error)
}
