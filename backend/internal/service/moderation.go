package service

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/scoring"
	"gorm.io/gorm"
)

// validText rejects invalid UTF-8 and NUL bytes, which PostgreSQL text columns
// cannot store.
func validText(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsRune(value, '\x00')
}

func (s *Service) Report(reporterID, contentID uint, reason, details string) error {
	if reporterID == 0 || contentID == 0 {
		return ErrInvalid
	}

	if !validText(reason) || !validText(details) {
		return ErrInvalid
	}

	reason = strings.TrimSpace(reason)
	details = strings.TrimSpace(details)

	if reason == "" || utf8.RuneCountInString(reason) > 100 ||
		utf8.RuneCountInString(details) > 500 {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, reporterID); err != nil {
			return err
		}

		content, err := repository.GetReportContent(tx, contentID)
		if err != nil {
			return mapDBError(err)
		}

		if content.Status != models.ContentStatusVisible {
			return ErrNotAllowed
		}

		if err := s.ensureOpenCity(tx, content.NeighborhoodID); err != nil {
			return err
		}

		exists, err := repository.HasOpenReport(tx, reporterID, contentID)
		if err != nil {
			return mapDBError(err)
		}

		if exists {
			return ErrConflict
		}

		report := models.Report{
			ReporterID: reporterID,
			ContentID:  contentID,
			Reason:     reason,
			Details:    details,
			Status:     "open",
			CreatedAt:  s.Now(),
		}

		return mapDBError(repository.CreateReport(tx, &report))
	})
}

func (s *Service) OpenReports(actorID, cityID uint) ([]models.Report, error) {
	if actorID == 0 || cityID == 0 {
		return nil, ErrInvalid
	}

	var reports []models.Report

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermReportsReview, &cityID); err != nil {
			return err
		}

		var city models.City
		if err := tx.First(&city, cityID).Error; err != nil {
			return mapDBError(err)
		}

		var err error
		reports, err = repository.ListOpenReports(tx, cityID)
		return mapDBError(err)
	})

	if err != nil {
		return nil, err
	}

	return reports, nil
}

func (s *Service) Resolve(actorID, reportID uint, upheld bool) error {
	if actorID == 0 || reportID == 0 {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		report, err := repository.GetReportForUpdate(tx, reportID)
		if err != nil {
			return mapDBError(err)
		}

		content, err := repository.GetReportContent(tx, report.ContentID)
		if err != nil {
			return mapDBError(err)
		}

		var neighborhood models.Neighborhood
		if err := tx.First(&neighborhood, content.NeighborhoodID).Error; err != nil {
			return mapDBError(err)
		}

		if err := s.can(tx, actorID, PermReportsReview, &neighborhood.CityID); err != nil {
			return err
		}

		if report.Status != "open" {
			return ErrConflict
		}

		status := "dismissed"
		action := "report_dismissed"

		if upheld {
			status = "upheld"
			action = "report_upheld"
		}

		now := s.Now()

		if err := tx.Model(&report).Updates(map[string]any{
			"status":         status,
			"resolved_by_id": actorID,
			"resolved_at":    now,
		}).Error; err != nil {
			return mapDBError(err)
		}

		return s.logAction(tx, models.ModerationAction{
			ActorID:   actorID,
			Action:    action,
			ContentID: &report.ContentID,
			Reason:    report.Reason,
			CreatedAt: now,
		})
	})
}

func (s *Service) SetRemoved(actorID, contentID uint, removed bool, reason string) error {
	if actorID == 0 || contentID == 0 || !validText(reason) {
		return ErrInvalid
	}

	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > 300 {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		content, err := repository.GetModerationContentForUpdate(tx, contentID)
		if err != nil {
			return mapDBError(err)
		}

		var neighborhood models.Neighborhood
		if err := tx.First(&neighborhood, content.NeighborhoodID).Error; err != nil {
			return mapDBError(err)
		}

		if err := s.can(tx, actorID, PermContentModerate, &neighborhood.CityID); err != nil {
			return err
		}

		if content.Status == models.ContentStatusDeleted {
			return ErrConflict
		}

		status := models.ContentStatusRemoved
		action := "content_removed"

		if removed {
			if content.Status != models.ContentStatusVisible {
				return ErrConflict
			}
		} else {
			if content.Status != models.ContentStatusRemoved {
				return ErrConflict
			}
			status = models.ContentStatusVisible
			action = "content_restored"
		}

		now := s.Now()

		if err := tx.Model(&content).Updates(map[string]any{
			"status":     status,
			"updated_at": now,
		}).Error; err != nil {
			return mapDBError(err)
		}

		return s.logAction(tx, models.ModerationAction{
			ActorID:   actorID,
			Action:    action,
			ContentID: &content.ID,
			Reason:    reason,
			CreatedAt: now,
		})
	})
}

