package service

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

const maxAspectLabelLen = 60

// AspectStars is how many stars a review gives one aspect. 5 is always best.
type AspectStars struct {
	AspectID uint
	Stars    int
}

// Aspects returns the aspects that a new review can rate.
func (s *Service) Aspects() ([]models.Aspect, error) {
	aspects, err := repository.ListAspects(s.DB, true)
	return aspects, mapDBError(err)
}

// AdminAspects returns every aspect, also the ones that are switched off. It
// requires the global safety.manage permission, like every change to them.
func (s *Service) AdminAspects(actorID uint) ([]models.Aspect, error) {
	if err := s.Can(actorID, PermSafetyManage, nil); err != nil {
		return nil, err
	}
	aspects, err := repository.ListAspects(s.DB, false)
	return aspects, mapDBError(err)
}

// AddAspect adds an active aspect at the end and returns the new list.
func (s *Service) AddAspect(actorID uint, label string) ([]models.Aspect, error) {
	return s.changeAspects(actorID, func(tx *gorm.DB, aspects []models.Aspect) error {
		label, err := aspectLabel(aspects, 0, label)
		if err != nil {
			return err
		}
		aspect := models.Aspect{Label: label, IsActive: true, SortOrder: 1}
		var maxID uint
		for _, other := range aspects {
			maxID = max(maxID, other.ID)
			aspect.SortOrder = max(aspect.SortOrder, other.SortOrder+1)
		}
		aspect.Key = fmt.Sprintf("aspect_%d", maxID+1)
		return mapDBError(repository.CreateAspect(tx, &aspect))
	})
}

// UpdateAspect changes the given fields of an aspect and returns the new list.
// Nil keeps a field. Switching an aspect off or on changes the scores.
func (s *Service) UpdateAspect(actorID, id uint, label *string, isActive *bool) ([]models.Aspect, error) {
	return s.changeAspects(actorID, func(tx *gorm.DB, aspects []models.Aspect) error {
		for _, aspect := range aspects {
			if aspect.ID != id {
				continue
			}
			wasActive := aspect.IsActive
			if label != nil {
				var err error
				if aspect.Label, err = aspectLabel(aspects, id, *label); err != nil {
					return err
				}
			}
			if isActive != nil {
				aspect.IsActive = *isActive
			}
			if err := repository.UpdateAspect(tx, &aspect); err != nil {
				return mapDBError(err)
			}
			if aspect.IsActive == wasActive {
				return nil
			}
			return s.recalculateForAspect(tx, id)
		}
		return ErrNotFound
	})
}

// changeAspects runs change with the current list while nobody else can change
// it, and returns the list after it.
func (s *Service) changeAspects(
	actorID uint,
	change func(tx *gorm.DB, aspects []models.Aspect) error,
) ([]models.Aspect, error) {
	var after []models.Aspect
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermSafetyManage, nil); err != nil {
			return err
		}
		if err := repository.LockAspects(tx); err != nil {
			return mapDBError(err)
		}
		before, err := repository.ListAspects(tx, false)
		if err != nil {
			return mapDBError(err)
		}
		if err := change(tx, before); err != nil {
			return err
		}
		after, err = repository.ListAspects(tx, false)
		return mapDBError(err)
	})
	if err != nil {
		return nil, err
	}
	return after, nil
}

// aspectLabel returns a valid label for the aspect with this id. No other aspect
// may have the same one, in any case.
func aspectLabel(aspects []models.Aspect, id uint, label string) (string, error) {
	label = strings.TrimSpace(label)
	if label == "" || !validText(label) || utf8.RuneCountInString(label) > maxAspectLabelLen {
		return "", ErrInvalid
	}
	for _, other := range aspects {
		if other.ID != id && strings.EqualFold(other.Label, label) {
			return "", ErrConflict
		}
	}
	return label, nil
}

// setReviewAspects replaces the ratings of a review. An aspect that is switched
// off is allowed only when the review has it already. The caller recalculates
// the scores.
func (s *Service) setReviewAspects(tx *gorm.DB, contentID uint, ratings []AspectStars) error {
	ids := make([]uint, 0, len(ratings))
	rows := make([]models.ReviewAspect, 0, len(ratings))
	seen := make(map[uint]bool, len(ratings))
	for _, rating := range ratings {
		// An ID that does not fit in a PostgreSQL bigint belongs to no aspect.
		if rating.AspectID == 0 || rating.AspectID > math.MaxInt64 || seen[rating.AspectID] ||
			rating.Stars < 1 || rating.Stars > 5 {
			return ErrInvalid
		}
		seen[rating.AspectID] = true
		ids = append(ids, rating.AspectID)
		rows = append(rows, models.ReviewAspect{ContentID: contentID, AspectID: rating.AspectID, Stars: rating.Stars})
	}
	all, err := repository.ListAspects(tx, false)
	if err != nil {
		return mapDBError(err)
	}
	// This also keeps a very long list away from the limit of PostgreSQL.
	if len(ids) > len(all) {
		return ErrInvalid
	}
	aspects, err := repository.ShareAspects(tx, ids)
	if err != nil {
		return mapDBError(err)
	}
	if len(aspects) != len(ids) {
		return ErrInvalid
	}
	existing, err := repository.ListReviewAspects(tx, []uint{contentID})
	if err != nil {
		return mapDBError(err)
	}
	had := make(map[uint]bool)
	for _, row := range existing[contentID] {
		had[row.AspectID] = true
	}
	for _, aspect := range aspects {
		if !aspect.IsActive && !had[aspect.ID] {
			return ErrInvalid
		}
	}
	return mapDBError(repository.ReplaceReviewAspects(tx, contentID, rows))
}
