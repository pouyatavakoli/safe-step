package service

import (
	"errors"
	"fmt"
	"math"
	"sort"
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

// reportText trims and checks what a reporter wrote.
func reportText(reason, details string) (string, string, error) {
	if !validText(reason) || !validText(details) {
		return "", "", ErrInvalid
	}

	reason = strings.TrimSpace(reason)
	details = strings.TrimSpace(details)

	if reason == "" || utf8.RuneCountInString(reason) > 100 ||
		utf8.RuneCountInString(details) > 500 {
		return "", "", ErrInvalid
	}

	return reason, details, nil
}

// createReport stores an open report. Everybody can report a thing only once.
func (s *Service) createReport(tx *gorm.DB, report models.Report) error {
	exists, err := repository.HasReport(tx, &report)
	if err != nil {
		return mapDBError(err)
	}

	if exists {
		return ErrConflict
	}

	report.Status = "open"
	report.CreatedAt = s.Now()

	return mapDBError(repository.CreateReport(tx, &report))
}

// Report reports a visible content item of somebody else in an open city.
func (s *Service) Report(reporterID, contentID uint, reason, details string) error {
	if reporterID == 0 || contentID == 0 {
		return ErrInvalid
	}

	reason, details, err := reportText(reason, details)
	if err != nil {
		return err
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, reporterID); err != nil {
			return err
		}

		content, err := repository.GetReportContent(tx, contentID)
		if err != nil {
			return mapDBError(err)
		}

		if content.Status != models.ContentStatusVisible || content.AuthorID == reporterID {
			return ErrNotAllowed
		}

		if err := s.ensureOpenCity(tx, content.NeighborhoodID); err != nil {
			return err
		}

		return s.createReport(tx, models.Report{
			ReporterID: reporterID,
			ContentID:  &contentID,
			Reason:     reason,
			Details:    details,
		})
	})
}

// ReportUser reports another person.
func (s *Service) ReportUser(reporterID, userID uint, reason, details string) error {
	if reporterID == 0 || userID == 0 {
		return ErrInvalid
	}

	reason, details, err := reportText(reason, details)
	if err != nil {
		return err
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, reporterID); err != nil {
			return err
		}

		if reporterID == userID {
			return ErrNotAllowed
		}

		if _, err := repository.GetUserByID(tx, userID); err != nil {
			return mapDBError(err)
		}

		return s.createReport(tx, models.Report{
			ReporterID:   reporterID,
			TargetUserID: &userID,
			Reason:       reason,
			Details:      details,
		})
	})
}

