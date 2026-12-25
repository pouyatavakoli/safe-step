// Package mail builds email messages and provides a mailer abstraction.
package mail

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
)

// Message is a single email ready to be sent.
type Message struct {
	To, Subject, Text string
}

// Mailer delivers messages. Authentication depends only on this interface,
// never on the concrete delivery implementation.
type Mailer interface {
	Send(ctx context.Context, m Message) error
}

// Adding an SMTP provider: implement Mailer (e.g. SMTPMailer using net/smtp with
// host, port, credentials and a sender address), add its name to the switch in
// FromConfig alongside the "log" case, and load its settings in config.Load.
// Authentication and message building need no changes.
func FromConfig(mailer string, logger *slog.Logger) (Mailer, error) {
	switch strings.TrimSpace(mailer) {
	case "log":
		return NewLogMailer(logger), nil
	default:
		return nil, fmt.Errorf("unsupported MAILER %q: only \"log\" is supported", mailer)
	}
}

// ResetPassword builds the password-reset message for a token created by
// service.CreateToken(userID, "password_reset").
func ResetPassword(appURL, to, token string) Message {
	return Message{
		To:      to,
		Subject: "Reset your SafeStep password",
		Text: "Reset your SafeStep password: " + link(appURL, "/reset-password", token) +
			"\nThis link expires in 1 hour.",
	}
}

// VerifyEmail builds the verification message for a token created by
// service.CreateToken(userID, "email_verify").
func VerifyEmail(appURL, to, token string) Message {
	return Message{
		To:      to,
		Subject: "Verify your SafeStep email",
		Text: "Verify your SafeStep email: " + link(appURL, "/verify-email", token) +
			"\nThis link expires in 24 hours.",
	}
}

func link(appURL, path, token string) string {
	return strings.TrimRight(strings.TrimSpace(appURL), "/") + path + "?token=" + url.QueryEscape(token)
}
