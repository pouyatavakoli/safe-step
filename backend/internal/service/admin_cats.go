package service

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

const (
	minWeeklyPrice int64 = 1_000
	maxWeeklyPrice int64 = 50_000_000

	// maxCatStay is how far ahead an admin can set the last day of a cat.
	maxCatStay = 730 * 24 * time.Hour
)

// AdminCat is a cat as admins see it. Its owner is named even when the public
// does not see them, and nil only for a deleted account.
type AdminCat struct {
	MyCat
	Paid int64 `json:"paid"`
	// DonationID is the donation that brought the cat, or nil.
	DonationID *uint `json:"donation_id"`
}

// DonationDeletion says why, by whom and when a donation was deleted.
type DonationDeletion struct {
	Reason string    `json:"reason"`
	By     string    `json:"by"`
	At     time.Time `json:"at"`
}

// AdminDonation is a donation as admins see it. Person is nil only for a deleted
// account.
type AdminDonation struct {
	ID        uint              `json:"id"`
	Kind      string            `json:"kind"`
	Status    string            `json:"status"`
	Amount    int64             `json:"amount"`
	Days      *int              `json:"days"`
	Anonymous bool              `json:"anonymous"`
	CreatedAt time.Time         `json:"created_at"`
	Person    *CatPerson        `json:"person"`
	Cat       *AdminCat         `json:"cat"`
	Deleted   *DonationDeletion `json:"deleted"`
}

// DonationEvent is one thing that happened to a donation or its cat. By is nil
// for what the giver did.
type DonationEvent struct {
	At   time.Time `json:"at"`
	What string    `json:"what"`
	By   *string   `json:"by"`
	Text string    `json:"text"`
}

// AdminDonationDetail is a donation with everything that happened to it.
type AdminDonationDetail struct {
	AdminDonation
	Events []DonationEvent `json:"events"`
}

// Income is the money that arrived, in toman, and how many cats live now.
type Income struct {
	ThisMonth int64 `json:"this_month"`
	Total     int64 `json:"total"`
	Gifts     int64 `json:"gifts"`
	Cats      int64 `json:"cats"`
}

// AdminCatChange says what an admin wants to change about a cat. Name starts a
// change, and the other fields that are nil then stay as they are. Hidden hides
// or shows the cat.
type AdminCatChange struct {
	Name             *string    `json:"name"`
	Activity         *string    `json:"activity"`
	CitySlug         *string    `json:"city_slug"`
	NeighborhoodSlug *string    `json:"neighborhood_slug"`
	EndsAt           *time.Time `json:"ends_at"`
	Hidden           *bool      `json:"hidden"`
	Reason           string     `json:"reason"`
}

// valid reports whether the fields that are there belong together.
func (c AdminCatChange) valid() bool {
	if c.Name == nil && (c.Activity != nil || c.CitySlug != nil || c.NeighborhoodSlug != nil || c.EndsAt != nil) {
		return false
	}
	return (c.Name != nil || c.Hidden != nil) && (c.CitySlug == nil) == (c.NeighborhoodSlug == nil)
}

// adminReason trims and checks the reason that an admin gives for an action.
func adminReason(reason string) (string, error) {
	if !validText(reason) {
		return "", ErrInvalid
	}
	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > 300 {
		return "", ErrInvalid
	}
	return reason, nil
}

