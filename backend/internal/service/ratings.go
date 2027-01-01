package service

import (
	"errors"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/scoring"
	"gorm.io/gorm"
	"time"
)

// trustOf computes the trust score of a user, as in docs/RULES.md.
func trustOf(tx *gorm.DB, user models.User, now time.Time, settings scoring.Settings) (float64, error) {
	trust, err := trustOfAll(tx, []models.User{user}, now, settings)
	return trust[user.ID], err
}

// trustOfAll computes the trust score of every one of these users, by user ID.
func trustOfAll(
	tx *gorm.DB,
	users []models.User,
	now time.Time,
	settings scoring.Settings,
) (map[uint]float64, error) {
	ids := make([]uint, len(users))
	for i, user := range users {
		ids[i] = user.ID
	}
	content, err := repository.CountTrustContent(tx, ids)
	if err != nil {
		return nil, mapDBError(err)
	}

	trust := make(map[uint]float64, len(users))
	for _, user := range users {
		trust[user.ID] = scoring.Trust(scoring.Account{
			AgeDays:       max(now.Sub(user.CreatedAt).Hours()/24, 0),
			Verified:      user.IsVerified,
			Karma:         user.PostKarma + user.CommentKarma,
			Contributions: content[user.ID].Contributions,
			Removed:       content[user.ID].Removed,
		}, settings)
	}
	return trust, nil
}

func (s *Service) recalculate(
	tx *gorm.DB,
	neighborhoodID uint,
) error {
	if neighborhoodID == 0 {
		return ErrInvalid
	}

	if err := repository.LockNeighborhoodForScore(
		tx, neighborhoodID,
	); err != nil {
		return mapDBError(err)
	}

	now := s.Now()

	trustMax, err := s.setting(tx, "trust_max")
	if err != nil {
		return err
	}

	halfLifeDays, err := s.setting(tx, "half_life_days")
	if err != nil {
		return err
	}

	minRatings, err := s.setting(tx, "min_ratings")
	if err != nil {
		return err
	}

	settings := scoring.Settings{
		TrustMax:     trustMax,
		HalfLifeDays: halfLifeDays,
		MinRatings:   int(minRatings),
	}

	ratings, err := repository.ListEligibleRatingsByNeighborhood(
		tx, neighborhoodID, now,
	)
	if err != nil {
		return mapDBError(err)
	}

	input := make([]scoring.Rating, 0, len(ratings))

	for _, rating := range ratings {
		user := rating.User

		trust, err := trustOf(tx, user, now, settings)
		if err != nil {
			return err
		}

		if err := repository.UpdateUserTrustScore(
			tx, user.ID, trust,
		); err != nil {
			return mapDBError(err)
		}

		input = append(input, scoring.Rating{
			Overall:     rating.Overall,
			Day:         rating.DaySafety,
			Night:       rating.NightSafety,
			TheftRisk:   rating.TheftRisk,
			Solo:        rating.SoloComfort,
			Familiarity: rating.Familiarity,
			Trust:       trust,
			UpdatedAt:   rating.UpdatedAt,
		})
	}

	result := scoring.Aggregate(input, now, settings)

	score := models.NeighborhoodScore{
		NeighborhoodID: neighborhoodID,
		Overall:        result.Overall,
		Day:            result.Day,
		Night:          result.Night,
		TheftSafety:    result.TheftSafety,
		SoloComfort:    result.Solo,
		Confidence:     result.Confidence,
		RatingCount:    result.Count,
		ComputedAt:     now,
	}

	return mapDBError(
		repository.UpsertNeighborhoodScore(tx, &score),
	)
}
func (s *Service) RecalculateScore(neighborhoodID uint) error {
	if neighborhoodID == 0 {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		return s.recalculate(tx, neighborhoodID)
	})
}

func (s *Service) SaveRating(r models.Rating) error {
	if r.UserID == 0 || r.NeighborhoodID == 0 ||
		r.Overall < 1 || r.Overall > 5 ||
		r.DaySafety < 1 || r.DaySafety > 5 ||
		r.NightSafety < 1 || r.NightSafety > 5 ||
		r.TheftRisk < 1 || r.TheftRisk > 5 ||
		r.SoloComfort < 1 || r.SoloComfort > 5 ||
		r.Familiarity < 1 || r.Familiarity > 3 {
		return ErrInvalid
	}

	r.CreatedAt = time.Time{}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := repository.LockUserModeration(tx, r.UserID); err != nil {
			return mapDBError(err)
		}

		if err := s.ensureCanWrite(tx, r.UserID); err != nil {
			return err
		}

		if err := s.ensureOpenCity(tx, r.NeighborhoodID); err != nil {
			return err
		}

		if err := repository.LockNeighborhoodForScore(
			tx, r.NeighborhoodID,
		); err != nil {
			return mapDBError(err)
		}

		r.UpdatedAt = s.Now()

		if err := repository.UpsertRating(tx, &r); err != nil {
			return mapDBError(err)
		}

		return s.recalculate(tx, r.NeighborhoodID)
	})
}

func (s *Service) DeleteRating(userID, neighborhoodID uint) error {
	if userID == 0 || neighborhoodID == 0 {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := repository.LockUserModeration(tx, userID); err != nil {
			return mapDBError(err)
		}

		if err := s.ensureCanWrite(tx, userID); err != nil {
			return err
		}

		if err := s.ensureOpenCity(tx, neighborhoodID); err != nil {
			return err
		}

		if err := repository.LockNeighborhoodForScore(tx, neighborhoodID); err != nil {
			return mapDBError(err)
		}

		rowsAffected, err := repository.DeleteRating(tx, userID, neighborhoodID)
		if err != nil {
			return mapDBError(err)
		}

		if rowsAffected == 0 {
			return ErrNotFound
		}

		return s.recalculate(tx, neighborhoodID)
	})
}

// RatingOf returns the rating one user gave a neighborhood, or nil without one.
// userID == 0 means a guest.
func (s *Service) RatingOf(userID, neighborhoodID uint) (*models.Rating, error) {
	if userID == 0 {
		return nil, nil
	}
	rating, err := repository.GetRating(s.DB, userID, neighborhoodID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, mapDBError(err)
	}
	return &rating, nil
}

// RatingsByUser returns every rating of a user with its place.
func (s *Service) RatingsByUser(userID uint) ([]repository.UserRating, error) {
	if userID == 0 {
		return nil, ErrInvalid
	}

	ratings, err := repository.ListRatingsByUser(s.DB, userID)
	if err != nil {
		return nil, mapDBError(err)
	}

	return ratings, nil
}

func (s *Service) RecalculateForUser(
	tx *gorm.DB,
	userID uint,
) error {
	if tx == nil || userID == 0 {
		return ErrInvalid
	}

	neighborhoodIDs, err := repository.ListRatedNeighborhoodIDsByUser(
		tx, userID,
	)
	if err != nil {
		return mapDBError(err)
	}

	for _, neighborhoodID := range neighborhoodIDs {
		if err := repository.LockNeighborhoodForScore(tx, neighborhoodID); err != nil {
			return mapDBError(err)
		}
	}

	if err := repository.LockRatersForScore(tx, neighborhoodIDs); err != nil {
		return mapDBError(err)
	}

	for _, neighborhoodID := range neighborhoodIDs {
		if err := s.recalculate(tx, neighborhoodID); err != nil {
			return err
		}
	}

	return nil
}
