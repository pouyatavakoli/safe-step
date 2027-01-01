package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/scoring"
	"gorm.io/gorm"
)

// AspectScore is the score of one aspect of a neighborhood. Enough is false
// while fewer reviews rate it than the setting min_ratings asks for.
type AspectScore struct {
	repository.AspectScoreRow
	Enough bool
}

// Score is the stored score of a neighborhood. Overall is nil while no review
// there rates anything.
type Score struct {
	models.NeighborhoodScore
	Enough  bool
	Aspects []AspectScore
}

// scoresOf returns the scores of these neighborhoods, by neighborhood ID. One
// that never had a review with stars is absent.
func (s *Service) scoresOf(tx *gorm.DB, neighborhoodIDs []uint) (map[uint]*Score, error) {
	rows, err := repository.ScoresForNeighborhoods(tx, neighborhoodIDs)
	if err != nil {
		return nil, mapDBError(err)
	}
	aspects, err := repository.AspectScoresForNeighborhoods(tx, neighborhoodIDs)
	if err != nil {
		return nil, mapDBError(err)
	}
	needed, err := s.setting(tx, "min_ratings")
	if err != nil {
		return nil, err
	}

	scores := make(map[uint]*Score, len(rows))
	for _, row := range rows {
		score := &Score{
			NeighborhoodScore: row,
			Enough:            scoring.Enough(row.ReviewCount, int(needed)),
			Aspects:           make([]AspectScore, 0, len(aspects[row.NeighborhoodID])),
		}
		for _, aspect := range aspects[row.NeighborhoodID] {
			score.Aspects = append(score.Aspects, AspectScore{
				AspectScoreRow: aspect,
				Enough:         scoring.Enough(aspect.ReviewCount, int(needed)),
			})
		}
		scores[row.NeighborhoodID] = score
	}
	return scores, nil
}

// Detail is a neighborhood with its score, if it has one.
type Detail struct {
	Neighborhood models.Neighborhood
	Score        *Score
}

// NeighborhoodDetail returns an open neighborhood with its score. A locked one
// is ErrNotAllowed.
func (s *Service) NeighborhoodDetail(id uint) (*Detail, error) {
	if id == 0 {
		return nil, ErrInvalid
	}
	var neighborhood models.Neighborhood
	if err := s.DB.First(&neighborhood, id).Error; err != nil {
		return nil, mapDBError(err)
	}
	if err := s.ensureOpenCity(s.DB, id); err != nil {
		return nil, err
	}
	scores, err := s.scoresOf(s.DB, []uint{id})
	if err != nil {
		return nil, err
	}
	return &Detail{Neighborhood: neighborhood, Score: scores[id]}, nil
}

// trustOfAll computes the trust score of every one of these accounts, by user
// ID, as in docs/RULES.md. An account needs its age, verification and karma.
func trustOfAll(
	tx *gorm.DB,
	accounts map[uint]scoring.Account,
	settings scoring.Settings,
) (map[uint]float64, error) {
	ids := make([]uint, 0, len(accounts))
	for id := range accounts {
		ids = append(ids, id)
	}
	content, err := repository.CountTrustContent(tx, ids)
	if err != nil {
		return nil, mapDBError(err)
	}

	trust := make(map[uint]float64, len(accounts))
	for id, account := range accounts {
		account.Contributions = content[id].Contributions
		account.Removed = content[id].Removed
		trust[id] = scoring.Trust(account, settings)
	}
	return trust, nil
}

func ageInDays(created, now time.Time) float64 {
	return max(now.Sub(created).Hours()/24, 0)
}

// recalculate works out the scores of a neighborhood from its reviews and
// stores them, with the trust of the people who wrote these reviews. It does the
// same number of queries for any number of reviews, because it runs on each vote.
func (s *Service) recalculate(tx *gorm.DB, neighborhoodID uint) error {
	return s.recalculateAll(tx, []uint{neighborhoodID})
}

// recalculateAll recalculates several neighborhoods, in ascending order of ID.
func (s *Service) recalculateAll(tx *gorm.DB, neighborhoodIDs []uint) error {
	if err := lockForScores(tx, neighborhoodIDs); err != nil {
		return err
	}
	for _, id := range neighborhoodIDs {
		if err := s.saveScores(tx, id); err != nil {
			return err
		}
	}
	return nil
}