// ReportCat reports a cat of somebody else that everybody can see.
func (s *Service) ReportCat(reporterID, catID uint, reason, details string) error {
	if reporterID == 0 || catID == 0 {
		return ErrInvalid
	}

	reason, details, err := reportText(reason, details)
	if err != nil {
		return err
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, reporterID); err != nil {
			return err
		}

		cat, err := repository.GetShownCat(tx, catID, s.Now())
		if err != nil {
			return mapDBError(err)
		}

		if cat.OwnerID == reporterID {
			return ErrNotAllowed
		}

		return s.createReport(tx, models.Report{
			ReporterID: reporterID,
			CatID:      &catID,
			Reason:     reason,
			Details:    details,
		})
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

// canResolve checks reports.review for the city of the reported content or cat. People
// belong to no city, so a report about one needs it for every city, and
// upholding it also needs users.ban. Nobody but the owner decides about
// themselves, what they wrote or their cats.
func (s *Service) canResolve(tx *gorm.DB, actorID uint, report models.Report, upheld bool) error {
	hidden, err := s.hideAbout(tx, actorID)
	if err != nil {
		return err
	}
	if report.CatID != nil {
		cat, err := repository.GetCatRow(tx, *report.CatID)
		if err != nil {
			return mapDBError(err)
		}
		if hidden != 0 && cat.OwnerID == hidden {
			return ErrNotAllowed
		}
		return s.can(tx, actorID, PermReportsReview, &cat.CityID)
	}
	if report.ContentID == nil {
		if err := s.can(tx, actorID, PermReportsReview, nil); err != nil {
			return err
		}
		if hidden != 0 && *report.TargetUserID == hidden {
			return ErrNotAllowed
		}
		if upheld {
			return s.can(tx, actorID, PermUsersBan, nil)
		}
		return nil
	}

	content, err := repository.GetReportContent(tx, *report.ContentID)
	if err != nil {
		return mapDBError(err)
	}

	if hidden != 0 && content.AuthorID == hidden {
		return ErrNotAllowed
	}

	var neighborhood models.Neighborhood
	if err := tx.First(&neighborhood, content.NeighborhoodID).Error; err != nil {
		return mapDBError(err)
	}

	return s.can(tx, actorID, PermReportsReview, &neighborhood.CityID)
}

// Resolve decides a report. Upholding it removes the content, hides the
// cat or bans the person, and answers the other open reports about the same thing. An admin can
// decide again: dismissing an upheld report shows the content or the cat
// again, or lifts the ban. The same decision twice is ErrConflict.
func (s *Service) Resolve(actorID, reportID uint, upheld bool) error {
	if actorID == 0 || reportID == 0 {
		return ErrInvalid
	}

	status, action := "dismissed", "report_dismissed"
	if upheld {
		status, action = "upheld", "report_upheld"
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		var report models.Report
		if err := tx.First(&report, reportID).Error; err != nil {
			return mapDBError(err)
		}

		if err := s.canResolve(tx, actorID, report, upheld); err != nil {
			return err
		}

		// Lock what the report is about before the report. Otherwise two admins
		// who uphold two reports about the same thing would wait for each other.
		var content models.Content
		var cat repository.CatRow
		var err error
		switch {
		case report.ContentID != nil:
			content, err = lockContent(tx, *report.ContentID)
		case report.CatID != nil:
			cat, err = lockCat(tx, *report.CatID)
		default:
			err = mapDBError(repository.LockUserModeration(tx, *report.TargetUserID))
		}
		if err != nil {
			return err
		}

		report, err = repository.GetReportForUpdate(tx, reportID)
		if err != nil {
			return mapDBError(err)
		}
		if report.Status == status {
			return ErrConflict
		}
		if upheld || report.Status == "upheld" {
			switch {
			case report.ContentID != nil:
				err = s.applyToContent(tx, content, upheld)
			case report.CatID != nil:
				err = s.applyToCat(tx, actorID, cat, report.Reason, upheld)
			default:
				err = s.applyToUser(tx, actorID, *report.TargetUserID, report.Reason, upheld)
			}
			if err != nil {
				return err
			}
		}

		// Like SetRemoved, tell the writer of every content kind (reviews and
		// replies alike) when an upheld report removes it, and only when it was
		// visible until now.
		if upheld &&
			report.ContentID != nil &&
			content.Status == models.ContentStatusVisible {

			contentID := content.ID
			neighborhoodID := content.NeighborhoodID

			if err := s.notify(tx, models.Notification{
				UserID:         content.AuthorID,
				Kind:           "post_removed",
				ContentID:      &contentID,
				NeighborhoodID: &neighborhoodID,
				Text:           report.Reason,
			}); err != nil {
				return err
			}
		}

		now := s.Now()

		decidedReports, err := repository.DecideReports(tx, report, status, actorID, now)
		if err != nil {
			return mapDBError(err)
		}

		recipients := make(map[uint]struct{}, len(decidedReports))
		for _, decided := range decidedReports {
			recipients[decided.ReporterID] = struct{}{}
		}

		recipientIDs := make([]uint, 0, len(recipients))
		for id := range recipients {
			recipientIDs = append(recipientIDs, id)
		}

		sort.Slice(recipientIDs, func(i, j int) bool {
			return recipientIDs[i] < recipientIDs[j]
		})

		var neighborhoodID *uint
		var notificationText string

		if report.ContentID != nil {
			id := content.NeighborhoodID
			neighborhoodID = &id

			notificationText = content.Title
			if notificationText == "" {
				var neighborhood models.Neighborhood
				if err := tx.First(&neighborhood, id).Error; err != nil {
					return mapDBError(err)
				}
				notificationText = neighborhood.Name
			}
		} else if report.CatID != nil {
			neighborhoodID = &cat.NeighborhoodID
			notificationText = cat.Name
		} else if report.TargetUserID != nil {
			var target models.User
			if err := tx.Unscoped().First(&target, *report.TargetUserID).Error; err != nil {
				return mapDBError(err)
			}
			notificationText = target.DisplayName
		}

		for _, recipientID := range recipientIDs {
			if err := s.notify(tx, models.Notification{
				UserID:         recipientID,
				Kind:           action,
				ContentID:      nil,
				Text:           notificationText,
				NeighborhoodID: neighborhoodID,
			}); err != nil {
				return err
			}
		}

		if report.CatID != nil {
			action = "cat_report_dismissed"
			if upheld {
				action = "cat_hidden"
			}
			return s.logCat(tx, actorID, cat.OwnerID, action, cat.Name)
		}
		return s.logAction(tx, models.ModerationAction{
			ActorID:      actorID,
			Action:       action,
			ContentID:    report.ContentID,
			TargetUserID: report.TargetUserID,
			Reason:       report.Reason,
			CreatedAt:    now,
		})
	})
}

