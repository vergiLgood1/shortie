package abuse

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
)

var (
	ErrNotFound     = errors.New("abuse: link not found")
	ErrInvalidInput = errors.New("abuse: invalid report")
)

const (
	maxReasonLen = 1000
	maxEmailLen  = 254
)

type Service struct {
	q *sqlcgen.Queries
}

func NewService(q *sqlcgen.Queries) *Service {
	return &Service{q: q}
}

type ReportInput struct {
	Slug          string
	Reason        string
	ReporterEmail string
}

// Report stores one abuse report for a live link. Unknown or disabled slugs
// are reported as ErrNotFound so the endpoint tells the reporter nothing about
// links that never existed.
func (s *Service) Report(ctx context.Context, in ReportInput) error {
	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	reason := strings.TrimSpace(in.Reason)
	email := strings.TrimSpace(in.ReporterEmail)

	if slug == "" || len(reason) < 3 || len(reason) > maxReasonLen {
		return ErrInvalidInput
	}
	if len(email) > maxEmailLen {
		return ErrInvalidInput
	}
	if email != "" && !strings.Contains(email, "@") {
		return ErrInvalidInput
	}

	linkID, err := s.q.GetLinkIDBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("abuse: load link: %w", err)
	}

	var emailArg *string
	if email != "" {
		emailArg = &email
	}
	if _, err := s.q.CreateLinkReport(ctx, sqlcgen.CreateLinkReportParams{
		LinkID:        linkID,
		ReporterEmail: emailArg,
		Reason:        reason,
	}); err != nil {
		return fmt.Errorf("abuse: create report: %w", err)
	}
	return nil
}
