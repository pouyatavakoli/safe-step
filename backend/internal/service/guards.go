package service

import (
	"errors"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

const (
	// City-scoped or global permissions
	PermNeighborhoodsManage = "neighborhoods.manage"
	PermContentModerate     = "content.moderate"
	PermReportsReview       = "reports.review"
	PermStatsView           = "stats.view"

	// Global-only permissions
	PermCitiesManage    = "cities.manage"
	PermUsersView       = "users.view"
	PermUsersBan        = "users.ban"
	PermSafetyManage    = "safety.manage"
	PermSettingsManage  = "settings.manage"
	PermDonationsManage = "donations.manage"
	PermAdminsManage    = "admins.manage"
)

func (s *Service) ensureCanWrite(tx *gorm.DB, userID uint) error {
	var user models.User

	err := tx.First(&user, userID).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return mapDBError(err)
	}

	var ban models.Ban

	err = tx.Where(
		"user_id = ? AND lifted_at IS NULL AND (ends_at IS NULL OR ends_at > ?)", userID, s.Now(),
	).First(&ban).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return mapDBError(err)
	}
	return ErrNotAllowed

}
func (s *Service) ensureOpenCity(tx *gorm.DB, neighborhoodID uint) error {
	var neigh models.Neighborhood
	err := tx.First(&neigh, neighborhoodID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return mapDBError(err)
	}
	var city models.City
	err = tx.First(&city, neigh.CityID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return mapDBError(err)
	}
	if city.Status != "open" || neigh.Status != "open" {
		return ErrNotAllowed
	}
	return nil
}
func (s *Service) can(tx *gorm.DB, actorID uint, perm string, cityID *uint) error {
	var user models.User
	err := tx.First(&user, actorID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return mapDBError(err)
	}
	if user.IsAdmin == false || user.RemovedAt != nil {
		return ErrNotAllowed
	}
	err = s.ensureCanWrite(tx, actorID)
	if err != nil {
		return mapDBError(err)
	}
	if !isKnownPermission(perm) {
		return ErrNotAllowed
	}
	if user.IsOwner != nil && *user.IsOwner {
		return nil
	}
	var permission models.Permission

	err = tx.Where("key = ?", perm).First(&permission).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotAllowed
	}
	if err != nil {
		return mapDBError(err)
	}
	var admingrant models.AdminGrant

	query := tx.Where(
		"admin_id = ? AND permission_id = ? AND revoked_at IS NULL",
		actorID,
		permission.ID,
	)

	if isGlobalOnlyPermission(perm) || cityID == nil {
		query = query.Where("city_id IS NULL")
	} else {
		query = query.Where(
			"(city_id = ? OR city_id IS NULL)",
			*cityID,
		)
	}

	err = query.First(&admingrant).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotAllowed
	}
	if err != nil {
		return mapDBError(err)
	}
	return nil

}

func isGlobalOnlyPermission(perm string) bool {
	switch perm {
	case PermCitiesManage,
		PermUsersView,
		PermUsersBan,
		PermSafetyManage,
		PermSettingsManage,
		PermDonationsManage,
		PermAdminsManage:
		return true
	default:
		return false
	}
}

func isKnownPermission(perm string) bool {
	switch perm {
	case PermNeighborhoodsManage,
		PermContentModerate,
		PermReportsReview,
		PermStatsView,
		PermCitiesManage,
		PermUsersView,
		PermUsersBan,
		PermSafetyManage,
		PermSettingsManage,
		PermDonationsManage,
		PermAdminsManage:
		return true
	default:
		return false
	}
}

func (s *Service) setting(tx *gorm.DB, key string) (float64, error) {
	var scoringSetting models.ScoringSetting

	err := tx.Where("key = ?", key).First(&scoringSetting).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		switch key {
		case "trust_max":
			return 3, nil
		case "half_life_days":
			return 180, nil
		case "min_ratings":
			return 3, nil
		case "ban_base_days":
			return 1, nil
		case "max_timed_bans":
			return 5, nil
		case "min_karma_to_apply":
			return 100, nil
		default:
			return 0, ErrInvalid
		}
	}

	if err != nil {
		return 0, mapDBError(err)
	}

	return scoringSetting.Value, nil
}
func (s *Service) logAction(tx *gorm.DB, a models.ModerationAction) error {
	return mapDBError(tx.Create(&a).Error)
}