// applyToContent removes content after an upheld report, or shows it again.
// Content that its author deleted stays deleted.
func (s *Service) applyToContent(tx *gorm.DB, content models.Content, upheld bool) error {
	from, to := models.ContentStatusRemoved, models.ContentStatusVisible
	if upheld {
		from, to = to, from
	}
	if content.Status != from {
		return nil
	}
	return s.setContentStatus(tx, content, to)
}

// setContentStatus hides or shows a content item that lockContent locked. The
// stars and images of a removed review stay, so an admin can show it again.
func (s *Service) setContentStatus(tx *gorm.DB, content models.Content, status string) error {
	if err := tx.Model(&models.Content{}).Where("id = ?", content.ID).
		UpdateColumns(map[string]any{"status": status, "updated_at": s.Now()}).Error; err != nil {
		return mapDBError(err)
	}
	rated, err := repository.HasStars(tx, content.ID)
	if err != nil {
		return mapDBError(err)
	}
	if !rated {
		return nil
	}
	return s.recalculate(tx, content.NeighborhoodID)
}

// applyToCat hides a cat after an upheld report, or shows it again. Without
// anything to change it does nothing.
func (s *Service) applyToCat(tx *gorm.DB, actorID uint, cat repository.CatRow, reason string, upheld bool) error {
	if upheld == (cat.HiddenReason != nil) {
		return nil
	}
	if upheld {
		return s.hideCat(tx, actorID, cat, reason)
	}
	return s.showCat(tx, actorID, cat)
}

// applyToUser bans a person after an upheld report, or lifts their ban. Without
// anything to change it does nothing.
func (s *Service) applyToUser(tx *gorm.DB, actorID, userID uint, reason string, upheld bool) error {
	if _, err := repository.GetUserByID(tx, userID); err != nil {
		return mapDBError(err)
	}
	ban, err := repository.GetActiveBan(tx, userID, s.Now())
	if err != nil {
		return mapDBError(err)
	}
	if upheld == (ban != nil) {
		return nil
	}
	if upheld {
		_, err = s.banUser(tx, actorID, userID, reason)
		return err
	}
	return s.liftBan(tx, actorID, ban.ID)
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
		content, err := lockContent(tx, contentID)
		if err != nil {
			return err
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

		if err := s.setContentStatus(tx, content, status); err != nil {
			return err
		}

		var targetUserID *uint
		if removed {
			targetUserID = &content.AuthorID

			contentID := content.ID
			neighborhoodID := content.NeighborhoodID

			if err := s.notify(tx, models.Notification{
				UserID:         content.AuthorID,
				Kind:           "post_removed",
				ContentID:      &contentID,
				NeighborhoodID: &neighborhoodID,
				Text:           reason,
			}); err != nil {
				return err
			}
		}

		return s.logAction(tx, models.ModerationAction{
			ActorID:      actorID,
			Action:       action,
			ContentID:    &content.ID,
			TargetUserID: targetUserID,
			Reason:       reason,
			CreatedAt:    s.Now(),
		})
	})
}

func (s *Service) Ban(actorID, userID uint, reason string) (*models.Ban, error) {
	if actorID == 0 || userID == 0 || !validText(reason) {
		return nil, ErrInvalid
	}

	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > 300 {
		return nil, ErrInvalid
	}

	var ban *models.Ban

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var err error
		ban, err = s.banUser(tx, actorID, userID, reason)
		return err
	})
	if err != nil {
		return nil, err
	}

	return ban, nil
}

