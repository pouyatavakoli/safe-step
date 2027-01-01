package service

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"errors"

	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"

	"gorm.io/gorm"
)

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))

	if email == "" || len(email) > 254 || !validText(email) {
		return "", ErrInvalid
	}

	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", ErrInvalid
	}

	return email, nil
}

func validatePassword(password string) error {
	if len(password) < 8 || len(password) > 72 {
		return ErrInvalid
	}
	return nil
}
func normalizeDisplayName(raw string) (string, error) {
	name := strings.TrimSpace(raw)

	if !validText(name) {
		return "", ErrInvalid
	}

	count := utf8.RuneCountInString(name)
	if count < 1 || count > 60 {
		return "", ErrInvalid
	}

	return name, nil
}

func (s *Service) Register(email string, password string, displayName string) (models.User, error) {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return models.User{}, err
	}

	if err := validatePassword(password); err != nil {
		return models.User{}, err
	}

	normalizedName, err := normalizeDisplayName(displayName)
	if err != nil {
		return models.User{}, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{
		Email:        normalizedEmail,
		PasswordHash: string(hashedPassword),
		DisplayName:  normalizedName,
		Bio:          "",
		AvatarURL:    "",
		IsVerified:   false,
		IsAdmin:      false,
		PostKarma:    0,
		CommentKarma: 0,
		TrustScore:   1,
	}

	if err := repository.CreateUser(s.DB, &user); err != nil {
		return models.User{}, mapDBError(err)
	}

	user.PasswordHash = ""

	return user, nil
}

func (s *Service) Authenticate(email string, password string) (models.User, error) {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return models.User{}, ErrNotAllowed
	}

	user, err := repository.GetUserByEmail(s.DB, normalizedEmail)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = bcrypt.CompareHashAndPassword(
				[]byte("$2a$10$p58lPszZdeKYMaJRmtID5eantcAQbgQS7d6mXrEr3gr765BS.9qj."),
				[]byte(password),
			)
			return models.User{}, ErrNotAllowed
		}
		return models.User{}, mapDBError(err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	); err != nil {
		return models.User{}, ErrNotAllowed
	}

	user.PasswordHash = ""
	return user, nil
}

// UserByEmail looks up an account by email for the recovery endpoints.
// Invalid and unknown addresses both return ErrInvalid/ErrNotFound so callers
// can give one uniform answer. The password hash is never returned.
func (s *Service) UserByEmail(email string) (models.User, error) {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return models.User{}, err
	}

	user, err := repository.GetUserByEmail(s.DB, normalizedEmail)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.User{}, ErrNotFound
		}
		return models.User{}, mapDBError(err)
	}

	user.PasswordHash = ""
	return user, nil
}

func (s *Service) Profile(userID uint) (models.User, error) {
	user, err := repository.GetUserByID(s.DB, userID)
	if err != nil {
		return models.User{}, mapDBError(err)
	}

	user.PasswordHash = ""

	return user, nil
}

func (s *Service) UpdateProfile(
	userID uint,
	displayName *string,
	bio *string,
	avatarURL *string,
) (models.User, error) {
	if displayName == nil && bio == nil && avatarURL == nil {
		return models.User{}, ErrInvalid
	}

	updates := make(map[string]any)

	if displayName != nil {
		name, err := normalizeDisplayName(*displayName)
		if err != nil {
			return models.User{}, err
		}
		updates["display_name"] = name
	}

	if bio != nil {
		if !validText(*bio) {
			return models.User{}, ErrInvalid
		}

		value := strings.TrimSpace(*bio)
		if utf8.RuneCountInString(value) > 500 {
			return models.User{}, ErrInvalid
		}
		updates["bio"] = value
	}

	if avatarURL != nil {
		if !validText(*avatarURL) {
			return models.User{}, ErrInvalid
		}

		value := strings.TrimSpace(*avatarURL)
		if utf8.RuneCountInString(value) > 500 {
			return models.User{}, ErrInvalid
		}

		if value != "" {
			parsed, err := url.Parse(value)
			if err != nil ||
				(parsed.Scheme != "http" && parsed.Scheme != "https") ||
				parsed.Hostname() == "" ||
				parsed.User != nil ||
				parsed.Opaque != "" {
				return models.User{}, ErrInvalid
			}
		}

		updates["avatar_url"] = value
	}

	var updatedUser models.User

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, userID); err != nil {
			return err
		}

		if err := repository.UpdateUserProfile(tx, userID, updates); err != nil {
			return mapDBError(err)
		}

		user, err := repository.GetUserByID(tx, userID)
		if err != nil {
			return mapDBError(err)
		}

		updatedUser = user
		return nil
	})
	if err != nil {
		return models.User{}, err
	}

	updatedUser.PasswordHash = ""
	return updatedUser, nil
}

