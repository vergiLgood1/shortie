package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/diyoanggara/shortie/api/internal/db/sqlcgen"
	"github.com/diyoanggara/shortie/api/internal/mailer"
)

const (
	verifyTokenTTL = 24 * time.Hour
	resetTokenTTL  = time.Hour

	tokenKindVerify = "verify"
	tokenKindReset  = "reset"
)

// ErrInvalidToken covers unknown, expired, and already used tokens. One error
// for all three keeps the answer from telling an attacker which case they hit.
var ErrInvalidToken = errors.New("auth: invalid or expired token")

// EmailFlows issues and consumes the single-use links sent by email.
type EmailFlows struct {
	q       *sqlcgen.Queries
	m       mailer.Mailer
	baseURL string
	now     func() time.Time
}

func NewEmailFlows(q *sqlcgen.Queries, m mailer.Mailer, baseURL string, now func() time.Time) *EmailFlows {
	if now == nil {
		now = time.Now
	}
	return &EmailFlows{q: q, m: m, baseURL: baseURL, now: now}
}

// SendVerification mails a verification link for an existing user.
func (f *EmailFlows) SendVerification(ctx context.Context, userID int64) error {
	user, err := f.q.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("auth: load user: %w", err)
	}
	if user.EmailVerifiedAt != nil {
		return nil
	}

	token, err := f.issue(ctx, userID, tokenKindVerify, verifyTokenTTL)
	if err != nil {
		return err
	}

	link := f.baseURL + "/api/v1/auth/verify?token=" + token
	return f.m.Send(ctx, user.Email, "Verify your Shortie email", fmt.Sprintf(
		`<p>Confirm your email so Shortie can reach you about your links.</p><p><a href="%s">Verify email</a></p><p>This link works once and expires in 24 hours.</p>`,
		html.EscapeString(link)))
}

// Verify consumes a verification token and marks the address confirmed.
func (f *EmailFlows) Verify(ctx context.Context, token string) error {
	row, err := f.consume(ctx, token, tokenKindVerify)
	if err != nil {
		return err
	}
	now := f.now()
	if err := f.q.MarkEmailVerified(ctx, sqlcgen.MarkEmailVerifiedParams{
		VerifiedAt: &now,
		ID:         row.UserID,
	}); err != nil {
		return fmt.Errorf("auth: mark verified: %w", err)
	}
	return nil
}

// SendReset mails a reset link. An unknown address is a silent no-op so the
// endpoint cannot be used to enumerate accounts.
func (f *EmailFlows) SendReset(ctx context.Context, email string) error {
	user, err := f.q.GetUserByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("auth: load user: %w", err)
	}

	token, err := f.issue(ctx, user.ID, tokenKindReset, resetTokenTTL)
	if err != nil {
		return err
	}

	link := f.baseURL + "/api/v1/auth/password/reset/confirm?token=" + token
	return f.m.Send(ctx, user.Email, "Reset your Shortie password", fmt.Sprintf(
		`<p>Someone asked to reset the password for this Shortie account.</p><p><a href="%s">Choose a new password</a></p><p>This link works once and expires in one hour. Ignore the email if this was not you.</p>`,
		html.EscapeString(link)))
}

// ResetPassword consumes a reset token, stores the new hash, and drops every
// existing session for that user.
func (f *EmailFlows) ResetPassword(ctx context.Context, token, newPassword string) error {
	if !validPassword(newPassword) {
		return ErrInvalidInput
	}
	row, err := f.consume(ctx, token, tokenKindReset)
	if err != nil {
		return err
	}

	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := f.q.UpdatePasswordHash(ctx, sqlcgen.UpdatePasswordHashParams{
		PasswordHash: hash,
		ID:           row.UserID,
	}); err != nil {
		return fmt.Errorf("auth: update password: %w", err)
	}
	if err := f.q.DeleteSessionsForUser(ctx, row.UserID); err != nil {
		return fmt.Errorf("auth: drop sessions: %w", err)
	}
	return nil
}

func (f *EmailFlows) issue(ctx context.Context, userID int64, kind string, ttl time.Duration) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("auth: read token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))

	if _, err := f.q.CreateEmailToken(ctx, sqlcgen.CreateEmailTokenParams{
		UserID:    userID,
		Kind:      kind,
		TokenHash: sum[:],
		ExpiresAt: f.now().Add(ttl),
	}); err != nil {
		return "", fmt.Errorf("auth: create email token: %w", err)
	}
	return token, nil
}

// consume validates the token and marks it used in one conditional update, so
// two requests racing on the same link cannot both succeed.
func (f *EmailFlows) consume(ctx context.Context, token, kind string) (sqlcgen.EmailToken, error) {
	if token == "" {
		return sqlcgen.EmailToken{}, ErrInvalidToken
	}
	sum := sha256.Sum256([]byte(token))

	row, err := f.q.GetEmailTokenByHash(ctx, sum[:])
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlcgen.EmailToken{}, ErrInvalidToken
	}
	if err != nil {
		return sqlcgen.EmailToken{}, fmt.Errorf("auth: load token: %w", err)
	}
	if row.Kind != kind || row.UsedAt != nil || !f.now().Before(row.ExpiresAt) {
		return sqlcgen.EmailToken{}, ErrInvalidToken
	}

	now := f.now()
	used, err := f.q.MarkEmailTokenUsed(ctx, sqlcgen.MarkEmailTokenUsedParams{
		UsedAt: &now,
		ID:     row.ID,
	})
	if err != nil {
		return sqlcgen.EmailToken{}, fmt.Errorf("auth: mark token used: %w", err)
	}
	if used == 0 {
		return sqlcgen.EmailToken{}, ErrInvalidToken
	}
	return row, nil
}
