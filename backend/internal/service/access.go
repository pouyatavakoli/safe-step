package service

import (
	"errors"
	"sort"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/scoring"
	"gorm.io/gorm"
)

type Role string

const (
	RoleOwner Role = "owner"
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
	RoleGuest Role = "guest"
)

// PermissionGrant is one active permission. Without a city it works everywhere.
type PermissionGrant struct {
	// ID is the grant. The owner has every permission without grants, so theirs
	// are numbered below zero.
	ID       int64   `json:"id"`
	Key      string  `json:"key"`
	CityID   *uint   `json:"city_id"`
	CitySlug *string `json:"city_slug"`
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
		PermDonationsManage,
		PermAdminsManage,
	}
}

// roleOf returns the role of a known user. A removed admin is an ordinary user.
func roleOf(user models.User) Role {
	switch {
	case user.IsOwner != nil && *user.IsOwner:
		return RoleOwner
	case user.IsAdmin && user.RemovedAt == nil:
		return RoleAdmin
	default:
		return RoleUser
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

	role := roleOf(user)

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
		for i, key := range allPermissionKeys() {
			perms = append(perms, PermissionGrant{ID: int64(-1 - i), Key: key})
		}
		return Access{Role: role, Permissions: perms}, nil
	}

	if role != RoleAdmin {
		return Access{Role: role, Permissions: []PermissionGrant{}}, nil
	}

	var rows []PermissionGrant
	err = s.DB.Table("admin_grants").
		Select("admin_grants.id, permissions.key, admin_grants.city_id, cities.slug AS city_slug").
		Joins("JOIN permissions ON permissions.id = admin_grants.permission_id").
		Joins("LEFT JOIN cities ON cities.id = admin_grants.city_id").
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
		perms = append(perms, row)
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

// Account is what a user sees about their own account, besides their profile
// and their access.
type Account struct {
	ContributionCount int
	TrustScore        float64
	// Ban is the active ban, or nil.
	Ban    *models.Ban
	Cities []models.UserCity
	// Application is the status of the latest admin application, or nil.
	Application  *string
	KarmaToApply int
}

// Account returns the account details of a user.
func (s *Service) Account(user models.User) (Account, error) {
	account := Account{}
	var err error

	if account.ContributionCount, err = s.ContributionCount(user.ID); err != nil {
		return Account{}, err
	}

	trustMax, err := s.setting(s.DB, "trust_max")
	if err != nil {
		return Account{}, err
	}
	trust, err := trustOfAll(s.DB, map[uint]scoring.Account{user.ID: {
		AgeDays:  ageInDays(user.CreatedAt, s.Now()),
		Verified: user.IsVerified,
		Karma:    user.PostKarma + user.CommentKarma,
	}}, scoring.Settings{TrustMax: trustMax})
	if err != nil {
		return Account{}, err
	}
	account.TrustScore = trust[user.ID]

	if account.Ban, err = repository.GetActiveBan(s.DB, user.ID, s.Now()); err != nil {
		return Account{}, mapDBError(err)
	}
	if account.Cities, err = repository.ListUserCities(s.DB, user.ID); err != nil {
		return Account{}, mapDBError(err)
	}
	if account.Application, err = repository.LatestApplicationStatus(s.DB, user.ID); err != nil {
		return Account{}, mapDBError(err)
	}

	karma, err := s.setting(s.DB, "min_karma_to_apply")
	if err != nil {
		return Account{}, err
	}
	account.KarmaToApply = int(karma)
	return account, nil
}