func (s *Service) SetCityRelationship(
	userID uint,
	cityID uint,
	relationship string,
) (models.UserCity, error) {

	if userID == 0 || cityID == 0 {
		return models.UserCity{}, ErrInvalid
	}

	relationship = strings.TrimSpace(relationship)

	switch relationship {
	case "resident", "frequent_visitor", "tourist":
	default:
		return models.UserCity{}, ErrInvalid
	}

	var userCity models.UserCity

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		if err := s.ensureCanWrite(tx, userID); err != nil {
			return err
		}

		city, err := repository.GetCityByID(tx, cityID)
		if err != nil {
			return mapDBError(err)
		}
		if city.Status != "open" {
			return ErrNotFound
		}

		userCity = models.UserCity{
			UserID:       userID,
			CityID:       cityID,
			Relationship: relationship,
		}

		if err := repository.UpsertUserCity(tx, &userCity); err != nil {
			return mapDBError(err)
		}

		return nil
	})

	if err != nil {
		return models.UserCity{}, err
	}

	return userCity, nil
}

// RemoveCityRelationship removes the link between a user and a city. A missing
// link is not an error.
func (s *Service) RemoveCityRelationship(userID, cityID uint) error {
	if userID == 0 || cityID == 0 {
		return ErrInvalid
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, userID); err != nil {
			return err
		}
		return mapDBError(repository.DeleteUserCity(tx, userID, cityID))
	})
}

func (s *Service) CreateToken(userID uint, purpose string) (string, error) {
	if userID == 0 {
		return "", ErrInvalid
	}

	var duration time.Duration

	switch purpose {
	case "password_reset":
		duration = time.Hour

	case "email_verify":
		duration = 24 * time.Hour

	default:
		return "", ErrInvalid
	}

	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	rawToken := hex.EncodeToString(randomBytes)

	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])

	userToken := models.UserToken{
		UserID:    userID,
		TokenHash: tokenHash,
		Purpose:   purpose,
		ExpiresAt: s.Now().Add(duration),
	}

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		if purpose == "password_reset" {
			if _, err := repository.GetUserByID(tx, userID); err != nil {
				return mapDBError(err)
			}
		} else {
			if err := s.ensureCanWrite(tx, userID); err != nil {
				return err
			}
		}

		if err := repository.CreateUserToken(tx, &userToken); err != nil {
			return mapDBError(err)
		}

		return nil
	})

	if err != nil {
		return "", err
	}

	return rawToken, nil
}

func (s *Service) ResetPassword(
	rawToken string,
	newPassword string,
) error {
	if len(rawToken) != 64 {
		return ErrInvalid
	}

	decoded, err := hex.DecodeString(rawToken)
	if err != nil || len(decoded) != 32 {
		return ErrInvalid
	}

	if err := validatePassword(newPassword); err != nil {
		return err
	}

	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(newPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	tokenInfo, err := repository.GetPasswordResetTokenByHash(
		s.DB,
		tokenHash,
	)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalid
	}
	if err != nil {
		return mapDBError(err)
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := repository.LockUserForPasswordReset(
			tx,
			tokenInfo.UserID,
		); err != nil {
			return mapDBError(err)
		}

		token, err := repository.GetPasswordResetTokenForUpdate(
			tx,
			tokenHash,
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalid
		}
		if err != nil {
			return mapDBError(err)
		}

		now := s.Now()

		if token.UserID != tokenInfo.UserID ||
			token.UsedAt != nil ||
			!now.Before(token.ExpiresAt) {
			return ErrInvalid
		}

		if err := repository.UpdateUserPasswordHash(
			tx,
			token.UserID,
			string(hashedPassword),
		); err != nil {
			return mapDBError(err)
		}

		if err := repository.InvalidateUnusedPasswordResetTokens(
			tx,
			token.UserID,
			now,
		); err != nil {
			return mapDBError(err)
		}

		// End every session in the same transaction as the password change.
		if err := repository.DeleteSessionsByUser(tx, token.UserID); err != nil {
			return mapDBError(err)
		}

		return nil
	})
}

