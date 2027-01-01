package mail

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestLogMailer_WritesMessage(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	mailer := NewLogMailer(logger)

	msg := Message{
		To:      "user@example.test",
		Subject: "Reset your SafeStep password",
		Text:    "Open http://localhost:3000/reset-password?token=abc123",
	}
	if err := mailer.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send() returned error: %v", err)
	}

	out := buf.String()
	for _, want := range []string{msg.To, msg.Subject, msg.Text} {
		if !strings.Contains(out, want) {
			t.Fatalf("log output missing %q:\n%s", want, out)
		}
	}
}

func TestMessages_ContainCorrectLinks(t *testing.T) {
	const appURL = "http://localhost:3000"
	const to = "user@example.test"

	reset := ResetPassword(appURL, to, "reset-token")
	if reset.To != to {
		t.Fatalf("reset To = %q, want %q", reset.To, to)
	}
	if !strings.Contains(reset.Text, appURL+"/reset-password?token=reset-token") {
		t.Fatalf("reset message missing link: %q", reset.Text)
	}
	if reset.Subject == "" {
		t.Fatal("reset message has no subject")
	}

	verify := VerifyEmail(appURL, to, "verify-token")
	if verify.To != to {
		t.Fatalf("verify To = %q, want %q", verify.To, to)
	}
	if !strings.Contains(verify.Text, appURL+"/verify-email?token=verify-token") {
		t.Fatalf("verify message missing link: %q", verify.Text)
	}
	if verify.Subject == "" {
		t.Fatal("verify message has no subject")
	}

	// A configured APP_URL with a trailing slash must not double the slash.
	custom := VerifyEmail("https://app.example.test/", to, "a+b")
	if !strings.Contains(custom.Text, "https://app.example.test/verify-email?token=a%2Bb") {
		t.Fatalf("custom APP_URL link incorrect: %q", custom.Text)
	}
}

func TestFromConfig(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))

	mailer, err := FromConfig("log", SMTPConfig{}, logger)
	if err != nil {
		t.Fatalf("FromConfig(log) returned error: %v", err)
	}
	if _, ok := mailer.(LogMailer); !ok {
		t.Fatalf("expected LogMailer, got %T", mailer)
	}

	server := SMTPConfig{Host: "mail.example.test", Port: "587", From: "no-reply@example.test"}
	if mailer, err := FromConfig("smtp", server, logger); err != nil {
		t.Fatalf("FromConfig(smtp) returned error: %v", err)
	} else if _, ok := mailer.(SMTPMailer); !ok {
		t.Fatalf("expected SMTPMailer, got %T", mailer)
	}

	if _, err := FromConfig("pigeon", server, logger); err == nil {
		t.Fatal("expected error for unsupported mailer, got nil")
	}
}
