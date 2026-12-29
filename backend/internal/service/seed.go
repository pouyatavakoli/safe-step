package service

import (
	"errors"
	"fmt"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ownerPermissionKeys are the ten permission keys the seed creates, in a
// fixed order so the result is deterministic.
var ownerPermissionKeys = []string{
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

// permissionDescriptions holds a human-readable description for each seed
// permission key. All are non-empty and under 200 characters.
var permissionDescriptions = map[string]string{
	PermNeighborhoodsManage: "Manage neighbourhoods in a city",
	PermContentModerate:     "Moderate content in a city",
	PermReportsReview:       "Review reports in a city",
	PermStatsView:           "View statistics in a city",
	PermCitiesManage:        "Manage cities",
	PermUsersView:           "View users",
	PermUsersBan:            "Ban users",
	PermSafetyManage:        "Manage safety dimensions and options",
	PermSettingsManage:      "Manage settings",
	PermAdminsManage:        "Manage admins and their grants",
}

// seedSettings lists the scoring settings. Their values come from the defaults
// in setting, so the two cannot differ.
var seedSettings = []models.ScoringSetting{
	{Key: "trust_max", Description: "Highest trust score a user can reach"},
	{Key: "half_life_days", Description: "Days until a rating counts half as much"},
	{Key: "min_ratings", Description: "Ratings needed before a neighbourhood shows a score"},
	{Key: "min_confirmations", Description: "Supporters minus opposers needed to confirm a safety warning"},
	{Key: "ban_base_days", Description: "Length of a first ban in days"},
	{Key: "max_timed_bans", Description: "Number of timed bans before a ban is permanent"},
	{Key: "min_karma_to_apply", Description: "Karma needed to apply as an admin"},
}

type seedCity struct {
	name, slug, status string
	neighborhoods      []seedNeighborhood
}

type seedNeighborhood struct {
	name, slug, description string
}

// seedCities holds invented places.
var seedCities = []seedCity{
	{
		name: "Marenfold", slug: "marenfold", status: statusOpen,
		neighborhoods: []seedNeighborhood{
			{"Lantern Hill", "lantern-hill", "Quiet streets above the old town, with steep stairs."},
			{"Old Harbour", "old-harbour", "Cafes and small shops along the water."},
			{"Willow Market", "willow-market", "Busy market streets around the main square."},
		},
	},
	{name: "Oskerby", slug: "oskerby", status: statusLocked},
	{name: "Tarnwick", slug: "tarnwick", status: statusLocked},
}

type seedDimension struct {
	key, label string
	required   bool
	options    []seedOption
}

type seedOption struct {
	key, label string
}

// seedDimensions holds the safety options from RULES.md, in display order.
var seedDimensions = []seedDimension{
	{"what", "What is the problem?", true, []seedOption{
		{"theft", "Theft or pickpocketing"},
		{"robbery", "Robbery or threats"},
		{"harassment", "Harassment"},
		{"disorder", "Fights or disorder"},
		{"poor_lighting", "Poor lighting"},
		{"traffic", "Dangerous traffic"},
	}},
	{"who", "Who is most at risk?", false, []seedOption{
		{"women", "Women"},
		{"alone", "People on their own"},
		{"visitors", "Visitors and tourists"},
		{"children", "Children and teenagers"},
	}},
	{"when", "When does it happen?", false, []seedOption{
		{"day", "Daytime"},
		{"night", "After dark"},
	}},
	{"level", "How serious is it?", true, []seedOption{
		{"low", "Be aware"},
		{"medium", "Take care"},
		{"high", "Avoid if possible"},
	}},
}

// Seed creates the owner, the permissions and the initial data in one
// transaction. It adds only missing records and never changes existing ones, so
// it is safe to run again.
func (s *Service) Seed(email, password string) (models.User, error) {
	var owner models.User

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		inTx := &Service{DB: tx, Now: s.Now}

		var err error
		if owner, err = inTx.SeedOwner(email, password); err != nil {
			return err
		}
		if err := inTx.createMissingSettings(tx); err != nil {
			return fmt.Errorf("settings: %w", err)
		}
		if err := createMissingCities(tx); err != nil {
			return fmt.Errorf("cities: %w", err)
		}
		if err := createMissingDimensions(tx); err != nil {
			return fmt.Errorf("safety dimensions: %w", err)
		}
		if err := createMissingCatPrices(tx); err != nil {
			return fmt.Errorf("cat prices: %w", err)
		}
		return nil
	})
	if err != nil {
		return models.User{}, err
	}

	return owner, nil
}

