package repository

import (
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GetReportContent(tx *gorm.DB, contentID uint) (models.Content, error) {
	var content models.Content

	err := tx.First(&content, contentID).Error

	return content, err
}

// HasReport reports whether this reporter already reported the same thing as
// report, whatever was decided about it.
func HasReport(tx *gorm.DB, report *models.Report) (bool, error) {
	var count int64

	err := tx.Model(&models.Report{}).
		Where(
			"reporter_id = ? AND content_id IS NOT DISTINCT FROM ? AND target_user_id IS NOT DISTINCT FROM ?",
			report.ReporterID,
			report.ContentID,
			report.TargetUserID,
		).
		Count(&count).Error

	return count > 0, err
}

func CreateReport(tx *gorm.DB, report *models.Report) error {
	return tx.Create(report).Error
}

func ListOpenReports(tx *gorm.DB, cityID uint) ([]models.Report, error) {
	reports := []models.Report{}

	err := tx.Model(&models.Report{}).
		Joins("JOIN contents ON contents.id = reports.content_id").
		Joins("JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
		Where("neighborhoods.city_id = ? AND reports.status = ?", cityID, "open").
		Order("reports.created_at ASC, reports.id ASC").
		Find(&reports).Error

	return reports, err
}

func GetReportForUpdate(tx *gorm.DB, reportID uint) (models.Report, error) {
	var report models.Report

	err := tx.Clauses(clause.Locking{
		Strength: "UPDATE",
	}).First(&report, reportID).Error

	return report, err
}

func GetModerationContentForUpdate(tx *gorm.DB, contentID uint) (models.Content, error) {
	var content models.Content

	err := tx.Clauses(clause.Locking{
		Strength: "UPDATE",
	}).First(&content, contentID).Error

	return content, err
}

func LockUserModeration(tx *gorm.DB, userID uint) error {
	return tx.Exec(
		"SELECT pg_advisory_xact_lock(?)",
		(int64(150015)<<32)|int64(userID),
	).Error
}

func HasActiveBan(tx *gorm.DB, userID uint, now time.Time) (bool, error) {
	var count int64

	err := tx.Model(&models.Ban{}).
		Where(
			"user_id = ? AND lifted_at IS NULL AND (ends_at IS NULL OR ends_at > ?)",
			userID,
			now,
		).
		Count(&count).Error

	return count > 0, err
}

// GetActiveBan returns the active ban of a user, or nil without one.
func GetActiveBan(tx *gorm.DB, userID uint, now time.Time) (*models.Ban, error) {
	var bans []models.Ban
	err := tx.Where("user_id = ? AND lifted_at IS NULL AND (ends_at IS NULL OR ends_at > ?)", userID, now).
		Order("id DESC").
		Limit(1).
		Find(&bans).Error
	if err != nil || len(bans) == 0 {
		return nil, err
	}
	return &bans[0], nil
}

func CountUnliftedBans(tx *gorm.DB, userID uint) (int64, error) {
	var count int64

	err := tx.Model(&models.Ban{}).
		Where("user_id = ? AND lifted_at IS NULL", userID).
		Count(&count).Error

	return count, err
}

func GetBanTarget(tx *gorm.DB, userID uint) (models.User, error) {
	var user models.User

	err := tx.First(&user, userID).Error

	return user, err
}

func CreateBan(tx *gorm.DB, ban *models.Ban) error {
	return tx.Create(ban).Error
}

func GetBan(tx *gorm.DB, banID uint) (models.Ban, error) {
	var ban models.Ban

	err := tx.First(&ban, banID).Error

	return ban, err
}

// endedBans finds the bans that ended by themselves and whose scores have not
// been refreshed since.
func endedBans(tx *gorm.DB, now time.Time) *gorm.DB {
	return tx.Model(&models.Ban{}).
		Where("lifted_at IS NULL AND ends_at <= ? AND scores_refreshed_at IS NULL", now)
}

// ListEndedBans returns every ban that waits for a refresh of the scores.
func ListEndedBans(tx *gorm.DB, now time.Time) ([]models.Ban, error) {
	var bans []models.Ban
	err := endedBans(tx, now).Order("id ASC").Find(&bans).Error
	return bans, err
}

// SetBanScoresRefreshed marks a ban that waits for a refresh of the scores. It
// reports false when the ban does not wait any more.
func SetBanScoresRefreshed(tx *gorm.DB, banID uint, now time.Time) (bool, error) {
	result := endedBans(tx, now).
		Where("id = ?", banID).
		Update("scores_refreshed_at", now)
	return result.RowsAffected > 0, result.Error
}

func SetBanLifted(tx *gorm.DB, banID uint, liftedAt time.Time) error {
	return tx.Model(&models.Ban{}).
		Where("id = ? AND lifted_at IS NULL", banID).
		Update("lifted_at", liftedAt).Error
}

func SearchUsers(tx *gorm.DB, query string, limit, offset int) ([]models.User, error) {
	users := []models.User{}

	db := tx.Model(&models.User{}).
		Omit("password_hash").
		Order("id ASC")

	if query != "" {
		like := "%" + escapeLike(query) + "%"
		db = db.Where(
			"email ILIKE ? ESCAPE '\\' OR display_name ILIKE ? ESCAPE '\\'",
			like, like,
		)
	}

	if limit > 0 {
		db = db.Limit(limit)
	}

	if offset > 0 {
		db = db.Offset(offset)
	}

	if err := db.Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

func CountAllUsers(tx *gorm.DB) (int64, error) {
	var count int64

	err := tx.Model(&models.User{}).Count(&count).Error

	return count, err
}

func CountCityActiveUsers(tx *gorm.DB, cityID uint) (int64, error) {
	var count int64

	err := tx.Raw(`
		SELECT COUNT(*) FROM (
			SELECT r.user_id
			FROM ratings r
			JOIN neighborhoods n ON n.id = r.neighborhood_id
			WHERE n.city_id = ?
			UNION
			SELECT c.author_id
			FROM contents c
			JOIN neighborhoods n ON n.id = c.neighborhood_id
			WHERE n.city_id = ?
		) active_users
	`, cityID, cityID).Scan(&count).Error

	return count, err
}

func CountRatings(tx *gorm.DB, cityID *uint) (int64, error) {
	query := tx.Model(&models.Rating{})

	if cityID != nil {
		query = query.
			Joins("JOIN neighborhoods ON neighborhoods.id = ratings.neighborhood_id").
			Where("neighborhoods.city_id = ?", *cityID)
	}

	var count int64
	err := query.Count(&count).Error

	return count, err
}

func CountReviews(tx *gorm.DB, cityID *uint) (int64, error) {
	query := tx.Model(&models.Content{}).
		Where("contents.kind = ? AND contents.status = ?",
			models.ContentKindReview, models.ContentStatusVisible)

	if cityID != nil {
		query = query.
			Joins("JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
			Where("neighborhoods.city_id = ?", *cityID)
	}

	var count int64
	err := query.Count(&count).Error

	return count, err
}

func CountOpenReportsForScope(tx *gorm.DB, cityID *uint) (int64, error) {
	query := tx.Model(&models.Report{}).Where("reports.status = ?", "open")

	if cityID != nil {
		query = query.
			Joins("JOIN contents ON contents.id = reports.content_id").
			Joins("JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
			Where("neighborhoods.city_id = ?", *cityID)
	}

	var count int64
	err := query.Count(&count).Error

	return count, err
}

func ListOverallScores(tx *gorm.DB, cityID *uint) ([]float64, error) {
	var scores []float64

	query := tx.Model(&models.NeighborhoodScore{}).
		Where("neighborhood_scores.overall IS NOT NULL")

	if cityID != nil {
		query = query.
			Joins("JOIN neighborhoods ON neighborhoods.id = neighborhood_scores.neighborhood_id").
			Where("neighborhoods.city_id = ?", *cityID)
	}

	err := query.Pluck("neighborhood_scores.overall", &scores).Error

	return scores, err
}

func ListAllNeighborhoodIDs(tx *gorm.DB) ([]uint, error) {
	var ids []uint

	err := tx.Model(&models.Neighborhood{}).
		Order("id ASC").
		Pluck("id", &ids).Error

	return ids, err
}

// ListScoringSettings returns every scoring setting ordered by key.
func ListScoringSettings(tx *gorm.DB) ([]models.ScoringSetting, error) {
	settings := []models.ScoringSetting{}
	err := tx.Order("key ASC").Find(&settings).Error
	return settings, err
}

func UpsertScoringSetting(
	tx *gorm.DB,
	key string,
	value float64,
	updatedAt time.Time,
) error {
	setting := models.ScoringSetting{
		Key:       key,
		Value:     value,
		UpdatedAt: updatedAt,
	}

	return tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"value",
			"updated_at",
		}),
	}).Create(&setting).Error
}