// adminCatViews returns these cats as admins see them, in the same order.
func adminCatViews(tx *gorm.DB, rows []repository.CatRow) ([]AdminCat, error) {
	ids := make([]uint, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	payments, err := repository.CatPaymentsByID(tx, ids)
	if err != nil {
		return nil, mapDBError(err)
	}
	cats := make([]AdminCat, 0, len(rows))
	for _, row := range rows {
		cat := AdminCat{MyCat: myCatFromRow(row), Paid: payments[row.ID].Paid, DonationID: payments[row.ID].DonationID}
		cat.Owner = nil
		if !row.OwnerDeleted {
			cat.Owner = &CatOwner{ID: row.OwnerID, DisplayName: row.OwnerName}
		}
		cats = append(cats, cat)
	}
	return cats, nil
}

// adminCatsByID returns these cats by ID, as admins see them.
func adminCatsByID(tx *gorm.DB, ids []uint) (map[uint]AdminCat, error) {
	rows, err := repository.ListCatsByIDs(tx, ids)
	if err != nil {
		return nil, mapDBError(err)
	}
	cats, err := adminCatViews(tx, rows)
	if err != nil {
		return nil, err
	}
	byID := make(map[uint]AdminCat, len(cats))
	for _, cat := range cats {
		byID[cat.ID] = cat
	}
	return byID, nil
}

// AdminCats returns one page of every cat that was ever paid, the latest last day
// first, and how many there are.
func (s *Service) AdminCats(actorID uint, search string, limit, offset int) ([]AdminCat, int, error) {
	if err := s.can(s.DB, actorID, PermDonationsManage, nil); err != nil {
		return nil, 0, err
	}
	if offset < 0 || !validText(search) {
		return nil, 0, ErrInvalid
	}
	rows, total, err := repository.ListAdminCats(s.DB, strings.TrimSpace(search), pageLimit(limit), offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	cats, err := adminCatViews(s.DB, rows)
	return cats, int(total), err
}

// lockCat locks the owner of a cat and then reads the cat, which cannot change
// until the transaction ends, because everything that changes it locks the owner.
func lockCat(tx *gorm.DB, catID uint) (repository.CatRow, error) {
	row, err := repository.GetCatRow(tx, catID)
	if err != nil {
		return row, mapDBError(err)
	}
	if err := repository.LockUserModeration(tx, row.OwnerID); err != nil {
		return row, mapDBError(err)
	}
	row, err = repository.GetCatRow(tx, catID)
	return row, mapDBError(err)
}

// AdminUpdateCat changes a living cat, hides or shows any cat that was paid, or
// does both.
func (s *Service) AdminUpdateCat(actorID, catID uint, change AdminCatChange) (AdminCat, error) {
	var result AdminCat
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermDonationsManage, nil); err != nil {
			return err
		}
		if !change.valid() {
			return ErrInvalid
		}
		cat, err := lockCat(tx, catID)
		if err != nil {
			return err
		}
		if cat.EndsAt == nil {
			return ErrNotFound
		}

		if change.Name != nil {
			if err := s.adminChangeCat(tx, actorID, cat, change); err != nil {
				return err
			}
			// Hiding tells the owner where the cat is now.
			if cat, err = repository.GetCatRow(tx, catID); err != nil {
				return mapDBError(err)
			}
		}
		if change.Hidden != nil {
			if err := s.adminHideCat(tx, actorID, cat, *change.Hidden, change.Reason); err != nil {
				return err
			}
		}

		cats, err := adminCatsByID(tx, []uint{catID})
		result = cats[catID]
		return err
	})
	if err != nil {
		return AdminCat{}, err
	}
	return result, nil
}

func (s *Service) adminChangeCat(tx *gorm.DB, actorID uint, cat repository.CatRow, change AdminCatChange) error {
	now := s.Now()
	if !cat.EndsAt.After(now) {
		return ErrNotFound
	}
	name, err := normalizeCatName(*change.Name)
	if err != nil {
		return err
	}
	updates := map[string]any{"name": name, "updated_at": now}

	if change.Activity != nil {
		if !catActivities[*change.Activity] {
			return ErrInvalid
		}
		updates["activity"] = *change.Activity
	}
	if change.EndsAt != nil && !change.EndsAt.Equal(*cat.EndsAt) {
		if !change.EndsAt.After(now) || change.EndsAt.After(now.Add(maxCatStay)) {
			return ErrInvalid
		}
		updates["ends_at"] = *change.EndsAt
		if change.EndsAt.After(*cat.EndsAt) {
			updates["warned"] = false
		}
	}
	home := cat.NeighborhoodID
	if change.CitySlug != nil {
		if home, err = catHome(tx, cat, *change.CitySlug, *change.NeighborhoodSlug, now); err != nil {
			return err
		}
		updates["neighborhood_id"] = home
	}

	if err := repository.UpdateCat(tx, cat.ID, updates); err != nil {
		return mapDBError(err)
	}
	if err := s.recordCat(tx, actorID, cat, "changed", name, name); err != nil {
		return err
	}
	return s.notify(tx, models.Notification{UserID: cat.OwnerID, Kind: "cat_changed", NeighborhoodID: &home, Text: name})
}

func (s *Service) adminHideCat(tx *gorm.DB, actorID uint, cat repository.CatRow, hidden bool, reason string) error {
	if hidden {
		var err error
		if reason, err = adminReason(reason); err != nil {
			return err
		}
	}
	if hidden == (cat.HiddenReason != nil) {
		return ErrConflict
	}
	if hidden {
		if err := s.hideCat(tx, actorID, cat, reason); err != nil {
			return err
		}
		return s.logCat(tx, actorID, cat.OwnerID, "cat_hidden", cat.Name)
	}
	if err := s.showCat(tx, actorID, cat); err != nil {
		return err
	}
	return s.logCat(tx, actorID, cat.OwnerID, "cat_shown", cat.Name)
}

