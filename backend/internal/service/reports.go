package service

import (
	"strings"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

// scopeOf returns the cities where somebody may use a permission. Without any
// city it returns ErrNotAllowed.
func (s *Service) scopeOf(actorID uint, permission string) (repository.CityScope, error) {
	access, err := s.Access(actorID)
	if err != nil {
		return repository.CityScope{}, err
	}
	scope := repository.CityScope{All: access.HasPermission(permission)}
	for _, grant := range access.Permissions {
		if grant.Key == permission && grant.CityID != nil {
			scope.IDs = append(scope.IDs, *grant.CityID)
		}
	}
	if !scope.All && len(scope.IDs) == 0 {
		return repository.CityScope{}, ErrNotAllowed
	}
	return scope, nil
}

// hideAbout returns whose reports an actor must not see: their own, because the
// reported person never learns who reported them. The owner sees all, because
// nobody else may be there to decide. The result is 0 then.
func (s *Service) hideAbout(tx *gorm.DB, actorID uint) (uint, error) {
	var actor models.User
	if err := tx.First(&actor, actorID).Error; err != nil {
		return 0, mapDBError(err)
	}
	if roleOf(actor) == RoleOwner {
		return 0, nil
	}
	return actorID, nil
}

// Overview holds the counts on the first page of the admin area.
type Overview struct {
	OpenReports, PendingApplications, OpenNeighborhoods, BannedUsers int64
}

// Overview counts in the cities where the actor has stats.view. Applications
// and bans belong to no city.
func (s *Service) Overview(actorID uint) (Overview, error) {
	scope, err := s.scopeOf(actorID, PermStatsView)
	if err != nil {
		return Overview{}, err
	}
	hidden, err := s.hideAbout(s.DB, actorID)
	if err != nil {
		return Overview{}, err
	}
	var overview Overview
	if overview.OpenReports, err = repository.CountReports(s.DB, repository.ReportFilter{Scope: scope, HideAbout: hidden}); err != nil {
		return Overview{}, mapDBError(err)
	}
	if overview.PendingApplications, err = repository.CountPendingApplications(s.DB); err != nil {
		return Overview{}, mapDBError(err)
	}
	if overview.OpenNeighborhoods, err = repository.CountOpenNeighborhoods(s.DB, scope); err != nil {
		return Overview{}, mapDBError(err)
	}
	if overview.BannedUsers, err = repository.CountBannedUsers(s.DB, s.Now()); err != nil {
		return Overview{}, mapDBError(err)
	}
	return overview, nil
}

// activityNames says how the admin area calls the actions of the moderation
// log. It leaves out the other actions.
var activityNames = map[string]string{
	"content_removed":      "removed",
	"content_restored":     "restored",
	"report_upheld":        "removed",
	"report_dismissed":     "dismissed",
	"user_banned":          "banned",
	"ban_lifted":           "unbanned",
	"admin_removed":        "removed_admin",
	"neighborhood_opened":  "opened",
	"neighborhood_locked":  "locked",
	"neighborhood_added":   "added",
	"neighborhood_renamed": "renamed_place",
	"neighborhood_deleted": "deleted",
	"city_opened":          "opened",
	"city_locked":          "locked",
	"city_added":           "added",
	"city_renamed":         "renamed_place",
	"city_deleted":         "deleted",
	"cat_changed":          "changed",
	"cat_hidden":           "hidden",
	"cat_shown":            "shown",
	"cat_report_dismissed": "dismissed",
	"donation_deleted":     "deleted_donation",
}

const activityLimit = 8

// Activity returns the latest moderation actions. Actions on a review or comment show only
// in the cities where the actor has stats.view.
func (s *Service) Activity(actorID uint) ([]repository.ActivityRow, error) {
	scope, err := s.scopeOf(actorID, PermStatsView)
	if err != nil {
		return nil, err
	}
	actions := make([]string, 0, len(activityNames))
	for action := range activityNames {
		actions = append(actions, action)
	}
	rows, err := repository.ListActivity(s.DB, scope, actions, activityLimit)
	if err != nil {
		return nil, mapDBError(err)
	}
	for i := range rows {
		rows[i].Action = activityNames[rows[i].Action]
		if rows[i].ContentID != nil {
			rows[i].Target = contentLabel(rows[i].Target, rows[i].ContentBody, rows[i].NeighborhoodName)
		}
	}
	return rows, nil
}

// AdminUser is a user as admins see them.
type AdminUser struct {
	User              models.User
	ContributionCount int
	Role              Role
	Ban               *models.Ban
}

// adminUsers returns these users by ID. Deleted accounts are absent.
func (s *Service) adminUsers(ids []uint) (map[uint]AdminUser, error) {
	users, err := repository.ListUsersByID(s.DB, ids)
	if err != nil {
		return nil, mapDBError(err)
	}
	counts, err := repository.CountOpenCityContentByUsers(s.DB, ids)
	if err != nil {
		return nil, mapDBError(err)
	}
	bans, err := repository.ActiveBansByUser(s.DB, ids, s.Now())
	if err != nil {
		return nil, mapDBError(err)
	}
	result := make(map[uint]AdminUser, len(users))
	for _, user := range users {
		found := AdminUser{User: user, ContributionCount: counts[user.ID], Role: roleOf(user)}
		if ban, ok := bans[user.ID]; ok {
			found.Ban = &ban
		}
		result[user.ID] = found
	}
	return result, nil
}

// ReportQuery says which reports an admin wants to see.
type ReportQuery struct {
	// Status is open or decided. Empty means open.
	Status string
	// Kind is post, cat or user. Empty means every kind.
	Kind          string
	Search        string
	Limit, Offset int
}

// ReportItem is a report with what it is about: Content, User or Cat.
type ReportItem struct {
	Report repository.ReportRow
	// OpenReports counts the open reports about the same thing, this one included.
	OpenReports int
	// Content keeps its text and author when an admin removed it. The author of
	// an anonymous review stays hidden.
	Content *ContentItem
	User    *AdminUser
	Cat     *AdminCat
}

// Reports returns one page of the reports that the actor may review, and the
// total number of them.
func (s *Service) Reports(actorID uint, q ReportQuery) ([]ReportItem, int, error) {
	scope, err := s.scopeOf(actorID, PermReportsReview)
	if err != nil {
		return nil, 0, err
	}
	switch q.Status {
	case "", "open", "decided":
	default:
		return nil, 0, ErrInvalid
	}
	switch q.Kind {
	case "", "post", "cat", "user":
	default:
		return nil, 0, ErrInvalid
	}
	if q.Offset < 0 || !validText(q.Search) {
		return nil, 0, ErrInvalid
	}

	hidden, err := s.hideAbout(s.DB, actorID)
	if err != nil {
		return nil, 0, err
	}
	filter := repository.ReportFilter{
		HideAbout: hidden,
		Scope:     scope,
		Decided:   q.Status == "decided",
		Kind:      q.Kind,
		Search:    strings.TrimSpace(q.Search),
	}
	total, err := repository.CountReports(s.DB, filter)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	rows, err := repository.ListReports(s.DB, filter, pageLimit(q.Limit), q.Offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}

	var contentIDs, userIDs, catIDs []uint
	for _, row := range rows {
		switch {
		case row.ContentID != nil:
			contentIDs = append(contentIDs, *row.ContentID)
		case row.CatID != nil:
			catIDs = append(catIDs, *row.CatID)
		default:
			userIDs = append(userIDs, *row.TargetUserID)
		}
	}
	contentRows, err := repository.ListContentRows(s.DB, contentIDs)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	contents, err := s.contentItemsFor(contentRows, actorID, true)
	if err != nil {
		return nil, 0, err
	}
	contentByID := make(map[uint]ContentItem, len(contents))
	for _, content := range contents {
		contentByID[content.Content.ID] = content
	}
	users, err := s.adminUsers(userIDs)
	if err != nil {
		return nil, 0, err
	}

	cats, err := adminCatsByID(s.DB, catIDs)
	if err != nil {
		return nil, 0, err
	}

	openAboutContent, err := repository.CountOpenReportsAbout(s.DB, "content_id", contentIDs)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	openAboutUser, err := repository.CountOpenReportsAbout(s.DB, "target_user_id", userIDs)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	openAboutCat, err := repository.CountOpenReportsAbout(s.DB, "cat_id", catIDs)
	if err != nil {
		return nil, 0, mapDBError(err)
	}

	items := make([]ReportItem, 0, len(rows))
	for _, row := range rows {
		item := ReportItem{Report: row}
		switch {
		case row.ContentID != nil:
			item.OpenReports = openAboutContent[*row.ContentID]
			if content, ok := contentByID[*row.ContentID]; ok {
				item.Content = &content
			}
		case row.CatID != nil:
			item.OpenReports = openAboutCat[*row.CatID]
			if cat, ok := cats[*row.CatID]; ok {
				item.Cat = &cat
			}
		default:
			item.OpenReports = openAboutUser[*row.TargetUserID]
			if user, ok := users[*row.TargetUserID]; ok {
				item.User = &user
			}
		}
		items = append(items, item)
	}
	return items, int(total), nil
}
