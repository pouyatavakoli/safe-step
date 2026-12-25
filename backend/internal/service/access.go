package service

import (
	"errors"
	"sort"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

type Role string

const (
	RoleOwner Role = "owner"
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
	RoleGuest Role = "guest"
)

type PermissionGrant struct {
	Key    string `json:"key"`
	CityID *uint  `json:"city_id"`
}

type Access struct {
	Role        Role              `json:"role"`
	Permissions []PermissionGrant `json:"permissions"`
}

func allPermissionKeys() []string {
	return []string{
		PermNeighborhoodsManage,
		PermContentModerate,
		PermReportsReview,
		PermStatsView,
		PermCitiesManage,
		PermUsersView,
		PermUsersBan,
		PermSafetyManage,
		PermSettingsManage,
		PermAdminsManage,
	}
}

// Access returns the role and active permissions for a user, read from the
// database on every call so revocations apply immediately. Owners have all
// permissions. Banned or removed admins have none.
func (s *Service) Access(userID uint) (Access, error) {
	if userID == 0 {
		return Access{Role: RoleGuest, Permissions: []PermissionGrant{}}, ErrInvalid
	}

	var user models.User
	if err := s.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Access{}, ErrNotFound
		}
		return Access{}, mapDBError(err)
	}

	role := RoleUser
	isOwner := user.IsOwner != nil && *user.IsOwner
	isActiveAdmin := user.IsAdmin && user.RemovedAt == nil

	switch {
	case isOwner:
		role = RoleOwner
	case isActiveAdmin:
		role = RoleAdmin
	default:
		role = RoleUser
	}

	// Reuse the repository's active-ban rule so access and actions agree.
	banned, err := repository.HasActiveBan(s.DB, userID, s.Now())
	if err != nil {
		return Access{}, mapDBError(err)
	}
	if banned {
		return Access{Role: role, Permissions: []PermissionGrant{}}, nil
	}

	// Guests are represented by no session; this method is for known users.
	// A removed admin has role user and no permissions.
	if role == RoleOwner {
		perms := make([]PermissionGrant, 0, len(allPermissionKeys()))
		for _, key := range allPermissionKeys() {
			perms = append(perms, PermissionGrant{Key: key, CityID: nil})
		}
		return Access{Role: role, Permissions: perms}, nil
	}

	if role != RoleAdmin {
		return Access{Role: role, Permissions: []PermissionGrant{}}, nil
	}

	type grantRow struct {
		Key    string
		CityID *uint
	}
	var rows []grantRow
	err = s.DB.Table("admin_grants").
		Select("permissions.key AS key, admin_grants.city_id AS city_id").
		Joins("JOIN permissions ON permissions.id = admin_grants.permission_id").
		Where("admin_grants.admin_id = ? AND admin_grants.revoked_at IS NULL", userID).
		Order("permissions.key ASC, admin_grants.city_id ASC NULLS FIRST, admin_grants.id ASC").
		Scan(&rows).Error
	if err != nil {
		return Access{}, mapDBError(err)
	}

	perms := make([]PermissionGrant, 0, len(rows))
	for _, row := range rows {
		if !isKnownPermission(row.Key) {
			continue
		}
		perms = append(perms, PermissionGrant{Key: row.Key, CityID: row.CityID})
	}
	// Stable order for deterministic responses/tests.
	sort.Slice(perms, func(i, j int) bool {
		if perms[i].Key != perms[j].Key {
			return perms[i].Key < perms[j].Key
		}
		ci, cj := perms[i].CityID, perms[j].CityID
		if ci == nil || cj == nil {
			return ci == nil && cj != nil
		}
		if *ci != *cj {
			return *ci < *cj
		}
		return false
	})

	return Access{Role: role, Permissions: perms}, nil
}

// HasPermission reports whether the access includes the given permission as a
// platform-wide (global) grant. City-scoped checks belong in the service layer.
func (a Access) HasPermission(key string) bool {
	for _, p := range a.Permissions {
		if p.Key == key && p.CityID == nil {
			return true
		}
	}
	return false
}

// Can checks a permission using the existing guard logic (reused by middleware).
// City-scoped checks belong in the service layer; pass a cityID when relevant.
func (s *Service) Can(actorID uint, perm string, cityID *uint) error {
	if actorID == 0 {
		return ErrNotAllowed
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		return s.can(tx, actorID, perm, cityID)
	})
}
