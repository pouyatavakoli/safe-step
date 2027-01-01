package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/config"
	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func TestSetupMailer_LogWarning(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	mailer, err := setupMailer(config.Config{Mailer: "log"}, logger)
	if err != nil {
		t.Fatalf("setupMailer() returned error: %v", err)
	}
	if _, ok := mailer.(mail.LogMailer); !ok {
		t.Fatalf("expected LogMailer, got %T", mailer)
	}
	logged := buf.String()
	if !strings.Contains(logged, "development only") || !strings.Contains(logged, "access to accounts") {
		t.Fatalf("startup warning missing:\n%s", logged)
	}
}

func TestSetupMailer_UnknownFails(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	if _, err := setupMailer(config.Config{Mailer: "pigeon"}, logger); err == nil {
		t.Fatal("expected error for unknown MAILER, got nil")
	}
	if buf.Len() != 0 {
		t.Fatalf("unexpected warning for unsupported mailer:\n%s", buf.String())
	}
}

func TestRun_UnknownMailerStopsAtStartup(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable")
	t.Setenv("MAILER", "pigeon")

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	if err := run(logger); err == nil {
		t.Fatal("expected startup error for unknown MAILER, got nil")
	}
	if strings.Contains(buf.String(), "listening") {
		t.Fatalf("server started despite unsupported MAILER:\n%s", buf.String())
	}
}

func TestCleanUp_AtStartAndAgain(t *testing.T) {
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
		image := models.Image{UploaderID: user.ID, Data: []byte("x"), CreatedAt: time.Now().Add(-25 * time.Hour)}
		if err := svc.DB.Create(&image).Error; err != nil {
			t.Fatalf("create image: %v", err)
		}
	}
	waitUntilGone := func() {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			var sessions, images int64
			if err := svc.DB.Model(&models.Session{}).Count(&sessions).Error; err != nil {
				t.Fatalf("count sessions: %v", err)
			}
			if err := svc.DB.Model(&models.Image{}).Count(&images).Error; err != nil {
				t.Fatalf("count images: %v", err)
			}
			if sessions == 0 && images == 0 {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%d expired sessions and %d old images left", sessions, images)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	addExpired()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		cleanUp(ctx, svc, 20*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()

	waitUntilGone() // at start
	addExpired()
	waitUntilGone() // on a later tick

	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("cleanUp did not stop")
	}
}

func TestRefreshEndedBans_AtStartAndAgain(t *testing.T) {
	svc := service.New(testutil.NewDB(t))
	user := testutil.User(t, svc.DB)

	addEnded := func() {
		t.Helper()
		end := time.Now().Add(-time.Hour)
		testutil.Ban(t, svc.DB, user, &end)
	}
	waitUntilRefreshed := func() {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			var count int64
			if err := svc.DB.Model(&models.Ban{}).Where("scores_refreshed_at IS NULL").Count(&count).Error; err != nil {
				t.Fatalf("count bans: %v", err)
			}
			if count == 0 {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%d ended bans left", count)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	addEnded()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		refreshEndedBans(ctx, svc, 20*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()

	waitUntilRefreshed() // at start
	addEnded()
	waitUntilRefreshed() // on a later tick

	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("refreshEndedBans did not stop")
	}
}