// lockForScores takes every lock that recalculateAll needs, in the order that
// repository/scores.go describes. The IDs must be in ascending order. After it,
// the transaction may insert rows that point at a user.
func lockForScores(tx *gorm.DB, neighborhoodIDs []uint) error {
	for _, id := range neighborhoodIDs {
		if err := repository.LockNeighborhoodForScore(tx, id); err != nil {
			return mapDBError(err)
		}
	}
	return mapDBError(repository.LockAuthorsForScore(tx, neighborhoodIDs))
}

func (s *Service) saveScores(tx *gorm.DB, neighborhoodID uint) error {
	now := s.Now()
	trustMax, err := s.setting(tx, "trust_max")
	if err != nil {
		return err
	}
	halfLifeDays, err := s.setting(tx, "half_life_days")
	if err != nil {
		return err
	}
	settings := scoring.Settings{TrustMax: trustMax, HalfLifeDays: halfLifeDays}

	rows, err := repository.ListCountedStars(tx, neighborhoodID, now)
	if err != nil {
		return mapDBError(err)
	}
	accounts := map[uint]scoring.Account{}
	for _, row := range rows {
		accounts[row.AuthorID] = scoring.Account{
			AgeDays:  ageInDays(row.AuthorCreatedAt, now),
			Verified: row.AuthorIsVerified,
			Karma:    row.AuthorKarma,
		}
	}
	trust, err := trustOfAll(tx, accounts, settings)
	if err != nil {
		return err
	}
	if err := repository.SaveTrustScores(tx, trust); err != nil {
		return mapDBError(err)
	}

	reviews := []scoring.Review{}
	for i, row := range rows {
		if i == 0 || rows[i-1].ContentID != row.ContentID {
			reviews = append(reviews, scoring.Review{
				Stars:     map[uint]int{},
				Net:       row.Net,
				Trust:     trust[row.AuthorID],
				CreatedAt: row.CreatedAt,
			})
		}
		reviews[len(reviews)-1].Stars[row.AspectID] = row.Stars
	}
	result := scoring.Aggregate(reviews, now, settings)

	aspects := make([]models.AspectScore, 0, len(result.Aspects))
	for aspectID, aspect := range result.Aspects {
		aspects = append(aspects, models.AspectScore{
			NeighborhoodID: neighborhoodID,
			AspectID:       aspectID,
			Score:          aspect.Score,
			ReviewCount:    aspect.Count,
		})
	}
	return mapDBError(repository.SaveScores(tx, models.NeighborhoodScore{
		NeighborhoodID: neighborhoodID,
		Overall:        result.Overall,
		Confidence:     result.Confidence,
		ReviewCount:    result.Count,
		ComputedAt:     now,
	}, aspects))
}

// RecalculateScore recalculates one neighborhood in its own transaction.
func (s *Service) RecalculateScore(neighborhoodID uint) error {
	if neighborhoodID == 0 {
		return ErrInvalid
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		return s.recalculate(tx, neighborhoodID)
	})
}

// RecalculateMissing recalculates the neighborhoods that have reviews with stars
// but no stored score, as after a migration. One that fails does not stop the
// others.
func (s *Service) RecalculateMissing() error {
	ids, err := repository.ListUnscoredNeighborhoodIDs(s.DB)
	if err != nil {
		return mapDBError(err)
	}
	var failed []error
	for _, id := range ids {
		if err := s.RecalculateScore(id); err != nil {
			failed = append(failed, fmt.Errorf("neighborhood %d: %w", id, err))
		}
	}
	return errors.Join(failed...)
}

// recalculateForAspect recalculates where reviews rate this aspect, after it was
// switched on or off. The caller holds the lock on the aspect.
func (s *Service) recalculateForAspect(tx *gorm.DB, aspectID uint) error {
	ids, err := repository.ListRatedNeighborhoodIDsByAspect(tx, aspectID)
	if err != nil {
		return mapDBError(err)
	}
	return s.recalculateAll(tx, ids)
}
