package repository

import (
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CatRow is a cat together with the slugs of its place and its owner's name.
type CatRow struct {
	models.Cat
	CityID           uint
	CitySlug         string
	NeighborhoodSlug string
	OwnerName        string
	OwnerDeleted     bool
}

// CatHomeRow is an open neighborhood with the number of free cat places.
type CatHomeRow struct {
	NeighborhoodID   uint
	CitySlug         string
	NeighborhoodSlug string
	Free             int
}

// LockNeighborhoodForCats serializes cat place counts in one neighborhood.
func LockNeighborhoodForCats(tx *gorm.DB, neighborhoodID uint) error {
	var neighborhood models.Neighborhood
	return tx.Clauses(clause.Locking{
		Strength: "NO KEY UPDATE",
	}).Select("id").Where("id = ?", neighborhoodID).First(&neighborhood).Error
}

// GetOpenCityBySlug returns the open city with this slug, or gorm.ErrRecordNotFound.
func GetOpenCityBySlug(tx *gorm.DB, slug string) (models.City, error) {
	var city models.City
	err := tx.Where("slug = ? AND status = ?", slug, "open").First(&city).Error
	return city, err
}

// CountTakenPlaces counts cats that live in a neighborhood or have a held,
// pending donation there. A cat counts once even when it is both living and
// being extended.
func CountTakenPlaces(tx *gorm.DB, neighborhoodID uint, now, holdCutoff time.Time) (int64, error) {
	var count int64
	err := tx.Table("cats").
		Where("cats.neighborhood_id = ?", neighborhoodID).
		Where(`(
			(cats.ends_at IS NOT NULL AND cats.ends_at > ?)
			OR EXISTS (
				SELECT 1 FROM donations
				WHERE donations.cat_id = cats.id
				  AND donations.status = 'pending'
				  AND donations.deleted_at IS NULL
				  AND donations.created_at > ?
			)
		)`, now, holdCutoff).
		Count(&count).Error
	return count, err
}

// ListOpenCatHomes returns every open neighborhood in an open city with its
// free cat places, never below zero.
func ListOpenCatHomes(tx *gorm.DB, now, holdCutoff time.Time) ([]CatHomeRow, error) {
	rows := []CatHomeRow{}
	err := tx.Table("neighborhoods AS n").
		Select(`n.id AS neighborhood_id, c.slug AS city_slug, n.slug AS neighborhood_slug,
			GREATEST(0, 3 - (
				SELECT count(*) FROM cats
				WHERE cats.neighborhood_id = n.id
				  AND (
					(cats.ends_at IS NOT NULL AND cats.ends_at > ?)
					OR EXISTS (
						SELECT 1 FROM donations
						WHERE donations.cat_id = cats.id
						  AND donations.status = 'pending'
						  AND donations.deleted_at IS NULL
						  AND donations.created_at > ?
					)
				  )
			)) AS free`, now, holdCutoff).
		Joins("JOIN cities AS c ON c.id = n.city_id").
		Where("c.status = ? AND n.status = ?", "open", "open").
		Order("c.name ASC, c.id ASC, n.name ASC, n.id ASC").
		Scan(&rows).Error
	return rows, err
}

func catRowsQuery(tx *gorm.DB) *gorm.DB {
	return tx.Table("cats").
		Select(`cats.*, cities.id AS city_id, cities.slug AS city_slug, neighborhoods.slug AS neighborhood_slug,
			COALESCE(users.display_name, '') AS owner_name,
			(users.id IS NULL OR users.deleted_at IS NOT NULL) AS owner_deleted`).
		Joins("JOIN neighborhoods ON neighborhoods.id = cats.neighborhood_id").
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Joins("LEFT JOIN users ON users.id = cats.owner_id")
}

func shownCatsQuery(tx *gorm.DB, now time.Time) *gorm.DB {
	return catRowsQuery(tx).
		Where("cats.ends_at IS NOT NULL AND cats.ends_at > ? AND cats.hidden_reason IS NULL", now).
		Where("cities.status = ? AND neighborhoods.status = ?", "open", "open")
}

// GetCatRow returns one cat with its place slugs and owner name.
func GetCatRow(tx *gorm.DB, catID uint) (CatRow, error) {
	var row CatRow
	err := catRowsQuery(tx).Where("cats.id = ?", catID).Take(&row).Error
	return row, err
}

// GetShownCat returns a cat that everybody can see, or gorm.ErrRecordNotFound.
func GetShownCat(tx *gorm.DB, catID uint, now time.Time) (CatRow, error) {
	var row CatRow
	err := shownCatsQuery(tx, now).Where("cats.id = ?", catID).Take(&row).Error
	return row, err
}

// ListCatsByIDs returns cats with their place slugs and owner names.
func ListCatsByIDs(tx *gorm.DB, ids []uint) ([]CatRow, error) {
	rows := []CatRow{}
	if len(ids) == 0 {
		return rows, nil
	}
	err := catRowsQuery(tx).Where("cats.id IN ?", ids).Scan(&rows).Error
	return rows, err
}

// ListShownCityCats returns the shown cats of one open city, oldest id first.
func ListShownCityCats(tx *gorm.DB, citySlug string, now time.Time) ([]CatRow, error) {
	rows := []CatRow{}
	err := shownCatsQuery(tx, now).
		Where("cities.slug = ?", citySlug).
		Order("cats.id ASC").
		Scan(&rows).Error
	return rows, err
}

// ListShownFriendsCats returns every shown cat, newest id first.
func ListShownFriendsCats(tx *gorm.DB, now time.Time) ([]CatRow, error) {
	rows := []CatRow{}
	err := shownCatsQuery(tx, now).
		Order("cats.id DESC").
		Scan(&rows).Error
	return rows, err
}

// ListMyCats returns every cat of a person that was ever paid for, latest end first.
func ListMyCats(tx *gorm.DB, ownerID uint) ([]CatRow, error) {
	rows := []CatRow{}
	err := catRowsQuery(tx).
		Where("cats.owner_id = ? AND cats.ends_at IS NOT NULL", ownerID).
		Order("cats.ends_at DESC, cats.id DESC").
		Scan(&rows).Error
	return rows, err
}

// ListLeavingCats returns the living cats that leave by deadline and whose owner
// has not been told.
func ListLeavingCats(tx *gorm.DB, now, deadline time.Time) ([]models.Cat, error) {
	cats := []models.Cat{}
	err := tx.Where("ends_at > ? AND ends_at <= ? AND NOT warned", now, deadline).
		Order("owner_id ASC, id ASC").
		Find(&cats).Error
	return cats, err
}

// GetCatForUpdate locks and returns one cat.
func GetCatForUpdate(tx *gorm.DB, catID uint) (models.Cat, error) {
	var cat models.Cat
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&cat, catID).Error
	return cat, err
}

