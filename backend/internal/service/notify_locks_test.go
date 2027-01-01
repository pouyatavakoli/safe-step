package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

// together starts all actions at the same moment and waits for them. One that
// hangs ends with an error after ten seconds.
func together(t *testing.T, db *gorm.DB, actions ...func(s *Service) error) []error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s := testService(db.WithContext(ctx))
	errs := make([]error, len(actions))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, action := range actions {
		wg.Go(func() {
			<-start
			errs[i] = action(s)
		})
	}
	close(start)
	wg.Wait()
	return errs
}

// Two people report each other, and both reports are decided at once.
func TestResolve_ConcurrentReciprocalReports(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	owner := testutil.Owner(t, db)
	for range 10 {
		a, b := testutil.User(t, db), testutil.User(t, db)
		requireNoError(t, s.ReportUser(a.ID, b.ID, "Spam", ""))
		requireNoError(t, s.ReportUser(b.ID, a.ID, "Spam", ""))
		var reports []models.Report
		requireNoError(t, db.Where("reporter_id IN ?", []uint{a.ID, b.ID}).Find(&reports).Error)

		for _, err := range together(t, db,
			func(s *Service) error { return s.Resolve(owner.ID, reports[0].ID, true) },
			func(s *Service) error { return s.Resolve(owner.ID, reports[1].ID, true) },
		) {
			if err != nil && !errors.Is(err, ErrConflict) {
				t.Fatalf("Resolve: %v", err)
			}
		}
	}
}

// Two people answer each other at the same moment.
func TestReply_ConcurrentToEachOther(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	a, area := contentPlace(t, db, "open")
	b := testutil.User(t, db)
	byA := models.Content{NeighborhoodID: area.ID}
	requireNoError(t, createReview(s, a.ID, &byA))
	byB := models.Content{NeighborhoodID: area.ID}
	requireNoError(t, createReview(s, b.ID, &byB))

	for range 10 {
		for _, err := range together(t, db,
			func(s *Service) error { _, err := s.Reply(a.ID, byB.ID, "Hello"); return err },
			func(s *Service) error { _, err := s.Reply(b.ID, byA.ID, "Hello"); return err },
		) {
			requireNoError(t, err)
		}
	}
}

// An account is deleted while others answer it and a report about it is upheld.
func TestDeleteAccount_WhileOthersNotify(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	owner := testutil.Owner(t, db)
	for range 8 {
		author, area := contentPlace(t, db, "open")
		setPassword(t, db, author.ID)
		requireNoError(t, rate(s, author.ID, area.ID, 4))
		var review models.Content
		requireNoError(t, db.Where("author_id = ?", author.ID).First(&review).Error)
		other := testutil.User(t, db)
		requireNoError(t, s.Report(other.ID, review.ID, "Spam", ""))
		var report models.Report
		requireNoError(t, db.Where("content_id = ?", review.ID).First(&report).Error)

		errs := together(t, db,
			func(s *Service) error { return s.DeleteAccount(author.ID, accountPassword) },
			func(s *Service) error { return s.Resolve(owner.ID, report.ID, true) },
			func(s *Service) error { _, err := s.Reply(other.ID, review.ID, "Hello"); return err },
		)
		requireNoError(t, errs[0])
		requireNoError(t, errs[1])
		if errs[2] != nil && !errors.Is(errs[2], ErrNotAllowed) {
			t.Fatalf("Reply: %v", errs[2])
		}
		var left int64
		requireNoError(t, db.Model(&models.Notification{}).Where("user_id = ?", author.ID).Count(&left).Error)
		if left != 0 {
			t.Fatalf("the deleted account has %d notifications", left)
		}
	}
}

// The deletion waits for somebody who is about to notify, and then removes that
// notification too.
func TestDeleteUser_WaitsForNotification(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	user := testutil.User(t, db)

	tx := db.Begin()
	requireNoError(t, tx.Error)
	defer tx.Rollback()
	requireNoError(t, s.notify(tx, models.Notification{UserID: user.ID, Kind: "application_rejected"}))

	deleted := make(chan error, 1)
	go func() {
		deleted <- db.Transaction(func(tx *gorm.DB) error { return repository.DeleteUser(tx, user.ID, testNow) })
	}()
	select {
	case err := <-deleted:
		t.Fatalf("the deletion did not wait: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	requireNoError(t, tx.Commit().Error)
	requireNoError(t, <-deleted)

	var left int64
	requireNoError(t, db.Model(&models.Notification{}).Where("user_id = ?", user.ID).Count(&left).Error)
	if left != 0 {
		t.Fatalf("notifications = %d; want 0", left)
	}
}