func (s *Service) Ban(actorID, userID uint, reason string) (*models.Ban, error) {
	if actorID == 0 || userID == 0 || !validText(reason) {
		return nil, ErrInvalid
	}

	if actorID == userID {
		return nil, ErrNotAllowed
	}

	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > 300 {
		return nil, ErrInvalid
	}

	var ban *models.Ban

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermUsersBan, nil); err != nil {
			return err
		}

		if err := repository.LockUserModeration(tx, userID); err != nil {
			return mapDBError(err)
		}

		target, err := repository.GetBanTarget(tx, userID)
		if err != nil {
			return mapDBError(err)
		}

		if target.IsOwner != nil && *target.IsOwner {
			return ErrNotAllowed
		}

		var actor models.User
		if err := tx.First(&actor, actorID).Error; err != nil {
			return mapDBError(err)
		}

		if target.IsAdmin && (actor.IsOwner == nil || !*actor.IsOwner) {
			return ErrNotAllowed
		}

		now := s.Now()

		active, err := repository.HasActiveBan(tx, userID, now)
		if err != nil {
			return mapDBError(err)
		}
		if active {
			return ErrConflict
		}

		previous, err := repository.CountUnliftedBans(tx, userID)
		if err != nil {
			return mapDBError(err)
		}

		baseDays, err := s.setting(tx, "ban_base_days")
		if err != nil {
			return err
		}

		maxTimed, err := s.setting(tx, "max_timed_bans")
		if err != nil {
			return err
		}

		if math.IsNaN(baseDays) || math.IsInf(baseDays, 0) ||
			math.IsNaN(maxTimed) || math.IsInf(maxTimed, 0) ||
			baseDays <= 0 || maxTimed <= 0 ||
			baseDays != math.Trunc(baseDays) ||
			maxTimed != math.Trunc(maxTimed) {
			return ErrInvalid
		}

		var endsAt *time.Time

		length, permanent := scoring.BanLength(int(previous)+1, int(baseDays), int(maxTimed))
		if !permanent {
			end := now.Add(length)
			endsAt = &end
		}

		created := &models.Ban{
			UserID:     userID,
			IssuedByID: actorID,
			Reason:     reason,
			StartsAt:   now,
			EndsAt:     endsAt,
		}

		if err := repository.CreateBan(tx, created); err != nil {
			return mapDBError(err)
		}

		if err := s.RecalculateForUser(tx, userID); err != nil {
			return err
		}

		if err := s.logAction(tx, models.ModerationAction{
			ActorID:      actorID,
			Action:       "user_banned",
			TargetUserID: &userID,
			Reason:       reason,
			CreatedAt:    now,
		}); err != nil {
			return err
		}

		ban = created
		return nil
	})

	if err != nil {
		return nil, err
	}

	return ban, nil
}

func (s *Service) LiftBan(actorID, banID uint) error {
	if actorID == 0 || banID == 0 {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermUsersBan, nil); err != nil {
			return err
		}

		ban, err := repository.GetBan(tx, banID)
		if err != nil {
			return mapDBError(err)
		}

		if err := repository.LockUserModeration(tx, ban.UserID); err != nil {
			return mapDBError(err)
		}

		ban, err = repository.GetBan(tx, banID)
		if err != nil {
			return mapDBError(err)
		}

		target, err := repository.GetBanTarget(tx, ban.UserID)
		if err != nil {
			return mapDBError(err)
		}
		actor, err := repository.GetUserByID(tx, actorID)
		if err != nil {
			return mapDBError(err)
		}
		if target.IsAdmin && (actor.IsOwner == nil || !*actor.IsOwner) {
			return ErrNotAllowed
		}

		now := s.Now()
		if ban.LiftedAt != nil || (ban.EndsAt != nil && !ban.EndsAt.After(now)) {
			return ErrConflict
		}

		if err := repository.SetBanLifted(tx, ban.ID, now); err != nil {
			return mapDBError(err)
		}

		if err := s.RecalculateForUser(tx, ban.UserID); err != nil {
			return err
		}

		return s.logAction(tx, models.ModerationAction{
			ActorID:      actorID,
			Action:       "ban_lifted",
			TargetUserID: &ban.UserID,
			Reason:       "Ban lifted",
			CreatedAt:    now,
		})
	})
}

// Stats holds platform-wide or city-scoped administration counts.
type Stats struct {
	Users, Ratings, Reviews, OpenReports int64
	ScoreDistribution                    map[int]int64
}