// GetOwnLivingCat returns a living cat owned by userID, or gorm.ErrRecordNotFound.
func GetOwnLivingCat(tx *gorm.DB, ownerID, catID uint, now time.Time) (models.Cat, error) {
	var cat models.Cat
	err := tx.Where("id = ? AND owner_id = ? AND ends_at IS NOT NULL AND ends_at > ?", catID, ownerID, now).
		First(&cat).Error
	return cat, err
}

// CreateCat inserts one cat without touching its associations.
func CreateCat(tx *gorm.DB, cat *models.Cat) error {
	return tx.Omit(clause.Associations).Create(cat).Error
}

// UpdateCat updates columns of one cat.
func UpdateCat(tx *gorm.DB, catID uint, updates map[string]any) error {
	result := tx.Model(&models.Cat{}).Where("id = ?", catID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// ListAdminCats returns one page of every cat that was ever paid, the latest last
// day first, and how many match the search.
func ListAdminCats(tx *gorm.DB, search string, limit, offset int) ([]CatRow, int64, error) {
	matching := func() *gorm.DB {
		query := catRowsQuery(tx).Where("cats.ends_at IS NOT NULL")
		if search != "" {
			query = query.Where(`concat_ws(chr(10), cats.name, users.display_name, neighborhoods.name, cities.name)
				ILIKE ? ESCAPE '\'`, "%"+escapeLike(search)+"%")
		}
		return query
	}
	var total int64
	if err := tx.Table("(?) AS found", matching()).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := []CatRow{}
	err := matching().Order("cats.ends_at DESC, cats.id DESC").Limit(limit).Offset(offset).Scan(&rows).Error
	return rows, total, err
}

// CatPayments is how much was paid for a cat, and the donation that brought it.
type CatPayments struct {
	CatID      uint
	Paid       int64
	DonationID *uint
}

// CatPaymentsByID returns the payments of these cats. Deleted donations count,
// because their money did arrive.
func CatPaymentsByID(tx *gorm.DB, ids []uint) (map[uint]CatPayments, error) {
	byID := make(map[uint]CatPayments, len(ids))
	if len(ids) == 0 {
		return byID, nil
	}
	var rows []CatPayments
	err := tx.Model(&models.Donation{}).
		Select(`cat_id, COALESCE(sum(amount) FILTER (WHERE status = 'paid'), 0) AS paid,
			min(id) FILTER (WHERE kind = 'cat') AS donation_id`).
		Where("cat_id IN ?", ids).
		Group("cat_id").
		Scan(&rows).Error
	for _, row := range rows {
		byID[row.CatID] = row
	}
	return byID, err
}

// CountLivingCats counts the cats that live now, hidden ones too.
func CountLivingCats(tx *gorm.DB, now time.Time) (int64, error) {
	var count int64
	err := tx.Model(&models.Cat{}).Where("ends_at > ?", now).Count(&count).Error
	return count, err
}

// SaveCatPrice sets the price of a breed.
func SaveCatPrice(tx *gorm.DB, price models.CatPrice) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "breed"}},
		DoUpdates: clause.AssignmentColumns([]string{"weekly_price"}),
	}).Create(&price).Error
}

// CreateCatEvent stores what an admin did with a cat.
func CreateCatEvent(tx *gorm.DB, event *models.CatEvent) error {
	return tx.Omit(clause.Associations).Create(event).Error
}

// CatEventRow is an event of a cat with the name of the admin.
type CatEventRow struct {
	models.CatEvent
	ByName string
}

// ListCatEvents returns what admins did with a cat, oldest first.
func ListCatEvents(tx *gorm.DB, catID uint) ([]CatEventRow, error) {
	rows := []CatEventRow{}
	err := tx.Table("cat_events").
		Select("cat_events.*, users.display_name AS by_name").
		Joins("JOIN users ON users.id = cat_events.by_id").
		Where("cat_events.cat_id = ?", catID).
		Order("cat_events.created_at ASC, cat_events.id ASC").
		Scan(&rows).Error
	return rows, err
}
