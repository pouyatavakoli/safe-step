package repository

import (
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CityScope says in which cities somebody may do something.
type CityScope struct {
	// All means every city, now and later.
	All bool
	IDs []uint
}

// ReportFilter says which reports to list.
type ReportFilter struct {
	Scope CityScope
	// Decided lists the reports with a decision instead of the open ones.
	Decided bool
	// Kind is post, cat or user. Empty means every kind.
	Kind   string
	Search string
	// HideAbout leaves out the reports about this person, what they wrote and
	// their cats.
	// Zero leaves out nothing.
	HideAbout uint
}

// ReportRow is a report with the names of the people who sent and decided it.
type ReportRow struct {
	models.Report
	ReporterName    string
	ReporterDeleted bool
	// DecidedBy is nil while the report is open, and when that account is deleted.
	DecidedBy *string
}

// CountOpenReportsAbout returns how many open reports there are about each of
// these IDs. The column says what they are: content_id, target_user_id or cat_id.
func CountOpenReportsAbout(tx *gorm.DB, column string, ids []uint) (map[uint]int, error) {
	counts := make(map[uint]int, len(ids))
	if len(ids) == 0 {
		return counts, nil
	}
	var rows []struct {
		ID    uint
		Count int
	}
	about := clause.Column{Name: column}
	err := tx.Model(&models.Report{}).
		Select("? AS id, count(*) AS count", about).
		Where("status = ? AND ? IN ?", "open", about, ids).
		Group(column).
		Scan(&rows).Error
	for _, row := range rows {
		counts[row.ID] = row.Count
	}
	return counts, err
}

// reportScope starts a query over the reports that match filter. A report about
// a person needs every city, and disappears when that account is deleted.
func reportScope(tx *gorm.DB, filter ReportFilter) *gorm.DB {
	query := tx.Table("reports").
		Joins("JOIN users AS reporters ON reporters.id = reports.reporter_id").
		Joins("LEFT JOIN users AS deciders ON deciders.id = reports.resolved_by_id").
		Joins("LEFT JOIN users AS targets ON targets.id = reports.target_user_id").
		Joins("LEFT JOIN contents ON contents.id = reports.content_id").
		Joins("LEFT JOIN cats ON cats.id = reports.cat_id").
		Joins("LEFT JOIN neighborhoods ON neighborhoods.id = COALESCE(contents.neighborhood_id, cats.neighborhood_id)").
		Joins("LEFT JOIN cities ON cities.id = neighborhoods.city_id").
		Where("(reports.target_user_id IS NULL OR targets.deleted_at IS NULL)")
	if !filter.Scope.All {
		query = query.Where("neighborhoods.city_id IN ?", filter.Scope.IDs)
	}
	if filter.HideAbout != 0 {
		query = query.Where(`reports.target_user_id IS DISTINCT FROM ? AND contents.author_id IS DISTINCT FROM ?
			AND cats.owner_id IS DISTINCT FROM ?`, filter.HideAbout, filter.HideAbout, filter.HideAbout)
	}
	if filter.Decided {
		query = query.Where("reports.status != ?", "open")
	} else {
		query = query.Where("reports.status = ?", "open")
	}
	switch filter.Kind {
	case "post":
		query = query.Where("reports.content_id IS NOT NULL")
	case "user":
		query = query.Where("reports.target_user_id IS NOT NULL")
	case "cat":
		query = query.Where("reports.cat_id IS NOT NULL")
	}
	if filter.Search != "" {
		query = query.Where(`concat_ws(chr(10), contents.title, contents.body, targets.display_name, cats.name, reports.reason,
			reports.details, reporters.display_name, neighborhoods.name, cities.name) ILIKE ? ESCAPE '\'`,
			"%"+escapeLike(filter.Search)+"%")
	}
	return query
}

// CountReports returns how many reports match filter.
func CountReports(tx *gorm.DB, filter ReportFilter) (int64, error) {
	var total int64
	err := reportScope(tx, filter).Count(&total).Error
	return total, err
}

// ListReports returns one page of the reports that match filter. Open reports
// start with the newest one, and decided ones with the latest decision.
func ListReports(tx *gorm.DB, filter ReportFilter, limit, offset int) ([]ReportRow, error) {
	order := "reports.created_at DESC, reports.id DESC"
	if filter.Decided {
		order = "reports.resolved_at DESC, reports.id DESC"
	}
	rows := []ReportRow{}
	err := reportScope(tx, filter).
		Select(`reports.*, reporters.display_name AS reporter_name,
			reporters.deleted_at IS NOT NULL AS reporter_deleted,
			NULLIF(deciders.display_name, '') AS decided_by`).
		Order(order).Limit(limit).Offset(offset).
		Scan(&rows).Error
	return rows, err
}

// DecideReports stores a decision on a report. When it is upheld, that also
// answers the other open reports about the same thing.
func DecideReports(tx *gorm.DB, report models.Report, status string, actorID uint, now time.Time) ([]models.Report, error) {
	reports := make([]models.Report, 0)

	query := tx.Model(&reports).Clauses(clause.Returning{})

	if status == "upheld" && report.Status == "open" {
		query = query.Where(`id = ? OR (status = 'open' AND content_id IS NOT DISTINCT FROM ?
			AND target_user_id IS NOT DISTINCT FROM ? AND cat_id IS NOT DISTINCT FROM ?)`,
			report.ID, report.ContentID, report.TargetUserID, report.CatID)
	} else {
		query = query.Where("id = ?", report.ID)
	}

	err := query.Updates(map[string]any{
		"status":         status,
		"resolved_by_id": actorID,
		"resolved_at":    now,
	}).Error

	return reports, err
}

// ActivityRow is one entry of the moderation log. The slugs are nil when it has
// no single place (such as a user, a batch of places or a whole city). For a
// content item, Target is its title and ContentBody the start of its text, both
// maybe empty, and NeighborhoodName is where it is.
type ActivityRow struct {
	ID               uint
	Actor            string
	Action           string
	ContentID        *uint
	Target           string
	ContentBody      string
	NeighborhoodName string
	CitySlug         *string
	NeighborhoodSlug *string
	CreatedAt        time.Time
}

// ListActivity returns the newest entries with one of these actions. Entries
// about a content item must be in scope, and never say who wrote it. Upholding a
// report about a person has its own entry for the ban.
// Actions on places, cats and donations keep their target label in reason. Single-neighborhood place
// actions carry that neighborhood as place and are limited to the admin's cities
// like content entries; batch and whole-city actions, and those on
// cats and donations, have no single place and are
// visible in every scope, as in the sample handler.
func ListActivity(tx *gorm.DB, scope CityScope, actions []string, limit int) ([]ActivityRow, error) {
	query := tx.Table("moderation_actions AS m").
		Select(`m.id, actors.display_name AS actor, m.action, m.content_id,
			CASE WHEN m.action LIKE 'neighborhood\_%' OR m.action LIKE 'city\_%'
				OR m.action LIKE 'cat\_%' OR m.action = 'donation_deleted'
				THEN m.reason
				WHEN m.content_id IS NOT NULL THEN contents.title
				ELSE targets.display_name
			END AS target,
			COALESCE(left(contents.body, 1000), '') AS content_body,
			COALESCE(neighborhoods.name, '') AS neighborhood_name,
			COALESCE(cities.slug, CASE WHEN m.neighborhood_id IS NOT NULL THEN place_cities.slug END) AS city_slug,
			COALESCE(neighborhoods.slug, place_neighborhoods.slug) AS neighborhood_slug, m.created_at`).
		Joins("JOIN users AS actors ON actors.id = m.actor_id").
		Joins("LEFT JOIN users AS targets ON targets.id = m.target_user_id").
		Joins("LEFT JOIN contents ON contents.id = m.content_id").
		Joins("LEFT JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
		Joins("LEFT JOIN cities ON cities.id = neighborhoods.city_id").
		Joins("LEFT JOIN neighborhoods AS place_neighborhoods ON place_neighborhoods.id = m.neighborhood_id").
		Joins("LEFT JOIN cities AS place_cities ON place_cities.id = m.city_id").
		Where("m.action IN ? AND num_nonnulls(m.content_id, m.target_user_id, m.city_id) > 0", actions).
		Where("NOT (m.action = 'report_upheld' AND m.content_id IS NULL)")
	if !scope.All {
		query = query.Where(
			"(m.content_id IS NOT NULL AND neighborhoods.city_id IN ?) OR (m.content_id IS NULL AND (m.neighborhood_id IS NULL OR place_cities.id IN ?))",
			scope.IDs, scope.IDs,
		)
	}
	rows := []ActivityRow{}
	err := query.Order("m.created_at DESC, m.id DESC").Limit(limit).Scan(&rows).Error
	return rows, err
}

// CountPendingApplications returns how many admin applications wait for the owner.
func CountPendingApplications(tx *gorm.DB) (int64, error) {
	var count int64
	err := tx.Model(&models.AdminApplication{}).Where("status = ?", "pending").Count(&count).Error
	return count, err
}

// CountOpenNeighborhoods returns how many neighborhoods in scope are open.
func CountOpenNeighborhoods(tx *gorm.DB, scope CityScope) (int64, error) {
	query := tx.Model(&models.Neighborhood{}).
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Where("cities.status = ? AND neighborhoods.status = ?", "open", "open")
	if !scope.All {
		query = query.Where("cities.id IN ?", scope.IDs)
	}
	var count int64
	err := query.Count(&count).Error
	return count, err
}

// CountBannedUsers returns how many users have an active ban.
func CountBannedUsers(tx *gorm.DB, now time.Time) (int64, error) {
	var count int64
	err := tx.Model(&models.User{}).
		Where(`EXISTS (SELECT 1 FROM bans WHERE bans.user_id = users.id
			AND bans.lifted_at IS NULL AND (bans.ends_at IS NULL OR bans.ends_at > ?))`, now).
		Count(&count).Error
	return count, err
}

// ListUsersByID returns the users with these IDs, in no order.
func ListUsersByID(tx *gorm.DB, ids []uint) ([]models.User, error) {
	users := []models.User{}
	if len(ids) == 0 {
		return users, nil
	}
	err := tx.Omit("password_hash").Where("id IN ?", ids).Find(&users).Error
	return users, err
}

// ActiveBansByUser returns the active ban of each of these users who has one.
func ActiveBansByUser(tx *gorm.DB, ids []uint, now time.Time) (map[uint]models.Ban, error) {
	bans := map[uint]models.Ban{}
	if len(ids) == 0 {
		return bans, nil
	}
	var rows []models.Ban
	err := tx.Where("user_id IN ? AND lifted_at IS NULL AND (ends_at IS NULL OR ends_at > ?)", ids, now).
		Order("id ASC").
		Find(&rows).Error
	for _, ban := range rows {
		bans[ban.UserID] = ban
	}
	return bans, err
}