func (s *Service) SearchUsers(actorID uint, query string, limit, offset int) ([]models.User, error) {
	if actorID == 0 || limit < 0 || offset < 0 || !validText(query) {
		return nil, ErrInvalid
	}

	query = strings.TrimSpace(query)

	if err := s.can(s.DB, actorID, PermUsersView, nil); err != nil {
		return nil, err
	}

	users, err := repository.SearchUsers(s.DB, query, limit, offset)
	if err != nil {
		return nil, mapDBError(err)
	}

	return users, nil
}

func (s *Service) Stats(actorID uint, cityID *uint) (*Stats, error) {
	if actorID == 0 || (cityID != nil && *cityID == 0) {
		return nil, ErrInvalid
	}

	var stats *Stats

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermStatsView, cityID); err != nil {
			return err
		}

		if cityID != nil {
			var city models.City
			if err := tx.First(&city, *cityID).Error; err != nil {
				return mapDBError(err)
			}
		}

		var users int64
		var err error

		if cityID == nil {
			users, err = repository.CountAllUsers(tx)
		} else {
			users, err = repository.CountCityActiveUsers(tx, *cityID)
		}
		if err != nil {
			return mapDBError(err)
		}

		ratings, err := repository.CountRatings(tx, cityID)
		if err != nil {
			return mapDBError(err)
		}

		reviews, err := repository.CountReviews(tx, cityID)
		if err != nil {
			return mapDBError(err)
		}

		reports, err := repository.CountOpenReportsForScope(tx, cityID)
		if err != nil {
			return mapDBError(err)
		}

		scores, err := repository.ListOverallScores(tx, cityID)
		if err != nil {
			return mapDBError(err)
		}

		distribution := make(map[int]int64)
		for _, score := range scores {
			distribution[int(math.Round(score))]++
		}

		stats = &Stats{
			Users:             users,
			Ratings:           ratings,
			Reviews:           reviews,
			OpenReports:       reports,
			ScoreDistribution: distribution,
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return stats, nil
}

// minTrustMax is the documented lower bound for trust (docs/RULES.md:15).
const minTrustMax = 0.25

// maxWholeSetting is the largest whole-number value that converts safely to
// int on every Go architecture. Consumers convert settings to int (see
// min_ratings in recalculate); math.MaxInt32 is exactly representable as
// float64, while float64(math.MaxInt64) rounds up to 2^63 and would overflow.
const maxWholeSetting = float64(math.MaxInt32)

// maxBanDays is the longest ban, in whole days, that time.Duration can hold.
const maxBanDays = float64(math.MaxInt64 / int64(24*time.Hour))

func knownSetting(key string) (wholeNumber bool, known bool) {
	switch key {
	case "trust_max":
		return false, true
	case "half_life_days",
		"min_ratings",
		"min_confirmations",
		"ban_base_days",
		"max_timed_bans",
		"min_karma_to_apply":
		return true, true
	default:
		return false, false
	}
}

func (s *Service) SaveSetting(actorID uint, key string, value float64) error {
	wholeNumber, known := knownSetting(key)
	if actorID == 0 || !known || math.IsNaN(value) || math.IsInf(value, 0) ||
		value <= 0 || (key == "trust_max" && value < minTrustMax) ||
		(wholeNumber &&
			(value != math.Trunc(value) || value > maxWholeSetting)) {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermSettingsManage, nil); err != nil {
			return err
		}

		now := s.Now()

		oldValue, err := s.setting(tx, key)
		if err != nil {
			return err
		}

		if err := repository.UpsertScoringSetting(tx, key, value, now); err != nil {
			return mapDBError(err)
		}

		neighborhoodIDs, err := repository.ListAllNeighborhoodIDs(tx)
		if err != nil {
			return mapDBError(err)
		}

		for _, neighborhoodID := range neighborhoodIDs {
			if err := repository.LockNeighborhoodForScore(
				tx, neighborhoodID,
			); err != nil {
				return mapDBError(err)
			}
		}
		if key == "ban_base_days" || key == "max_timed_bans" {
			baseDays, err := s.setting(tx, "ban_base_days")
			if err != nil {
				return err
			}
			maxTimed, err := s.setting(tx, "max_timed_bans")
			if err != nil {
				return err
			}
			if math.Ldexp(baseDays, int(maxTimed)-1) > maxBanDays {
				return ErrInvalid
			}
		}
		if err := repository.LockRatersForScore(
			tx, neighborhoodIDs,
		); err != nil {
			return mapDBError(err)
		}

		for _, neighborhoodID := range neighborhoodIDs {
			if err := s.recalculate(tx, neighborhoodID); err != nil {
				return err
			}
		}

		return s.logAction(tx, models.ModerationAction{
			ActorID:   actorID,
			Action:    "setting_updated",
			Reason:    fmt.Sprintf("Updated setting %s from %g to %g", key, oldValue, value),
			CreatedAt: now,
		})
	})
}
