package service

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

const (
	catsPerNeighborhood = 3
	maxCatNameLength    = 20
	maxCatPlaceLength   = 100
)

// PlaceRef identifies a neighborhood by the slugs of its city and itself.
type PlaceRef struct {
	CitySlug         string `json:"city_slug"`
	NeighborhoodSlug string `json:"neighborhood_slug"`
}

type CatPriceItem struct {
	Breed       string `json:"breed"`
	WeeklyPrice int64  `json:"weekly_price"`
}

type CatStay struct {
	Days      int `json:"days"`
	WeeksPaid int `json:"weeks_paid"`
}

type CatHome struct {
	PlaceRef
	Free int `json:"free"`
}

// CatShop is everything needed to show the cats page.
type CatShop struct {
	Cats    []CatPriceItem `json:"cats"`
	Stays   []CatStay      `json:"stays"`
	MinGift int64          `json:"min_gift"`
	MaxGift int64          `json:"max_gift"`
	Homes   []CatHome      `json:"homes"`
}

type CatOwner struct {
	ID          uint   `json:"id"`
	DisplayName string `json:"display_name"`
}

// Cat is a cat on the map. Owner is nil when its owner stayed unnamed.
type Cat struct {
	ID               uint       `json:"id"`
	Breed            string     `json:"breed"`
	Name             string     `json:"name"`
	CitySlug         string     `json:"city_slug"`
	NeighborhoodSlug string     `json:"neighborhood_slug"`
	Activity         string     `json:"activity"`
	Owner            *CatOwner  `json:"owner"`
	EndsAt           *time.Time `json:"ends_at"`
}

// MyCat is a cat as its owner sees it.
type MyCat struct {
	Cat
	Anonymous    bool    `json:"anonymous"`
	HiddenReason *string `json:"hidden_reason"`
}

type CatPerson struct {
	ID          uint   `json:"id"`
	DisplayName string `json:"display_name"`
}

type CatFriends struct {
	Cats   []Cat       `json:"cats"`
	People []CatPerson `json:"people"`
}

// UpdateCatRequest changes a cat's name, activity, place and anonymity.
type UpdateCatRequest struct {
	Name             string `json:"name"`
	CitySlug         string `json:"city_slug"`
	NeighborhoodSlug string `json:"neighborhood_slug"`
	Activity         string `json:"activity"`
	Anonymous        bool   `json:"anonymous"`
}

var catNamePattern = regexp.MustCompile(`^[\p{L}\p{M}\p{N} '’.\x{200c}-]+$`)

var catBreeds = map[string]bool{
	"lotus": true, "lion": true, "griffin": true, "immortal": true,
	"scribe": true, "ibex": true, "courier": true, "gardener": true,
}

var catActivities = map[string]bool{
	"sleep": true, "walk": true, "groom": true, "play": true, "guard": true,
}

var catStays = []CatStay{
	{Days: 7, WeeksPaid: 1},
	{Days: 30, WeeksPaid: 3},
	{Days: 90, WeeksPaid: 7},
}

func catStaysCopy() []CatStay {
	stays := make([]CatStay, len(catStays))
	copy(stays, catStays)
	return stays
}

func catStayWeeks(days int) (int, bool) {
	for _, stay := range catStays {
		if stay.Days == days {
			return stay.WeeksPaid, true
		}
	}
	return 0, false
}

func normalizeCatName(raw string) (string, error) {
	if !utf8.ValidString(raw) || !validText(raw) {
		return "", ErrInvalid
	}
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > maxCatNameLength || !catNamePattern.MatchString(name) {
		return "", ErrInvalid
	}
	return name, nil
}

func normalizeCatPlacePart(raw string) (string, error) {
	if !utf8.ValidString(raw) || !validText(raw) {
		return "", ErrInvalid
	}
	part := strings.TrimSpace(raw)
	count := utf8.RuneCountInString(part)
	if count < 1 || count > maxCatPlaceLength {
		return "", ErrInvalid
	}
	return part, nil
}

func catOwnerFromRow(row repository.CatRow) *CatOwner {
	if row.Anonymous || row.OwnerDeleted || row.OwnerName == "" {
		return nil
	}
	return &CatOwner{ID: row.OwnerID, DisplayName: row.OwnerName}
}