func (s *Service) VerifyEmail(rawToken string) error {
	if len(rawToken) != 64 {
		return ErrInvalid
	}

	decoded, err := hex.DecodeString(rawToken)
	if err != nil || len(decoded) != 32 {
		return ErrInvalid
	}

	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])

	return s.DB.Transaction(func(tx *gorm.DB) error {
		token, err := repository.GetEmailVerifyTokenForUpdate(
			tx,
			tokenHash,
		)

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalid
		}
		if err != nil {
			return mapDBError(err)
		}

		now := s.Now()

		if token.UsedAt != nil || !now.Before(token.ExpiresAt) {
			return ErrInvalid
		}

		if err := s.ensureCanWrite(tx, token.UserID); err != nil {
			return err
		}

		if err := repository.MarkUserTokenUsed(
			tx,
			token.ID,
			now,
		); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvalid
			}
			return mapDBError(err)
		}

		if err := repository.MarkUserVerified(
			tx,
			token.UserID,
		); err != nil {
			return mapDBError(err)
		}

		return nil
	})
}

// checkPassword returns the user when the password is theirs. A wrong password
// is ErrNotAllowed.
func (s *Service) checkPassword(userID uint, password string) (models.User, error) {
	user, err := repository.GetUserByID(s.DB, userID)
	if err != nil {
		return models.User{}, mapDBError(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return models.User{}, ErrNotAllowed
	}
	return user, nil
}

// ChangeEmail gives a user a new, unverified email address. An address in use,
// their own included, is ErrConflict.
func (s *Service) ChangeEmail(userID uint, email, password string) error {
	user, err := s.checkPassword(userID, password)
	if err != nil {
		return err
	}
	address, err := normalizeEmail(email)
	if err != nil {
		return err
	}
	if address == user.Email {
		return ErrConflict
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		// A link that went to the old address must not verify the new one, or
		// reset the password.
		if err := repository.InvalidateUserTokens(tx, userID, s.Now()); err != nil {
			return mapDBError(err)
		}
		return mapDBError(repository.UpdateUserProfile(tx, userID, map[string]any{
			"email":       address,
			"is_verified": false,
		}))
	})
}

// ChangePassword gives a user a new password and ends every session except the
// one with keepToken.
func (s *Service) ChangePassword(userID uint, current, password, keepToken string) error {
	if _, err := s.checkPassword(userID, current); err != nil {
		return err
	}
	if err := validatePassword(password); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := repository.UpdateUserPasswordHash(tx, userID, string(hash)); err != nil {
			return mapDBError(err)
		}
		if err := repository.InvalidateUnusedPasswordResetTokens(tx, userID, s.Now()); err != nil {
			return mapDBError(err)
		}
		return mapDBError(repository.DeleteOtherSessions(tx, userID, hashSessionToken(keepToken)))
	})
}

// DeleteAccount deletes a user with their sessions, anonymous reviews, waiting
// images, city links, applications and grants. Their other reviews, comments and
// votes stay without a name. The owner cannot leave, which is ErrConflict.
func (s *Service) DeleteAccount(userID uint, password string) error {
	user, err := s.checkPassword(userID, password)
	if err != nil {
		return err
	}
	if user.IsOwner != nil && *user.IsOwner {
		return ErrConflict
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		// The locks are in the order that repository/scores.go describes.
		if err := repository.LockUserModeration(tx, userID); err != nil {
			return mapDBError(err)
		}
		rated, err := repository.ListRatedNeighborhoodIDsByUser(tx, userID)
		if err != nil {
			return mapDBError(err)
		}
		for _, id := range rated {
			if err := repository.LockNeighborhoodForScore(tx, id); err != nil {
				return mapDBError(err)
			}
		}
		anonymous, err := repository.LockAnonymousReviews(tx, userID)
		if err != nil {
			return mapDBError(err)
		}
		if err := repository.LockAuthorsForScore(tx, rated); err != nil {
			return mapDBError(err)
		}

		for _, id := range anonymous {
			if err := repository.DeleteReviewParts(tx, id); err != nil {
				return mapDBError(err)
			}
		}
		if err := repository.DeleteReviewsForGood(tx, anonymous, s.Now()); err != nil {
			return mapDBError(err)
		}
		if err := repository.DeleteWaitingImages(tx, userID); err != nil {
			return mapDBError(err)
		}
		if err := repository.DeleteUser(tx, userID, s.Now()); err != nil {
			return mapDBError(err)
		}
		return s.recalculateAll(tx, rated)
	})
}
