package mail

import (
	"context"
	"log/slog"
)

// LogMailer writes the complete message to the server log. It is for
// development only: the links in logged messages give access to accounts.
type LogMailer struct {
	logger *slog.Logger
}

func NewLogMailer(logger *slog.Logger) LogMailer {
	if logger == nil {
		logger = slog.Default()
	}
	return LogMailer{logger: logger}
}

func (m LogMailer) Send(_ context.Context, msg Message) error {
	m.logger.Info("mail",
		"to", msg.To,
		"subject", msg.Subject,
		"body", msg.Text,
	)
	return nil
}