func catFromRow(row repository.CatRow) Cat {
	return Cat{
		ID:               row.ID,
		Breed:            row.Breed,
		Name:             row.Name,
		CitySlug:         row.CitySlug,
		NeighborhoodSlug: row.NeighborhoodSlug,
		Activity:         row.Activity,
		Owner:            catOwnerFromRow(row),
		EndsAt:           row.EndsAt,
	}
}

func myCatFromRow(row repository.CatRow) MyCat {
	return MyCat{
		Cat:          catFromRow(row),
		Anonymous:    row.Anonymous,
		HiddenReason: row.HiddenReason,
	}
}

// CatShop returns the prices, stays, gift limits and open homes with free places.
func (s *Service) CatShop() (CatShop, error) {
	prices := []models.CatPrice{}
	if err := s.DB.Order("breed ASC").Find(&prices).Error; err != nil {
		return CatShop{}, mapDBError(err)
	}
	items := make([]CatPriceItem, 0, len(prices))
	for _, price := range prices {
		items = append(items, CatPriceItem{Breed: price.Breed, WeeklyPrice: price.WeeklyPrice})
	}

	now := s.Now()
	homesRows, err := repository.ListOpenCatHomes(s.DB, now, now.Add(-holdDuration))
	if err != nil {
		return CatShop{}, mapDBError(err)
	}
	homes := make([]CatHome, 0, len(homesRows))
	for _, row := range homesRows {
		free := row.Free
		if free < 0 {
			free = 0
		}
		if free > catsPerNeighborhood {
			free = catsPerNeighborhood
		}
		homes = append(homes, CatHome{
			PlaceRef: PlaceRef{CitySlug: row.CitySlug, NeighborhoodSlug: row.NeighborhoodSlug},
			Free:     free,
		})
	}

	return CatShop{
		Cats:    items,
		Stays:   catStaysCopy(),
		MinGift: minGift,
		MaxGift: maxGift,
		Homes:   homes,
	}, nil
}

// catHome returns the neighborhood that a cat is about to live in. Somewhere else
// than now it must be open and have room, and it stays locked until the
// transaction ends.
func catHome(tx *gorm.DB, cat repository.CatRow, citySlug, neighborhoodSlug string, now time.Time) (uint, error) {
	citySlug, err := normalizeCatPlacePart(citySlug)
	if err != nil {
		return 0, err
	}
	neighborhoodSlug, err = normalizeCatPlacePart(neighborhoodSlug)
	if err != nil {
		return 0, err
	}
	if citySlug == cat.CitySlug && neighborhoodSlug == cat.NeighborhoodSlug {
		return cat.NeighborhoodID, nil
	}
	home, err := repository.GetOpenNeighborhood(tx, citySlug, neighborhoodSlug)
	if err != nil {
		return 0, mapDBError(err)
	}
	if err := repository.LockNeighborhoodForCats(tx, home.ID); err != nil {
		return 0, mapDBError(err)
	}
	// It may have been locked for everybody in the meantime.
	if _, err := repository.GetOpenNeighborhood(tx, citySlug, neighborhoodSlug); err != nil {
		return 0, mapDBError(err)
	}
	taken, err := repository.CountTakenPlaces(tx, home.ID, now, now.Add(-holdDuration))
	if err != nil {
		return 0, mapDBError(err)
	}
	if taken >= catsPerNeighborhood {
		return 0, ErrConflict
	}
	return home.ID, nil
}

// UpdateCat changes a living cat's name, activity, place and anonymity.
func (s *Service) UpdateCat(userID, catID uint, changes UpdateCatRequest) (MyCat, error) {
	var result MyCat

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := repository.LockUserModeration(tx, userID); err != nil {
			return mapDBError(err)
		}
		if err := s.ensureCanWrite(tx, userID); err != nil {
			return err
		}

		row, err := repository.GetCatRow(tx, catID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return mapDBError(err)
		}

		now := s.Now()
		if row.OwnerID != userID || row.EndsAt == nil || !row.EndsAt.After(now) {
			return ErrNotFound
		}

		name, err := normalizeCatName(changes.Name)
		if err != nil {
			return err
		}
		if !catActivities[changes.Activity] {
			return ErrInvalid
		}

		updates := map[string]any{
			"name":       name,
			"activity":   changes.Activity,
			"anonymous":  changes.Anonymous,
			"updated_at": now,
		}

		home, err := catHome(tx, row, changes.CitySlug, changes.NeighborhoodSlug, now)
		if err != nil {
			return err
		}
		updates["neighborhood_id"] = home

		if err := repository.UpdateCat(tx, catID, updates); err != nil {
			return mapDBError(err)
		}
		updated, err := repository.GetCatRow(tx, catID)
		if err != nil {
			return mapDBError(err)
		}
		result = myCatFromRow(updated)
		return nil
	})
	if err != nil {
		return MyCat{}, err
	}
	return result, nil
}

