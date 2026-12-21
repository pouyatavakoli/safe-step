package service

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var ErrInvalid = errors.New("invalid")
var ErrNotAllowed = errors.New("not allowed")
var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

// mapDBError converts database constraint failures to the shared service errors.
// PostgreSQL drivers expose SQLSTATE via SQLState(); this avoids importing
// a particular driver in the service layer. Unexpected errors are preserved.
func mapDBError(err error) error {
	if err == nil {
		return nil
	}

	var shared error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		shared = ErrNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		shared = ErrConflict
	case errors.Is(err, gorm.ErrForeignKeyViolated),
		errors.Is(err, gorm.ErrCheckConstraintViolated):
		shared = ErrInvalid
	default:
		var state interface{ SQLState() string }
		if errors.As(err, &state) {
			switch state.SQLState() {
			case "23505":
				shared = ErrConflict
			case "23503", "23514", "23502", "22001":
				shared = ErrInvalid
			}
		}
	}
	if shared != nil {
		return fmt.Errorf("%w: %w", shared, err)
	}
	return err
}
