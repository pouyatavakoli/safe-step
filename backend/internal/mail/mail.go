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

// FromConfig returns the mailer with this name. Only "smtp" uses the settings of
// the SMTP server.
func FromConfig(mailer string, server SMTPConfig, logger *slog.Logger) (Mailer, error) {
	switch strings.TrimSpace(mailer) {
	case "log":
		return NewLogMailer(logger), nil
	case "smtp":
		return NewSMTPMailer(server)
	default:
		return nil, fmt.Errorf("unsupported MAILER %q: use \"log\" or \"smtp\"", mailer)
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
