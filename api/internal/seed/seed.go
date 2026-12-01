// Package seed fills a local database with one demo account: links, clicks,
// an abuse report, and the blocked domains the Safety page reads. It is a
// fixture, not a feature — the narrative lives in docs/DEVELOPMENT.md.
package seed

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vergiLgood1/shortie/api/internal/auth"
)

const (
	DefaultEmail    = "demo@shortie.test"
	DefaultPassword = "demo12345"

	// rngSeed makes two runs with the same clock produce identical clicks.
	rngSeed = 42
)

// Options is what the operator chose. Email falls back to DefaultEmail.
type Options struct {
	Email    string
	Password string
	Reset    bool
}

// Deps is what a run needs. Out receives the printed summary, Now pins the
// clock in tests.
type Deps struct {
	Pool *pgxpool.Pool
	Out  io.Writer
	Now  func() time.Time
}

// Summary is the printed result, also what tests assert on.
type Summary struct {
	UserID        int64
	Email         string
	Links         int
	LinksActive   int
	LinksDisabled int
	HumanClicks   int
	BotClicks     int
}

const (
	upsertUserSQL = `
INSERT INTO users (email, password_hash, email_verified_at, created_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (email) DO UPDATE
  SET password_hash = EXCLUDED.password_hash,
      email_verified_at = EXCLUDED.email_verified_at
RETURNING id`

	upsertLinkSQL = `
INSERT INTO links (user_id, slug, destination, title, click_count, created_at, updated_at, disabled_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (slug) DO UPDATE
  SET destination = EXCLUDED.destination,
      title = EXCLUDED.title,
      click_count = EXCLUDED.click_count,
      updated_at = EXCLUDED.updated_at,
      disabled_at = EXCLUDED.disabled_at
RETURNING id`

	insertClickSQL = `
INSERT INTO clicks (link_id, clicked_at, referrer_host, country, device_class, is_bot)
VALUES ($1, $2, $3, $4, $5, $6)`
)

// Run writes the fixture inside one transaction. Clicks are deleted and
// rebuilt on every run, so the second run lands on the same numbers.
func Run(ctx context.Context, deps Deps, opts Options) (Summary, error) {
	if opts.Email == "" {
		opts.Email = DefaultEmail
	}
	clock := deps.Now
	if clock == nil {
		clock = time.Now
	}
	if deps.Out == nil {
		deps.Out = io.Discard
	}
	now := clock().UTC().Truncate(time.Hour)

	hash, err := auth.HashPassword(opts.Password)
	if err != nil {
		return Summary{}, fmt.Errorf("seed: hash password: %w", err)
	}

	tx, err := deps.Pool.Begin(ctx)
	if err != nil {
		return Summary{}, fmt.Errorf("seed: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if opts.Reset {
		if _, err := tx.Exec(ctx, `DELETE FROM users WHERE email = $1`, opts.Email); err != nil {
			return Summary{}, fmt.Errorf("seed: reset user: %w", err)
		}
	}

	var userID int64
	if err := tx.QueryRow(ctx, upsertUserSQL,
		opts.Email, hash, now.AddDate(0, 0, -30), now.AddDate(0, 0, -120),
	).Scan(&userID); err != nil {
		return Summary{}, fmt.Errorf("seed: upsert user: %w", err)
	}

	sum := Summary{UserID: userID, Email: opts.Email}
	rng := rand.New(rand.NewSource(rngSeed))

	for _, spec := range fixture() {
		clicks := clicksFor(spec, now, rng)

		var disabledAt *time.Time
		if spec.disabled {
			disabled := now.AddDate(0, 0, -10)
			disabledAt = &disabled
		}

		var linkID int64
		if err := tx.QueryRow(ctx, upsertLinkSQL,
			userID, spec.slug, spec.destination, spec.title, len(clicks),
			now.Add(-spec.age), now, disabledAt,
		).Scan(&linkID); err != nil {
			return Summary{}, fmt.Errorf("seed: upsert link %s: %w", spec.slug, err)
		}

		if _, err := tx.Exec(ctx, `DELETE FROM clicks WHERE link_id = $1`, linkID); err != nil {
			return Summary{}, fmt.Errorf("seed: clear clicks %s: %w", spec.slug, err)
		}
		for _, c := range clicks {
			if _, err := tx.Exec(ctx, insertClickSQL,
				linkID, c.At, c.ReferrerHost, c.Country, c.DeviceClass, c.IsBot,
			); err != nil {
				return Summary{}, fmt.Errorf("seed: insert click %s: %w", spec.slug, err)
			}
			if c.IsBot {
				sum.BotClicks++
			} else {
				sum.HumanClicks++
			}
		}

		sum.Links++
		if spec.disabled {
			sum.LinksDisabled++
		} else {
			sum.LinksActive++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return Summary{}, fmt.Errorf("seed: commit: %w", err)
	}

	password := opts.Password
	if password != DefaultPassword {
		password = "(from SEED_PASSWORD)"
	}
	fmt.Fprintf(deps.Out, "demo account ready\n")
	fmt.Fprintf(deps.Out, "  email      %s\n", sum.Email)
	fmt.Fprintf(deps.Out, "  password   %s\n", password)
	fmt.Fprintf(deps.Out, "  links      %d (%d active, %d disabled)\n", sum.Links, sum.LinksActive, sum.LinksDisabled)
	fmt.Fprintf(deps.Out, "  clicks     %d human, %d bot\n", sum.HumanClicks, sum.BotClicks)

	return sum, nil
}