// banUser bans a person inside a transaction. The reason must be checked before.
func (s *Service) banUser(tx *gorm.DB, actorID, userID uint, reason string) (*models.Ban, error) {
	if actorID == userID {
		return nil, ErrNotAllowed
	}

	if err := s.can(tx, actorID, PermUsersBan, nil); err != nil {
		return nil, err
	}

	if err := repository.LockUserModeration(tx, userID); err != nil {
		return nil, mapDBError(err)
	}

	target, err := repository.GetBanTarget(tx, userID)
	if err != nil {
		return nil, mapDBError(err)
	}

	if target.IsOwner != nil && *target.IsOwner {
		return nil, ErrNotAllowed
	}

	var actor models.User
	if err := tx.First(&actor, actorID).Error; err != nil {
		return nil, mapDBError(err)
	}

	if target.IsAdmin && (actor.IsOwner == nil || !*actor.IsOwner) {
		return nil, ErrNotAllowed
	}

	now := s.Now()

	active, err := repository.HasActiveBan(tx, userID, now)
	if err != nil {
		return nil, mapDBError(err)
	}
	if active {
		return nil, ErrConflict
	}

	previous, err := repository.CountUnliftedBans(tx, userID)
	if err != nil {
		return nil, mapDBError(err)
	}

	baseDays, err := s.setting(tx, "ban_base_days")
	if err != nil {
		return nil, err
	}

	maxTimed, err := s.setting(tx, "max_timed_bans")
	if err != nil {
		return nil, err
	}

	if math.IsNaN(baseDays) || math.IsInf(baseDays, 0) ||
		math.IsNaN(maxTimed) || math.IsInf(maxTimed, 0) ||
		baseDays <= 0 || maxTimed <= 0 ||
		baseDays != math.Trunc(baseDays) ||
		maxTimed != math.Trunc(maxTimed) {
		return nil, ErrInvalid
	}

	var endsAt *time.Time

	length, permanent := scoring.BanLength(int(previous)+1, int(baseDays), int(maxTimed))
	if !permanent {
		end := now.Add(length)
		endsAt = &end
	}

	// Take the locks before the ban points at two users.
	rated, err := repository.ListRatedNeighborhoodIDsByUser(tx, userID)
	if err != nil {
		return nil, mapDBError(err)
	}
	if err := lockForScores(tx, rated); err != nil {
		return nil, err
	}

	created := &models.Ban{
		UserID:     userID,
		IssuedByID: actorID,
		Reason:     reason,
		StartsAt:   now,
		EndsAt:     endsAt,
	}

	if err := repository.CreateBan(tx, created); err != nil {
		return nil, mapDBError(err)
	}

	if err := s.recalculateAll(tx, rated); err != nil {
		return nil, err
	}

	if err := s.logAction(tx, models.ModerationAction{
		ActorID:      actorID,
		Action:       "user_banned",
		TargetUserID: &userID,
		Reason:       reason,
		CreatedAt:    now,
	}); err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) LiftBan(actorID, banID uint) error {
	if actorID == 0 || banID == 0 {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		return s.liftBan(tx, actorID, banID)
	})
}

// liftBan lifts a ban inside a transaction.
func (s *Service) liftBan(tx *gorm.DB, actorID, banID uint) error {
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

	if err := s.recalculateForUser(tx, ban.UserID); err != nil {
		return err
	}

	return s.logAction(tx, models.ModerationAction{
		ActorID:      actorID,
		Action:       "ban_lifted",
		TargetUserID: &ban.UserID,
		Reason:       "Ban lifted",
		CreatedAt:    now,
	})
}

// recalculateForUser recalculates where a person wrote reviews with stars. The
// caller holds LockUserModeration, so they cannot rate another place meanwhile.
func (s *Service) recalculateForUser(tx *gorm.DB, userID uint) error {
	ids, err := repository.ListRatedNeighborhoodIDsByUser(tx, userID)
	if err != nil {
		return mapDBError(err)
	}
	return s.recalculateAll(tx, ids)
}

// RefreshEndedBans makes the reviews of people count again whose ban ended by
// itself. A ban that fails does not stop the others, and is tried again at the
// next call.
func (s *Service) RefreshEndedBans() error {
	now := s.Now()
	bans, err := repository.ListEndedBans(s.DB, now)
	if err != nil {
		return mapDBError(err)
	}

	var failed []error
	for _, ban := range bans {
		if err := s.refreshEndedBan(ban, now); err != nil {
			failed = append(failed, fmt.Errorf("ban %d: %w", ban.ID, err))
		}
	}
	return errors.Join(failed...)
}

func (s *Service) refreshEndedBan(ban models.Ban, now time.Time) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		// The same locks in the same order as for a review or a ban.
		if err := repository.LockUserModeration(tx, ban.UserID); err != nil {
			return mapDBError(err)
		}

		// Another server may have done it in the meantime.
		waiting, err := repository.SetBanScoresRefreshed(tx, ban.ID, now)
		if err != nil {
			return mapDBError(err)
		}
		if !waiting {
			return nil
		}
		return s.recalculateForUser(tx, ban.UserID)
	})
}

