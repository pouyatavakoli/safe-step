package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

const (
	minGift int64 = 20_000
	maxGift int64 = 50_000_000

	holdDuration = 15 * time.Minute
)

// StartDonationRequest starts a gift, a new cat or more time for a living cat.
type StartDonationRequest struct {
	Kind             string `json:"kind"`
	Amount           int64  `json:"amount"`
	Breed            string `json:"breed"`
	Name             string `json:"name"`
	CitySlug         string `json:"city_slug"`
	NeighborhoodSlug string `json:"neighborhood_slug"`
	Activity         string `json:"activity"`
	Days             int    `json:"days"`
	Anonymous        bool   `json:"anonymous"`
	CatID            uint   `json:"cat_id"`
}

// Donation is one payment as its giver sees it.
type Donation struct {
	ID            uint      `json:"id"`
	Kind          string    `json:"kind"`
	Status        string    `json:"status"`
	Amount        int64     `json:"amount"`
	Days          *int      `json:"days"`
	Anonymous     bool      `json:"anonymous"`
	Cat           *Cat      `json:"cat"`
	CreatedAt     time.Time `json:"created_at"`
	PayURL        *string   `json:"pay_url"`
	DeletedReason *string   `json:"deleted_reason"`
}

func catWeeklyPrice(tx *gorm.DB, breed string) (int64, error) {
	var price models.CatPrice
	err := tx.Where("breed = ?", breed).First(&price).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrInvalid
	}
	if err != nil {
		return 0, mapDBError(err)
	}
	return price.WeeklyPrice, nil
}

func donationBase(d models.Donation, now time.Time) Donation {
	view := Donation{
		ID:            d.ID,
		Kind:          d.Kind,
		Status:        d.Status,
		Amount:        d.Amount,
		Days:          d.Days,
		Anonymous:     d.Anonymous,
		CreatedAt:     d.CreatedAt,
		DeletedReason: d.DeleteReason,
	}
	if d.Status == "pending" && d.DeletedAt == nil && now.Sub(d.CreatedAt) < holdDuration {
		url := fmt.Sprintf("/cats/pay/%d", d.ID)
		view.PayURL = &url
	}
	return view
}

func (s *Service) donationViews(tx *gorm.DB, rows []models.Donation, now time.Time) ([]Donation, error) {
	views := make([]Donation, 0, len(rows))
	catIDs := make([]uint, 0, len(rows))
	seenCats := make(map[uint]bool, len(rows))
	for _, row := range rows {
		if row.CatID != nil && !seenCats[*row.CatID] {
			seenCats[*row.CatID] = true
			catIDs = append(catIDs, *row.CatID)
		}
	}

	catRows, err := repository.ListCatsByIDs(tx, catIDs)
	if err != nil {
		return nil, mapDBError(err)
	}
	catsByID := make(map[uint]repository.CatRow, len(catRows))
	for _, row := range catRows {
		catsByID[row.ID] = row
	}

	for _, row := range rows {
		view := donationBase(row, now)
		if row.CatID != nil {
			if catRow, ok := catsByID[*row.CatID]; ok {
				cat := catFromRow(catRow)
				view.Cat = &cat
			}
		}
		views = append(views, view)
	}
	return views, nil
}

// StartDonation stores a pending donation and returns it.
func (s *Service) StartDonation(userID uint, request StartDonationRequest) (Donation, error) {
	var result Donation

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := repository.LockUserModeration(tx, userID); err != nil {
			return mapDBError(err)
		}
		if err := s.ensureCanWrite(tx, userID); err != nil {
			return err
		}
		now := s.Now()

		switch request.Kind {
		case "gift":
			if request.Amount < minGift || request.Amount > maxGift {
				return ErrInvalid
			}
			donation := models.Donation{
				UserID:    userID,
				Kind:      "gift",
				Status:    "pending",
				Amount:    request.Amount,
				Anonymous: request.Anonymous,
				CreatedAt: now,
			}
			if err := repository.CreateDonation(tx, &donation); err != nil {
				return mapDBError(err)
			}
			result = donationBase(donation, now)
			return nil

		case "cat":
			return s.startCatDonation(tx, userID, request, now, &result)

		case "extend":
			return s.startExtendDonation(tx, userID, request, now, &result)

		default:
			return ErrInvalid
		}
	})
	if err != nil {
		return Donation{}, err
	}
	return result, nil
}