// SeedOwner creates the single owner account, or returns the existing owner
// unchanged, and ensures the default permission records exist.
func (s *Service) SeedOwner(email, password string) (models.User, error) {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return models.User{}, fmt.Errorf("%w: invalid email", ErrInvalid)
	}

	if err := validatePassword(password); err != nil {
		return models.User{}, fmt.Errorf("%w: invalid password", ErrInvalid)
	}

	var owner models.User

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("is_owner = ?", true).First(&owner).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return mapDBError(err)
			}
			owner = models.User{}
		}

		if owner.ID != 0 {
			if owner.Email != normalizedEmail {
				return fmt.Errorf("%w: another owner already exists with a different email", ErrConflict)
			}
			// Same email: return the existing owner untouched, but still create
			// any missing permissions.
			owner.PasswordHash = ""
			return createMissingPermissions(tx)
		}

		// No owner exists yet. The target email must not belong to an ordinary
		// user.
		var existing models.User
		if err := tx.Where("email = ?", normalizedEmail).First(&existing).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return mapDBError(err)
			}
		} else {
			return fmt.Errorf("%w: email %s already belongs to a non-owner user", ErrConflict, normalizedEmail)
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		now := s.Now()
		isOwner := true
		owner = models.User{
			Email:        normalizedEmail,
			PasswordHash: string(hashedPassword),
			DisplayName:  "Owner",
			IsVerified:   true,
			IsAdmin:      true,
			IsOwner:      &isOwner,
			AppointedAt:  &now,
			TrustScore:   1,
		}
		if err := repository.CreateUser(tx, &owner); err != nil {
			return mapDBError(err)
		}
		if err := createMissingPermissions(tx); err != nil {
			return err
		}

		owner.PasswordHash = ""
		return nil
	})
	if err != nil {
		return models.User{}, err
	}

	return owner, nil
}

// createMissingPermissions inserts a permission row for each seed key that is
// not already present. Existing rows are never updated or overwritten.
func createMissingPermissions(tx *gorm.DB) error {
	for _, key := range ownerPermissionKeys {
		var permission models.Permission
		if err := tx.Where("key = ?", key).First(&permission).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return mapDBError(err)
			}
			permission = models.Permission{
				Key:         key,
				Description: permissionDescriptions[key],
			}
			if err := tx.Create(&permission).Error; err != nil {
				return mapDBError(err)
			}
		}
	}
	return nil
}

// createIfMissing inserts a row unless it breaks a unique rule, which means
// that the record already exists.
func createIfMissing(tx *gorm.DB, row any) error {
	return mapDBError(tx.Clauses(clause.OnConflict{DoNothing: true}).Create(row).Error)
}

func (s *Service) createMissingSettings(tx *gorm.DB) error {
	for _, setting := range seedSettings {
		value, err := s.setting(tx, setting.Key)
		if err != nil {
			return err
		}
		setting.Value = value
		if err := createIfMissing(tx, &setting); err != nil {
			return err
		}
	}
	return nil
}

func createMissingCities(tx *gorm.DB) error {
	for _, seed := range seedCities {
		city := models.City{Name: seed.name, Slug: seed.slug, Status: seed.status}
		if err := createIfMissing(tx, &city); err != nil {
			return err
		}
		if city.ID == 0 {
			// The city exists. An admin may have changed its name or its slug.
			if err := tx.Where("slug = ? OR name = ?", seed.slug, seed.name).
				First(&city).Error; err != nil {
				return mapDBError(err)
			}
		}

		for _, area := range seed.neighborhoods {
			if err := createIfMissing(tx, &models.Neighborhood{
				CityID:      city.ID,
				Name:        area.name,
				Slug:        area.slug,
				Description: area.description,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func createMissingDimensions(tx *gorm.DB) error {
	for i, seed := range seedDimensions {
		dimension := models.SafetyDimension{
			Key:        seed.key,
			Label:      seed.label,
			IsRequired: seed.required,
			IsActive:   true,
			SortOrder:  i + 1,
		}
		if err := createIfMissing(tx, &dimension); err != nil {
			return err
		}
		if dimension.ID == 0 {
			if err := tx.Where("key = ?", seed.key).First(&dimension).Error; err != nil {
				return mapDBError(err)
			}
		}

		for j, option := range seed.options {
			if err := createIfMissing(tx, &models.SafetyOption{
				DimensionID: dimension.ID,
				Key:         option.key,
				Label:       option.label,
				IsActive:    true,
				SortOrder:   j + 1,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

// seedCatPrices holds the weekly price for one week, in toman, for each breed.
// Existing prices are never overwritten.
var seedCatPrices = []struct {
	breed       string
	weeklyPrice int64
}{
	{"lotus", 60000},
	{"lion", 80000},
	{"griffin", 90000},
	{"immortal", 80000},
	{"scribe", 50000},
	{"ibex", 70000},
	{"courier", 50000},
	{"gardener", 60000},
}

// createMissingCatPrices inserts a cat price for each breed that is missing.
// Existing rows are never updated or overwritten.
func createMissingCatPrices(tx *gorm.DB) error {
	for _, price := range seedCatPrices {
		var existing models.CatPrice
		if err := tx.Where("breed = ?", price.breed).First(&existing).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return mapDBError(err)
			}
			if err := tx.Create(&models.CatPrice{
				Breed:       price.breed,
				WeeklyPrice: price.weeklyPrice,
			}).Error; err != nil {
				return mapDBError(err)
			}
		}
	}
	return nil
}