// hideCat hides a cat that is not hidden, and tells its owner why.
func (s *Service) hideCat(tx *gorm.DB, actorID uint, cat repository.CatRow, reason string) error {
	if err := repository.UpdateCat(tx, cat.ID, map[string]any{"hidden_reason": reason, "updated_at": s.Now()}); err != nil {
		return mapDBError(err)
	}
	if err := s.addCatEvent(tx, actorID, cat.ID, "hidden", reason); err != nil {
		return err
	}
	return s.notify(tx, models.Notification{
		UserID: cat.OwnerID, Kind: "cat_hidden", NeighborhoodID: &cat.NeighborhoodID, Text: reason,
	})
}

// showCat shows a hidden cat again. Nobody is told.
func (s *Service) showCat(tx *gorm.DB, actorID uint, cat repository.CatRow) error {
	if err := repository.UpdateCat(tx, cat.ID, map[string]any{"hidden_reason": nil, "updated_at": s.Now()}); err != nil {
		return mapDBError(err)
	}
	return s.addCatEvent(tx, actorID, cat.ID, "shown", "")
}

func (s *Service) addCatEvent(tx *gorm.DB, actorID, catID uint, what, text string) error {
	return mapDBError(repository.CreateCatEvent(tx, &models.CatEvent{
		CatID: catID, What: what, ByID: actorID, Text: text, CreatedAt: s.Now(),
	}))
}

// recordCat stores an event of a cat and its entry in the moderation log.
func (s *Service) recordCat(tx *gorm.DB, actorID uint, cat repository.CatRow, what, text, name string) error {
	if err := s.addCatEvent(tx, actorID, cat.ID, what, text); err != nil {
		return err
	}
	return s.logCat(tx, actorID, cat.OwnerID, "cat_"+what, name)
}

// logCat logs an action on a cat or a donation. The log has no column for these,
// so it keeps whose it is, and the name or the number as the reason.
func (s *Service) logCat(tx *gorm.DB, actorID, userID uint, action, name string) error {
	return s.logAction(tx, models.ModerationAction{
		ActorID: actorID, Action: action, TargetUserID: &userID, Reason: name, CreatedAt: s.Now(),
	})
}

// SetCatPrice sets what one week of a breed costs, in toman. Donations that have
// started keep their amount.
func (s *Service) SetCatPrice(actorID uint, breed string, weeklyPrice int64) error {
	if err := s.can(s.DB, actorID, PermDonationsManage, nil); err != nil {
		return err
	}
	if !catBreeds[breed] || weeklyPrice < minWeeklyPrice || weeklyPrice > maxWeeklyPrice {
		return ErrInvalid
	}
	return mapDBError(repository.SaveCatPrice(s.DB, models.CatPrice{Breed: breed, WeeklyPrice: weeklyPrice}))
}

func adminDonationViews(tx *gorm.DB, rows []repository.DonationRow) ([]AdminDonation, error) {
	catIDs := []uint{}
	for _, row := range rows {
		if row.CatID != nil {
			catIDs = append(catIDs, *row.CatID)
		}
	}
	cats, err := adminCatsByID(tx, catIDs)
	if err != nil {
		return nil, err
	}

	views := make([]AdminDonation, 0, len(rows))
	for _, row := range rows {
		view := AdminDonation{
			ID: row.ID, Kind: row.Kind, Status: row.Status, Amount: row.Amount, Days: row.Days,
			Anonymous: row.Anonymous, CreatedAt: row.CreatedAt,
		}
		if !row.PersonDeleted {
			view.Person = &CatPerson{ID: row.UserID, DisplayName: row.PersonName}
		}
		if row.CatID != nil {
			if cat, ok := cats[*row.CatID]; ok {
				view.Cat = &cat
			}
		}
		if row.DeletedAt != nil {
			view.Deleted = &DonationDeletion{Reason: *row.DeleteReason, By: row.DeletedByName, At: *row.DeletedAt}
		}
		views = append(views, view)
	}
	return views, nil
}