func (s *Service) startCatDonation(
	tx *gorm.DB,
	userID uint,
	request StartDonationRequest,
	now time.Time,
	result *Donation,
) error {
	if !catBreeds[request.Breed] {
		return ErrInvalid
	}
	name, err := normalizeCatName(request.Name)
	if err != nil {
		return err
	}
	if !catActivities[request.Activity] {
		return ErrInvalid
	}
	weeks, ok := catStayWeeks(request.Days)
	if !ok {
		return ErrInvalid
	}
	citySlug, err := normalizeCatPlacePart(request.CitySlug)
	if err != nil {
		return err
	}
	neighborhoodSlug, err := normalizeCatPlacePart(request.NeighborhoodSlug)
	if err != nil {
		return err
	}
	weeklyPrice, err := catWeeklyPrice(tx, request.Breed)
	if err != nil {
		return err
	}

	place, err := repository.GetOpenNeighborhood(tx, citySlug, neighborhoodSlug)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return mapDBError(err)
	}
	if err := repository.LockNeighborhoodForCats(tx, place.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return mapDBError(err)
	}
	if _, err := repository.GetOpenNeighborhood(tx, citySlug, neighborhoodSlug); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return mapDBError(err)
	}
	taken, err := repository.CountTakenPlaces(tx, place.ID, now, now.Add(-holdDuration))
	if err != nil {
		return mapDBError(err)
	}
	if taken >= catsPerNeighborhood {
		return ErrConflict
	}

	cat := models.Cat{
		OwnerID:        userID,
		Breed:          request.Breed,
		Name:           name,
		NeighborhoodID: place.ID,
		Activity:       request.Activity,
		Anonymous:      request.Anonymous,
		EndsAt:         nil,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := repository.CreateCat(tx, &cat); err != nil {
		return mapDBError(err)
	}

	days := request.Days
	donation := models.Donation{
		UserID:    userID,
		Kind:      "cat",
		Status:    "pending",
		Amount:    weeklyPrice * int64(weeks),
		Days:      &days,
		Anonymous: request.Anonymous,
		CatID:     &cat.ID,
		CreatedAt: now,
	}
	if err := repository.CreateDonation(tx, &donation); err != nil {
		return mapDBError(err)
	}

	catRow, err := repository.GetCatRow(tx, cat.ID)
	if err != nil {
		return mapDBError(err)
	}
	view := donationBase(donation, now)
	catView := catFromRow(catRow)
	view.Cat = &catView
	*result = view
	return nil
}

func (s *Service) startExtendDonation(
	tx *gorm.DB,
	userID uint,
	request StartDonationRequest,
	now time.Time,
	result *Donation,
) error {
	weeks, ok := catStayWeeks(request.Days)
	if !ok {
		return ErrInvalid
	}
	cat, err := repository.GetOwnLivingCat(tx, userID, request.CatID, now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return mapDBError(err)
	}
	weeklyPrice, err := catWeeklyPrice(tx, cat.Breed)
	if err != nil {
		return err
	}

	days := request.Days
	donation := models.Donation{
		UserID:    userID,
		Kind:      "extend",
		Status:    "pending",
		Amount:    weeklyPrice * int64(weeks),
		Days:      &days,
		Anonymous: cat.Anonymous,
		CatID:     &cat.ID,
		CreatedAt: now,
	}
	if err := repository.CreateDonation(tx, &donation); err != nil {
		return mapDBError(err)
	}

	catRow, err := repository.GetCatRow(tx, cat.ID)
	if err != nil {
		return mapDBError(err)
	}
	view := donationBase(donation, now)
	catView := catFromRow(catRow)
	view.Cat = &catView
	*result = view
	return nil
}

// FinishPayment stores the result of a pending donation. A paid donation adds
// its days to a living cat, or makes a new cat live.
func (s *Service) FinishPayment(donationID uint, result string) error {
	if result != "paid" && result != "cancelled" && result != "failed" {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		var existing models.Donation
		if err := tx.Select("user_id").First(&existing, donationID).Error; err != nil {
			return mapDBError(err)
		}
		if err := repository.LockUserModeration(tx, existing.UserID); err != nil {
			return mapDBError(err)
		}

		donation, err := repository.GetDonationForUpdate(tx, donationID)
		if err != nil {
			return mapDBError(err)
		}
		if donation.Status != "pending" {
			return ErrConflict
		}

		now := s.Now()
		if result == "paid" && donation.DeletedAt == nil &&
			donation.Kind != "gift" && donation.CatID != nil && donation.Days != nil {
			cat, err := repository.GetCatForUpdate(tx, *donation.CatID)
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return mapDBError(err)
			}
			if err == nil {
				base := now
				if cat.EndsAt != nil && cat.EndsAt.After(now) {
					base = *cat.EndsAt
				}
				endsAt := base.Add(time.Duration(*donation.Days) * 24 * time.Hour)
				if err := repository.UpdateCat(tx, cat.ID, map[string]any{
					"ends_at":    endsAt,
					"warned":     false,
					"updated_at": now,
				}); err != nil {
					return mapDBError(err)
				}
			}
		}

		if err := repository.FinishDonation(tx, donation.ID, result, now); err != nil {
			return mapDBError(err)
		}
		return nil
	})
}

// MyDonations returns one page of a person's donations and the total.
func (s *Service) MyDonations(userID uint, limit, offset int) ([]Donation, int, error) {
	if userID == 0 || offset < 0 {
		return nil, 0, ErrInvalid
	}
	rows, err := repository.ListDonationsByUser(s.DB, userID, pageLimit(limit), offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	total, err := repository.CountDonationsByUser(s.DB, userID)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	views, err := s.donationViews(s.DB, rows, s.Now())
	if err != nil {
		return nil, 0, err
	}
	return views, int(total), nil
}

// Donation returns one donation belonging to userID.
func (s *Service) Donation(userID, donationID uint) (Donation, error) {
	row, err := repository.GetDonationForUser(s.DB, userID, donationID)
	if err != nil {
		return Donation{}, mapDBError(err)
	}
	views, err := s.donationViews(s.DB, []models.Donation{row}, s.Now())
	if err != nil {
		return Donation{}, err
	}
	return views[0], nil
}
