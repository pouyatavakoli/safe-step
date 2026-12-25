package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/config"
	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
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

	if _, err := setupMailer(config.Config{Mailer: "smtp"}, logger); err == nil {
		t.Fatal("expected error for unknown MAILER, got nil")
	}
	if buf.Len() != 0 {
		t.Fatalf("unexpected warning for unsupported mailer:\n%s", buf.String())
	}
}

func TestRun_UnknownMailerStopsAtStartup(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable")
	t.Setenv("MAILER", "smtp")

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	if err := run(logger); err == nil {
		t.Fatal("expected startup error for unknown MAILER, got nil")
	}
	if strings.Contains(buf.String(), "listening") {
		t.Fatalf("server started despite unsupported MAILER:\n%s", buf.String())
	}
}
