package repository

import (
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

func GetAdminApplicantForUpdate(tx *gorm.DB, userID uint) (models.User, error) {
	var user models.User

	err := tx.Clauses(clause.Locking{
		Strength: "NO KEY UPDATE",
	}).First(&user, userID).Error

	return user, err
}

func HasPendingAdminApplication(tx *gorm.DB, userID uint) (bool, error) {
	var count int64

	err := tx.Model(&models.AdminApplication{}).
		Where("user_id = ? AND status = ?", userID, "pending").
		Count(&count).Error

	return count > 0, err
}

func CreateAdminApplication(tx *gorm.DB, application *models.AdminApplication) error {
	return tx.Create(application).Error
}

func ListPendingAdminApplications(tx *gorm.DB) ([]models.AdminApplication, error) {
	var applications []models.AdminApplication

	err := tx.
		Where("status = ?", "pending").
		Order("created_at ASC, id ASC").
		Find(&applications).Error

	return applications, err
}

func GetAdminApplicationForUpdate(tx *gorm.DB, applicationID uint) (models.AdminApplication, error) {
	var application models.AdminApplication

	err := tx.Clauses(clause.Locking{
		Strength: "NO KEY UPDATE",
	}).
		First(&application, applicationID).Error

	return application, err
}

func UpdateAdminApplicationDecision(
	tx *gorm.DB,
	applicationID uint,
	status string,
	actorID uint,
	decidedAt time.Time,
) error {
	result := tx.Model(&models.AdminApplication{}).
		Where("id = ? AND status = ?", applicationID, "pending").
		Updates(map[string]any{
			"status":        status,
			"decided_by_id": actorID,
			"decided_at":    decidedAt,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func ApproveAdminUser(tx *gorm.DB, userID, actorID uint, now time.Time) error {
	result := tx.Model(&models.User{}).
		Where("id = ? AND is_admin = false", userID).
		Updates(map[string]any{
			"is_admin":        true,
			"removed_at":      nil,
			"appointed_by_id": actorID,
			"appointed_at":    now,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func GetAdminTargetForUpdate(tx *gorm.DB, adminID uint) (models.User, error) {
	var user models.User

	err := tx.Clauses(clause.Locking{
		Strength: "NO KEY UPDATE",
	}).
		First(&user, adminID).Error

	return user, err
}

func GetAdminPermission(tx *gorm.DB, key string) (models.Permission, error) {
	var permission models.Permission

	err := tx.Where("key = ?", key).
		First(&permission).Error

	return permission, err
}

func HasActiveAdminGrant(
	tx *gorm.DB,
	adminID uint,
	permissionID uint,
	cityID *uint,
) (bool, error) {
	var count int64

	query := tx.Model(&models.AdminGrant{}).
		Where(
			"admin_id = ? AND permission_id = ? AND revoked_at IS NULL",
			adminID,
			permissionID,
		)

	if cityID == nil {
		query = query.Where("city_id IS NULL")
	} else {
		query = query.Where("city_id = ?", *cityID)
	}

	err := query.Count(&count).Error
	return count > 0, err
}

func CreateAdminGrant(tx *gorm.DB, grant *models.AdminGrant) error {
	return tx.Create(grant).Error
}

func GetAdminGrantForUpdate(tx *gorm.DB, grantID uint) (models.AdminGrant, error) {
	var grant models.AdminGrant

	err := tx.Clauses(clause.Locking{
		Strength: "UPDATE",
	}).
		First(&grant, grantID).Error

	return grant, err
}

func RevokeAdminGrant(tx *gorm.DB, grantID uint, now time.Time) error {
	result := tx.Model(&models.AdminGrant{}).
		Where("id = ? AND revoked_at IS NULL", grantID).
		Update("revoked_at", now)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func GetAdminPermissionByID(tx *gorm.DB, permissionID uint) (models.Permission, error) {
	var permission models.Permission

	err := tx.First(&permission, permissionID).Error

	return permission, err
}

func MarkAdminRemoved(tx *gorm.DB, adminID uint, now time.Time) error {
	result := tx.Model(&models.User{}).
		Where(
			"id = ? AND is_admin = ? AND removed_at IS NULL",
			adminID,
			true,
		).
		Updates(map[string]any{
			"is_admin":   false,
			"removed_at": now,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func RevokeAllAdminGrants(tx *gorm.DB, adminID uint, now time.Time) error {
	return tx.Model(&models.AdminGrant{}).
		Where("admin_id = ? AND revoked_at IS NULL", adminID).
		Update("revoked_at", now).Error
}

func ListActiveAdminGrantsForUpdate(tx *gorm.DB, adminID uint) ([]models.AdminGrant, error) {
	var grants []models.AdminGrant

	err := tx.Clauses(clause.Locking{
		Strength: "UPDATE",
	}).
		Where("admin_id = ? AND revoked_at IS NULL", adminID).
		Order("id ASC").
		Find(&grants).Error

	return grants, err
}

func ListActiveAdminGrants(tx *gorm.DB, adminID uint) ([]models.AdminGrant, error) {
	var grants []models.AdminGrant

	err := tx.
		Where("admin_id = ? AND revoked_at IS NULL", adminID).
		Order("id ASC").
		Find(&grants).Error

	return grants, err
}

// LatestApplicationStatus returns the status of the newest application of a
// user, or nil when they never applied.
func LatestApplicationStatus(tx *gorm.DB, userID uint) (*string, error) {
	var statuses []string
	err := tx.Model(&models.AdminApplication{}).
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Limit(1).
		Pluck("status", &statuses).Error
	if err != nil || len(statuses) == 0 {
		return nil, err
	}
	return &statuses[0], nil
}

// ListActiveAdminIDs returns the owner and every active admin, by ID.
func ListActiveAdminIDs(tx *gorm.DB) ([]uint, error) {
	ids := []uint{}
	err := tx.Model(&models.User{}).
		Where("is_admin = ? AND removed_at IS NULL", true).
		Order("id ASC").Pluck("id", &ids).Error
	return ids, err
}

// HeldGrant is an active grant with its permission key and city slug.
type HeldGrant struct {
	ID       uint
	AdminID  uint
	Key      string
	CityID   *uint
	CitySlug *string
}

// ListHeldGrants returns the active grants of these admins, by ID.
func ListHeldGrants(tx *gorm.DB, adminIDs []uint) ([]HeldGrant, error) {
	grants := []HeldGrant{}
	err := tx.Table("admin_grants AS g").
		Select("g.id, g.admin_id, permissions.key, g.city_id, cities.slug AS city_slug").
		Joins("JOIN permissions ON permissions.id = g.permission_id").
		Joins("LEFT JOIN cities ON cities.id = g.city_id").
		Where("g.admin_id IN ? AND g.revoked_at IS NULL", adminIDs).
		Order("g.id ASC").Scan(&grants).Error
	return grants, err
}
