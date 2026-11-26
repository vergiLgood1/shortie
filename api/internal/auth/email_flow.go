package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
	"github.com/vergiLgood1/shortie/api/internal/mailer"
)

const (
	verifyTokenTTL = 24 * time.Hour
	resetTokenTTL  = time.Hour

	emailSendLimit  = 5
	emailSendWindow = time.Hour
	emailSendSize   = 10_000

	tokenKindVerify = "verify"
	tokenKindReset  = "reset"
)

// ErrInvalidToken covers unknown, expired, and already used tokens. One error
// for all three keeps the answer from telling an attacker which case they hit.
var ErrInvalidToken = errors.New("auth: invalid or expired token")

// ErrEmailThrottled stops one address from being mail-bombed through repeated
// signup or reset requests.
var ErrEmailThrottled = errors.New("auth: too many emails for this address")

// EmailFlows issues and consumes the single-use links sent by email.
type EmailFlows struct {
	q       *sqlcgen.Queries
	m       mailer.Mailer
	baseURL string
	now     func() time.Time

	mu    sync.Mutex
	sends map[string]sendWindow
}

type sendWindow struct {
	count int
	first time.Time
}

func NewEmailFlows(q *sqlcgen.Queries, m mailer.Mailer, baseURL string, now func() time.Time) *EmailFlows {
	if now == nil {
		now = time.Now
	}
	return &EmailFlows{q: q, m: m, baseURL: baseURL, now: now, sends: make(map[string]sendWindow)}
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
	if !f.reserveSend(user.Email) {
		return ErrEmailThrottled
	}

	token, tokenID, err := f.issue(ctx, userID, tokenKindVerify, verifyTokenTTL)
	if err != nil {
		return err
	}

	link := f.baseURL + "/api/v1/auth/verify?token=" + token
	if err := f.m.Send(ctx, user.Email, "Verify your Shortie email", fmt.Sprintf(
		`<p>Confirm your email so Shortie can reach you about your links.</p><p><a href="%s">Verify email</a></p><p>This link works once and expires in 24 hours.</p>`,
		html.EscapeString(link))); err != nil {
		return err
	}
	return f.dropOlderTokens(ctx, userID, tokenKindVerify, tokenID)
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
	email = normalizeEmail(email)
	// Reserve before the lookup so a throttled address looks the same whether
	// or not it has an account.
	if !f.reserveSend(email) {
		return ErrEmailThrottled
	}
	user, err := f.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("auth: load user: %w", err)
	}

	token, tokenID, err := f.issue(ctx, user.ID, tokenKindReset, resetTokenTTL)
	if err != nil {
		return err
	}

	link := f.baseURL + "/api/v1/auth/password/reset/confirm?token=" + token
	if err := f.m.Send(ctx, user.Email, "Reset your Shortie password", fmt.Sprintf(
		`<p>Someone asked to reset the password for this Shortie account.</p><p><a href="%s">Choose a new password</a></p><p>This link works once and expires in one hour. Ignore the email if this was not you.</p>`,
		html.EscapeString(link))); err != nil {
		return err
	}
	return f.dropOlderTokens(ctx, user.ID, tokenKindReset, tokenID)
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

func (f *EmailFlows) issue(ctx context.Context, userID int64, kind string, ttl time.Duration) (string, int64, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", 0, fmt.Errorf("auth: read token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))

	row, err := f.q.CreateEmailToken(ctx, sqlcgen.CreateEmailTokenParams{
		UserID:    userID,
		Kind:      kind,
		TokenHash: sum[:],
		ExpiresAt: f.now().Add(ttl),
	})
	if err != nil {
		return "", 0, fmt.Errorf("auth: create email token: %w", err)
	}
	return token, row.ID, nil
}

// dropOlderTokens runs only after the new email was sent. If the provider is
// down, the previous link keeps working instead of being lost for nothing.
func (f *EmailFlows) dropOlderTokens(ctx context.Context, userID int64, kind string, keepID int64) error {
	if err := f.q.DeleteOtherUnusedEmailTokens(ctx, sqlcgen.DeleteOtherUnusedEmailTokensParams{
		UserID: userID,
		Kind:   kind,
		KeepID: keepID,
	}); err != nil {
		return fmt.Errorf("auth: drop old email tokens: %w", err)
	}
	return nil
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

// reserveSend records one email to an address and reports whether it fits the
// per-address quota. The key is a hash so the map never holds raw addresses.
func (f *EmailFlows) reserveSend(email string) bool {
	sum := sha256.Sum256([]byte(email))
	key := string(sum[:8])
	now := f.now()

	f.mu.Lock()
	defer f.mu.Unlock()

	entry, ok := f.sends[key]
	if !ok || now.Sub(entry.first) >= emailSendWindow {
		if len(f.sends) >= emailSendSize {
			for k, e := range f.sends {
				if now.Sub(e.first) >= emailSendWindow {
					delete(f.sends, k)
				}
			}
		}
		f.sends[key] = sendWindow{count: 1, first: now}
		return true
	}
	if entry.count >= emailSendLimit {
		return false
	}
	entry.count++
	f.sends[key] = entry
	return true
}
