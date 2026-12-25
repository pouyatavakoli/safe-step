package main

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func TestCleanSessions_AtStartAndAgain(t *testing.T) {
	svc := service.New(testutil.NewDB(t))
	user := testutil.User(t, svc.DB)

	addExpired := func() {
		t.Helper()
		// Created 8 days ago with a 7 day lifetime.
		old := service.New(svc.DB)
		old.Now = func() time.Time { return time.Now().Add(-8 * 24 * time.Hour) }
		if _, _, err := old.CreateSession(user.ID, false); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
	}
	waitUntilGone := func() {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			var count int64
			if err := svc.DB.Model(&models.Session{}).Count(&count).Error; err != nil {
				t.Fatalf("count sessions: %v", err)
			}
			if count == 0 {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%d expired sessions left", count)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	addExpired()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		cleanSessions(ctx, svc, 20*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()

	waitUntilGone() // at start
	addExpired()
	waitUntilGone() // on a later tick

	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("cleanSessions did not stop")
	}
}