// Stats holds platform-wide or city-scoped administration counts.
type Stats struct {
	// RatedReviews is how many of the Reviews have stars.
	Users, Reviews, RatedReviews, OpenReports int64
	ScoreDistribution                         map[int]int64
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

// AdminUsers returns one page of users for an admin with users.view, and the
// total number of matching users. Status is "", "banned" (currently banned) or
// "admins" (the owner and active admins).
func (s *Service) AdminUsers(actorID uint, query, status string, limit, offset int) ([]AdminUser, int, error) {
	if (status != "" && status != "banned" && status != "admins") || offset < 0 {
		return nil, 0, ErrInvalid
	}

	users, err := s.SearchUsers(actorID, query, 0, 0)
	if err != nil {
		return nil, 0, err
	}

	// The admin list matches display names only, even though SearchUsers also
	// matches emails.
	needle := strings.ToLower(strings.TrimSpace(query))
	if needle != "" {
		named := make([]models.User, 0, len(users))
		for _, user := range users {
			if strings.Contains(strings.ToLower(user.DisplayName), needle) {
				named = append(named, user)
			}
		}
		users = named
	}

	if status != "" {
		bans := map[uint]models.Ban{}
		if status == "banned" {
			ids := make([]uint, len(users))
			for i, user := range users {
				ids[i] = user.ID
			}
			bans, err = repository.ActiveBansByUser(s.DB, ids, s.Now())
			if err != nil {
				return nil, 0, mapDBError(err)
			}
		}
		kept := make([]models.User, 0, len(users))
		for _, user := range users {
			if status == "banned" {
				if _, ok := bans[user.ID]; ok {
					kept = append(kept, user)
				}
			} else if roleOf(user) != RoleUser {
				kept = append(kept, user)
			}
		}
		users = kept
	}

	total := len(users)
	page := []models.User{}
	if offset < total {
		page = users[offset:min(offset+pageLimit(limit), total)]
	}
	ids := make([]uint, len(page))
	for i, user := range page {
		ids[i] = user.ID
	}
	byID, err := s.adminUsers(ids)
	if err != nil {
		return nil, 0, err
	}
	items := make([]AdminUser, 0, len(page))
	for _, user := range page {
		if item, ok := byID[user.ID]; ok {
			items = append(items, item)
		}
	}
	return items, total, nil
}

// AdminUser returns one user as admins see them. Missing or deleted accounts
// give ErrNotFound. Permission for the action belongs to the caller.
func (s *Service) AdminUser(userID uint) (AdminUser, error) {
	if userID == 0 {
		return AdminUser{}, ErrInvalid
	}
	byID, err := s.adminUsers([]uint{userID})
	if err != nil {
		return AdminUser{}, err
	}
	item, ok := byID[userID]
	if !ok {
		return AdminUser{}, ErrNotFound
	}
	return item, nil
}

// ActiveBanOf returns the active ban of a user for an admin with users.ban, for
// lifting it. Only the owner may lift an admin's ban. Users without an active
// ban give ErrNotFound.
func (s *Service) ActiveBanOf(actorID, userID uint) (*models.Ban, error) {
	if actorID == 0 || userID == 0 {
		return nil, ErrInvalid
	}
	if err := s.can(s.DB, actorID, PermUsersBan, nil); err != nil {
		return nil, err
	}
	target, err := repository.GetBanTarget(s.DB, userID)
	if err != nil {
		return nil, mapDBError(err)
	}
	actor, err := repository.GetUserByID(s.DB, actorID)
	if err != nil {
		return nil, mapDBError(err)
	}
	if target.IsAdmin && (actor.IsOwner == nil || !*actor.IsOwner) {
		return nil, ErrNotAllowed
	}
	ban, err := repository.GetActiveBan(s.DB, userID, s.Now())
	if err != nil {
		return nil, mapDBError(err)
	}
	if ban == nil {
		return nil, ErrNotFound
	}
	return ban, nil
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

		ratedReviews, err := repository.CountRatedReviews(tx, cityID)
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
			Reviews:           reviews,
			RatedReviews:      ratedReviews,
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
// min_ratings in scoresOf); math.MaxInt32 is exactly representable as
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
		"ban_base_days",
		"max_timed_bans",
		"min_karma_to_apply":
		return true, true
	default:
		return false, false
	}
}

// Settings returns every scoring setting, by key. Requires settings.manage.
func (s *Service) Settings(actorID uint) ([]models.ScoringSetting, error) {
	if err := s.can(s.DB, actorID, PermSettingsManage, nil); err != nil {
		return nil, err
	}
	settings, err := repository.ListScoringSettings(s.DB)
	return settings, mapDBError(err)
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

		// Lock every place first: a vote that runs now still has the old value.
		rated, err := repository.ListRatedNeighborhoodIDs(tx)
		if err != nil {
			return mapDBError(err)
		}
		if err := s.recalculateAll(tx, rated); err != nil {
			return err
		}

		return s.logAction(tx, models.ModerationAction{
			ActorID:   actorID,
			Action:    "setting_updated",
			Reason:    fmt.Sprintf("Updated setting %s from %g to %g", key, oldValue, value),
			CreatedAt: now,
		})
	})
}