// AdminDonations returns one page of the donations, newest first, and how many
// match. Status is that of the payment, or deleted. Empty means all.
func (s *Service) AdminDonations(actorID uint, search, status string, limit, offset int) ([]AdminDonation, int, error) {
	if err := s.can(s.DB, actorID, PermDonationsManage, nil); err != nil {
		return nil, 0, err
	}
	switch status {
	case "", "pending", "paid", "cancelled", "failed", "deleted":
	default:
		return nil, 0, ErrInvalid
	}
	if offset < 0 || !validText(search) {
		return nil, 0, ErrInvalid
	}
	rows, total, err := repository.ListAdminDonations(s.DB, strings.TrimSpace(search), status, pageLimit(limit), offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	views, err := adminDonationViews(s.DB, rows)
	return views, int(total), err
}

// AdminDonation returns one donation with everything that happened to it.
func (s *Service) AdminDonation(actorID, donationID uint) (AdminDonationDetail, error) {
	if err := s.can(s.DB, actorID, PermDonationsManage, nil); err != nil {
		return AdminDonationDetail{}, err
	}
	return adminDonationDetail(s.DB, donationID)
}

func adminDonationDetail(tx *gorm.DB, donationID uint) (AdminDonationDetail, error) {
	row, err := repository.GetAdminDonation(tx, donationID)
	if err != nil {
		return AdminDonationDetail{}, mapDBError(err)
	}
	views, err := adminDonationViews(tx, []repository.DonationRow{row})
	if err != nil {
		return AdminDonationDetail{}, err
	}
	detail := AdminDonationDetail{
		AdminDonation: views[0],
		Events:        []DonationEvent{{At: row.CreatedAt, What: "started"}},
	}
	if row.FinishedAt != nil {
		detail.Events = append(detail.Events, DonationEvent{At: *row.FinishedAt, What: row.Status})
	}
	if row.CatID != nil {
		events, err := repository.ListCatEvents(tx, *row.CatID)
		if err != nil {
			return AdminDonationDetail{}, mapDBError(err)
		}
		for _, event := range events {
			detail.Events = append(detail.Events, DonationEvent{
				At: event.CreatedAt, What: event.What, By: &event.ByName, Text: event.Text,
			})
		}
	}
	if deleted := detail.Deleted; deleted != nil {
		detail.Events = append(detail.Events, DonationEvent{
			At: deleted.At, What: "deleted", By: &deleted.By, Text: deleted.Reason,
		})
	}
	return detail, nil
}

// DeleteDonation takes back what a donation gave, and tells the person why. The
// payment stays in the accounts, and no money goes back.
func (s *Service) DeleteDonation(actorID, donationID uint, reason string) (AdminDonationDetail, error) {
	var result AdminDonationDetail
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermDonationsManage, nil); err != nil {
			return err
		}
		reason, err := adminReason(reason)
		if err != nil {
			return err
		}

		// The person, the donation and then the cat, as in FinishPayment.
		donation, err := repository.GetAdminDonation(tx, donationID)
		if err != nil {
			return mapDBError(err)
		}
		if err := repository.LockUserModeration(tx, donation.UserID); err != nil {
			return mapDBError(err)
		}
		if donation.Donation, err = repository.GetDonationForUpdate(tx, donationID); err != nil {
			return mapDBError(err)
		}
		if donation.DeletedAt != nil {
			return ErrConflict
		}

		now := s.Now()
		var place *uint
		if donation.CatID != nil {
			cat, err := repository.GetCatForUpdate(tx, *donation.CatID)
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return mapDBError(err)
			}
			if err == nil {
				place = &cat.NeighborhoodID
				if err := takeBackDays(tx, donation.Donation, cat, now); err != nil {
					return err
				}
			}
		}
		if err := repository.DeleteDonation(tx, donationID, actorID, reason, now); err != nil {
			return mapDBError(err)
		}
		if err := s.logCat(tx, actorID, donation.UserID, "donation_deleted", strconv.FormatUint(uint64(donationID), 10)); err != nil {
			return err
		}
		if err := s.notify(tx, models.Notification{
			UserID: donation.UserID, Kind: "donation_deleted", NeighborhoodID: place, Text: reason,
		}); err != nil {
			return err
		}
		result, err = adminDonationDetail(tx, donationID)
		return err
	})
	if err != nil {
		return AdminDonationDetail{}, err
	}
	return result, nil
}

// takeBackDays ends the stay of a cat without the donation that brought it, or
// makes it shorter without one that added days. It never makes it longer.
func takeBackDays(tx *gorm.DB, donation models.Donation, cat models.Cat, now time.Time) error {
	if donation.Status != "paid" || cat.EndsAt == nil {
		return nil
	}
	endsAt := now
	if donation.Kind == "extend" {
		endsAt = cat.EndsAt.Add(-time.Duration(*donation.Days) * 24 * time.Hour)
	}
	if !endsAt.Before(*cat.EndsAt) {
		return nil
	}
	return mapDBError(repository.UpdateCat(tx, cat.ID, map[string]any{"ends_at": endsAt, "updated_at": now}))
}

// Income returns the money that arrived. Deleted donations count too, because
// their money did arrive. The month is the current one in UTC.
func (s *Service) Income(actorID uint) (Income, error) {
	if err := s.can(s.DB, actorID, PermDonationsManage, nil); err != nil {
		return Income{}, err
	}
	now := s.Now().UTC()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	money, err := repository.SumPaidDonations(s.DB, month, month.AddDate(0, 1, 0))
	if err != nil {
		return Income{}, mapDBError(err)
	}
	cats, err := repository.CountLivingCats(s.DB, now)
	if err != nil {
		return Income{}, mapDBError(err)
	}
	return Income{ThisMonth: money.Month, Total: money.Total, Gifts: money.Gifts, Cats: cats}, nil
}