// MyCats returns every cat of a person that was ever paid for, latest end first.
func (s *Service) MyCats(userID uint) ([]MyCat, error) {
	rows, err := repository.ListMyCats(s.DB, userID)
	if err != nil {
		return nil, mapDBError(err)
	}
	cats := make([]MyCat, 0, len(rows))
	for _, row := range rows {
		cats = append(cats, myCatFromRow(row))
	}
	return cats, nil
}

// CityCats returns the shown cats of an open city.
func (s *Service) CityCats(citySlug string) ([]Cat, error) {
	if !utf8.ValidString(citySlug) || !validText(citySlug) {
		return nil, ErrNotFound
	}
	if _, err := repository.GetOpenCityBySlug(s.DB, citySlug); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, mapDBError(err)
	}
	rows, err := repository.ListShownCityCats(s.DB, citySlug, s.Now())
	if err != nil {
		return nil, mapDBError(err)
	}
	cats := make([]Cat, 0, len(rows))
	for _, row := range rows {
		cats = append(cats, catFromRow(row))
	}
	return cats, nil
}

// CatFriends returns every shown cat, newest first, and the identifiable people
// who have given at least once.
func (s *Service) CatFriends() (CatFriends, error) {
	catRows, err := repository.ListShownFriendsCats(s.DB, s.Now())
	if err != nil {
		return CatFriends{}, mapDBError(err)
	}
	cats := make([]Cat, 0, len(catRows))
	for _, row := range catRows {
		cats = append(cats, catFromRow(row))
	}

	donors, err := repository.ListCatDonors(s.DB)
	if err != nil {
		return CatFriends{}, mapDBError(err)
	}
	people := make([]CatPerson, 0, len(donors))
	for _, donor := range donors {
		people = append(people, CatPerson{ID: donor.ID, DisplayName: donor.DisplayName})
	}

	return CatFriends{Cats: cats, People: people}, nil
}

// warnBefore is how long before the last day of a cat its owner is told.
const warnBefore = 3 * 24 * time.Hour

// WarnLeavingCats tells every owner once for each stay that their cat leaves
// within three days. Hidden cats count too, and after more time was added there
// is a new warning. A cat that fails does not stop the others, and is tried again
// at the next call.
func (s *Service) WarnLeavingCats() error {
	now := s.Now()
	cats, err := repository.ListLeavingCats(s.DB, now, now.Add(warnBefore))
	if err != nil {
		return mapDBError(err)
	}

	var failed []error
	for _, cat := range cats {
		if err := s.warnLeavingCat(cat, now); err != nil {
			failed = append(failed, fmt.Errorf("cat %d: %w", cat.ID, err))
		}
	}
	return errors.Join(failed...)
}

// warnLeavingCat has a transaction of its own, so that two servers never wait
// for each other while each holds the lock of another owner.
func (s *Service) warnLeavingCat(cat models.Cat, now time.Time) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		// The person first and then the cat, as in FinishPayment.
		if err := repository.LockUserModeration(tx, cat.OwnerID); err != nil {
			return mapDBError(err)
		}
		cat, err := repository.GetCatForUpdate(tx, cat.ID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return mapDBError(err)
		}
		// Another server or a payment may have changed it in the meantime.
		if cat.Warned || cat.EndsAt == nil || !cat.EndsAt.After(now) || cat.EndsAt.After(now.Add(warnBefore)) {
			return nil
		}
		if err := s.notify(tx, models.Notification{
			UserID:         cat.OwnerID,
			Kind:           "cat_leaving",
			NeighborhoodID: &cat.NeighborhoodID,
			Text:           cat.Name,
		}); err != nil {
			return err
		}
		return mapDBError(repository.UpdateCat(tx, cat.ID, map[string]any{"warned": true, "updated_at": now}))
	})
}
