package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

// sessionService returns a service whose clock the test can move.
func sessionService(t *testing.T) (*Service, *time.Time) {
	t.Helper()

	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	s := New(testutil.NewDB(t))
	s.Now = func() time.Time { return now }
	return s, &now
}

func mustCreateSession(t *testing.T, s *Service, userID uint, staySignedIn bool) (string, time.Time) {
	t.Helper()

	token, expiresAt, err := s.CreateSession(userID, staySignedIn)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	return token, expiresAt
}

func TestSession_CreateAndRead(t *testing.T) {
	s, _ := sessionService(t)
	user := testutil.User(t, s.DB)

	first, _ := mustCreateSession(t, s, user.ID, false)
	second, _ := mustCreateSession(t, s, user.ID, false)

	if decoded, err := hex.DecodeString(first); err != nil || len(decoded) != 32 {
		t.Fatalf("token %q is not 32 hex-encoded bytes", first)
	}
	if first == second {
		t.Fatal("two sessions share a token")
	}

	got, err := s.SessionUser(first)
	if err != nil {
		t.Fatalf("SessionUser: %v", err)
	}
	if got.ID != user.ID || got.PasswordHash != "" {
		t.Fatalf("got user %d with hash %q", got.ID, got.PasswordHash)
	}

	// The user is read on every call, so a role change applies at once.
	if err := s.DB.Model(&user).Update("is_admin", true).Error; err != nil {
		t.Fatalf("make admin: %v", err)
	}
	got, err = s.SessionUser(first)
	if err != nil || !got.IsAdmin {
		t.Fatalf("SessionUser after role change = %+v, %v", got, err)
	}

	for name, token := range map[string]string{
		"empty":   "",
		"short":   "abcd",
		"not hex": strings.Repeat("z", 64),
		"long":    first + "00",
		"unknown": strings.Repeat("0", 64),
	} {
		if _, err := s.SessionUser(token); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s token: err = %v, want ErrNotFound", name, err)
		}
	}

	if _, _, err := s.CreateSession(0, false); !errors.Is(err, ErrInvalid) {
		t.Errorf("CreateSession(0) = %v, want ErrInvalid", err)
	}
	if _, _, err := s.CreateSession(user.ID+1000, false); !errors.Is(err, ErrNotFound) {
		t.Errorf("CreateSession(unknown) = %v, want ErrNotFound", err)
	}
}

func TestSession_Lifetimes(t *testing.T) {
	s, now := sessionService(t)
	user := testutil.User(t, s.DB)
	start := *now

	for _, tc := range []struct {
		name         string
		staySignedIn bool
		lifetime     time.Duration
	}{
		{"7 days", false, 7 * 24 * time.Hour},
		{"30 days", true, 30 * 24 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*now = start
			token, expiresAt := mustCreateSession(t, s, user.ID, tc.staySignedIn)
			want := start.Add(tc.lifetime)
			if !expiresAt.Equal(want) {
				t.Fatalf("expiresAt = %v, want %v", expiresAt, want)
			}

			*now = want.Add(-time.Second)
			if _, err := s.SessionUser(token); err != nil {
				t.Fatalf("SessionUser before expiry: %v", err)
			}

			// Using the session must not have extended it.
			var stored models.Session
			if err := s.DB.Where("token_hash = ?", hashSessionToken(token)).First(&stored).Error; err != nil {
				t.Fatalf("load session: %v", err)
			}
			if !stored.ExpiresAt.Equal(want) {
				t.Fatalf("stored expiry = %v, want %v", stored.ExpiresAt, want)
			}
		})
	}
}

