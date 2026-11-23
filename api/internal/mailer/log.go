package mailer

import (
	"context"
	"log/slog"
)

// Log is the development mailer: it writes the message to the log instead of
// sending it, so a missing RESEND_API_KEY never blocks signup.
type Log struct {
	logger *slog.Logger
}

func NewLog(logger *slog.Logger) *Log {
	return &Log{logger: logger}
}

func (l *Log) Send(ctx context.Context, to, subject, html string) error {
	l.logger.Info("email not sent, no provider configured",
		"to", to, "subject", subject, "html", html)
	return nil
}
