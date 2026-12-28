package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
)

const (
	sessionLifetime     = 7 * 24 * time.Hour
	longSessionLifetime = 30 * 24 * time.Hour

	sessionTokenBytes = 32
)

// CreateSession starts a session and returns its raw token, which is not stored
// and cannot be recovered. Banned users can have sessions.
func (s *Service) CreateSession(userID uint, staySignedIn bool) (rawToken string, expiresAt time.Time, err error) {
	if userID == 0 {
		return "", time.Time{}, ErrInvalid
	}
	if _, err := repository.GetUserByID(s.DB, userID); err != nil {
		return "", time.Time{}, mapDBError(err)
	}

	randomBytes := make([]byte, sessionTokenBytes)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", time.Time{}, err
	}
	token := hex.EncodeToString(randomBytes)

	lifetime := sessionLifetime
	if staySignedIn {
		lifetime = longSessionLifetime
	}
	// timestamptz keeps microseconds, so the returned time matches the row.
	now := s.Now().Truncate(time.Microsecond)

	session := models.Session{
		UserID:    userID,
		TokenHash: hashSessionToken(token),
		ExpiresAt: now.Add(lifetime),
		CreatedAt: now,
	}
	if err := repository.CreateSession(s.DB, &session); err != nil {
		return "", time.Time{}, mapDBError(err)
	}

	return token, session.ExpiresAt, nil
}

// SessionUser returns the user of an unexpired session, read afresh so that
// role and ban changes apply at once. It does not extend the session.
func (s *Service) SessionUser(rawToken string) (models.User, error) {
	if !validSessionToken(rawToken) {
		return models.User{}, ErrNotFound
	}

	session, err := repository.GetUnexpiredSession(s.DB, hashSessionToken(rawToken), s.Now())
	if err != nil {
		return models.User{}, mapDBError(err)
	}

	user, err := repository.GetUserByID(s.DB, session.UserID)
	if err != nil {
		return models.User{}, mapDBError(err)
	}

	user.PasswordHash = ""
	return user, nil
}

// DeleteSession ends one session. A token with no session is not an error.
func (s *Service) DeleteSession(rawToken string) error {
	if !validSessionToken(rawToken) {
		return nil
	}
	return mapDBError(repository.DeleteSessionByHash(s.DB, hashSessionToken(rawToken)))
}

// DeleteUserSessions ends every session of one user.
func (s *Service) DeleteUserSessions(userID uint) error {
	if userID == 0 {
		return ErrInvalid
	}
	return mapDBError(repository.DeleteSessionsByUser(s.DB, userID))
}

// DeleteOtherSessions ends every session of one user except the one with this token.
func (s *Service) DeleteOtherSessions(userID uint, keepToken string) error {
	if userID == 0 {
		return ErrInvalid
	}
	return mapDBError(repository.DeleteOtherSessions(s.DB, userID, hashSessionToken(keepToken)))
}

// DeleteExpiredSessions removes the sessions that can no longer be used.
func (s *Service) DeleteExpiredSessions() error {
	return mapDBError(repository.DeleteSessionsExpiredBy(s.DB, s.Now()))
}

func validSessionToken(rawToken string) bool {
	decoded, err := hex.DecodeString(rawToken)
	return err == nil && len(decoded) == sessionTokenBytes
}

func hashSessionToken(rawToken string) string {
	hash := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(hash[:])
}