func TestSession_StoresOnlyHash(t *testing.T) {
	s, _ := sessionService(t)
	user := testutil.User(t, s.DB)
	token, _ := mustCreateSession(t, s, user.ID, false)

	var stored models.Session
	if err := s.DB.First(&stored).Error; err != nil {
		t.Fatalf("load session: %v", err)
	}
	hash := sha256.Sum256([]byte(token))
	if stored.TokenHash != hex.EncodeToString(hash[:]) || stored.TokenHash == token {
		t.Fatalf("stored hash %q is not the SHA-256 of the token", stored.TokenHash)
	}

	// The hash itself must not work as a token.
	if _, err := s.SessionUser(stored.TokenHash); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SessionUser(hash) = %v, want ErrNotFound", err)
	}
}

func TestSession_Expired(t *testing.T) {
	s, now := sessionService(t)
	user := testutil.User(t, s.DB)
	token, expiresAt := mustCreateSession(t, s, user.ID, false)

	for _, at := range []time.Time{expiresAt, expiresAt.Add(time.Hour)} {
		*now = at
		if _, err := s.SessionUser(token); !errors.Is(err, ErrNotFound) {
			t.Fatalf("SessionUser at %v = %v, want ErrNotFound", at, err)
		}
	}
}

func TestSession_BannedUser(t *testing.T) {
	s, _ := sessionService(t)
	user := testutil.User(t, s.DB)
	testutil.Ban(t, s.DB, user, nil)

	token, _ := mustCreateSession(t, s, user.ID, false)

	got, err := s.SessionUser(token)
	if err != nil || got.ID != user.ID {
		t.Fatalf("SessionUser = user %d, %v", got.ID, err)
	}
}

func countSessions(t *testing.T, s *Service) int64 {
	t.Helper()

	var count int64
	if err := s.DB.Model(&models.Session{}).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	return count
}

func TestSession_Delete(t *testing.T) {
	s, _ := sessionService(t)
	user := testutil.User(t, s.DB)
	deleted, _ := mustCreateSession(t, s, user.ID, false)
	kept, _ := mustCreateSession(t, s, user.ID, false)

	// The second call, and the other tokens, match no session.
	for _, token := range []string{deleted, deleted, "", "not-a-token", strings.Repeat("0", 64)} {
		if err := s.DeleteSession(token); err != nil {
			t.Fatalf("DeleteSession(%q): %v", token, err)
		}
	}

	if _, err := s.SessionUser(deleted); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted session: err = %v, want ErrNotFound", err)
	}
	if _, err := s.SessionUser(kept); err != nil {
		t.Fatalf("other session: %v", err)
	}
}

func TestSession_DeleteAllForUser(t *testing.T) {
	s, _ := sessionService(t)
	user := testutil.User(t, s.DB)
	other := testutil.User(t, s.DB)
	mustCreateSession(t, s, user.ID, false)
	mustCreateSession(t, s, user.ID, true)
	otherToken, _ := mustCreateSession(t, s, other.ID, false)

	if err := s.DeleteUserSessions(user.ID); err != nil {
		t.Fatalf("DeleteUserSessions: %v", err)
	}
	if got := countSessions(t, s); got != 1 {
		t.Fatalf("sessions left = %d, want 1", got)
	}
	if _, err := s.SessionUser(otherToken); err != nil {
		t.Fatalf("other user's session: %v", err)
	}
	if err := s.DeleteUserSessions(user.ID); err != nil {
		t.Fatalf("DeleteUserSessions with none left: %v", err)
	}
	if err := s.DeleteUserSessions(0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("DeleteUserSessions(0) = %v, want ErrInvalid", err)
	}
}

func TestSession_DeleteExpired(t *testing.T) {
	s, now := sessionService(t)
	user := testutil.User(t, s.DB)
	_, shortExpiry := mustCreateSession(t, s, user.ID, false)
	long, _ := mustCreateSession(t, s, user.ID, true)

	*now = shortExpiry
	if err := s.DeleteExpiredSessions(); err != nil {
		t.Fatalf("DeleteExpiredSessions: %v", err)
	}
	if got := countSessions(t, s); got != 1 {
		t.Fatalf("sessions left = %d, want 1", got)
	}
	if _, err := s.SessionUser(long); err != nil {
		t.Fatalf("unexpired session: %v", err)
	}
}
