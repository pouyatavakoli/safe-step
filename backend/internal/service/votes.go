package service

import (
	"errors"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

// Vote records or withdraws a user's vote on one content item inside a single
// transaction. Value must be -1, 0 or 1; 0 withdraws an existing vote. A vote on
// a review with stars changes the scores of the neighborhood.
func (s *Service) Vote(userID, contentID uint, value int) error {
	if value != -1 && value != 0 && value != 1 {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, userID); err != nil {
			return err
		}

		content, err := lockContent(tx, contentID)
		if err != nil {
			return err
		}

		if content.AuthorID == userID {
			return ErrNotAllowed
		}
		if content.Status != models.ContentStatusVisible {
			return ErrNotAllowed
		}
		if err := s.ensureOpenCity(tx, content.NeighborhoodID); err != nil {
			return err
		}

		existing, err := repository.GetContentVote(tx, userID, contentID)
		oldValue := 0
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			oldValue = 0
		case err != nil:
			return mapDBError(err)
		default:
			oldValue = existing.Value
		}

		if oldValue == value {
			return nil
		}

		rated, err := repository.HasStars(tx, contentID)
		if err != nil {
			return mapDBError(err)
		}
		// Lock the authors before the new vote points at the voter: a voter who
		// deletes their account at this moment waits for both.
		if rated {
			err = lockForScores(tx, []uint{content.NeighborhoodID})
		} else {
			err = mapDBError(repository.LockAuthor(tx, content.AuthorID))
		}
		if err != nil {
			return err
		}

		switch value {
		case 0:
			if err := repository.DeleteContentVote(tx, userID, contentID); err != nil {
				return mapDBError(err)
			}
		case 1, -1:
			if existing == nil {
				vote := models.ContentVote{
					UserID:    userID,
					ContentID: contentID,
					Value:     value,
					CreatedAt: s.Now(),
					UpdatedAt: s.Now(),
				}
				if err := repository.CreateContentVote(tx, &vote); err != nil {
					return mapDBError(err)
				}
			} else {
				if err := repository.UpdateContentVoteValue(tx, userID, contentID, value); err != nil {
					return mapDBError(err)
				}
			}
		}

		upvotes, downvotes, err := repository.CountVotes(tx, contentID)
		if err != nil {
			return mapDBError(err)
		}
		score := int(upvotes - downvotes)
		if err := repository.UpdateContentCounters(tx, contentID, int(upvotes), int(downvotes), score); err != nil {
			return mapDBError(err)
		}

		// The karma of a person is public. It must not move with the votes on a
		// review that hides its author.
		if !content.IsAnonymous {
			if err := repository.IncrementAuthorKarma(tx, content.AuthorID, content.Kind, value-oldValue); err != nil {
				return mapDBError(err)
			}
		}

		if rated {
			return s.recalculate(tx, content.NeighborhoodID)
		}
		return nil
	})
}
