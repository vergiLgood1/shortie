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
	UserID         int64
	Email          string
	Links          int
	LinksActive    int
	LinksDisabled  int
	HumanClicks    int
	BotClicks      int
	Reports        int
	BlockedDomains int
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
RETURNING id, user_id`

	insertClickSQL = `
INSERT INTO clicks (link_id, clicked_at, referrer_host, country, device_class, is_bot)
VALUES ($1, $2, $3, $4, $5, $6)`

	insertReportSQL = `
INSERT INTO link_reports (link_id, reporter_email, reason, created_at)
SELECT $1, NULL, $2, $3
WHERE NOT EXISTS (
  SELECT 1 FROM link_reports WHERE link_id = $1 AND resolved_at IS NULL
)`

	insertBlockedDomainSQL = `
INSERT INTO blocked_domains (domain, reason) VALUES ($1, $2)
ON CONFLICT (domain) DO NOTHING`

	countOpenReportsSQL = `
SELECT count(*)
FROM link_reports r
JOIN links l ON l.id = r.link_id
WHERE l.user_id = $1 AND r.resolved_at IS NULL`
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

		var linkID, ownerID int64
		if err := tx.QueryRow(ctx, upsertLinkSQL,
			userID, spec.slug, spec.destination, spec.title, len(clicks),
			now.Add(-spec.age), now, disabledAt,
		).Scan(&linkID, &ownerID); err != nil {
			return Summary{}, fmt.Errorf("seed: upsert link %s: %w", spec.slug, err)
		}
		if ownerID != userID {
			return Summary{}, fmt.Errorf("seed: slug %q belongs to another user", spec.slug)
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

		if spec.reportReason != "" {
			if _, err := tx.Exec(ctx, insertReportSQL, linkID, spec.reportReason, now.AddDate(0, 0, -2)); err != nil {
				return Summary{}, fmt.Errorf("seed: report %s: %w", spec.slug, err)
			}
		}

		sum.Links++
		if spec.disabled {
			sum.LinksDisabled++
		} else {
			sum.LinksActive++
		}
	}

	for _, d := range blockedDomainFixture() {
		if _, err := tx.Exec(ctx, insertBlockedDomainSQL, d.domain, d.reason); err != nil {
			return Summary{}, fmt.Errorf("seed: block %s: %w", d.domain, err)
		}
		sum.BlockedDomains++
	}

	if err := tx.QueryRow(ctx, countOpenReportsSQL, userID).Scan(&sum.Reports); err != nil {
		return Summary{}, fmt.Errorf("seed: count reports: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Summary{}, fmt.Errorf("seed: commit: %w", err)
	}

	reported, duplicated, silent := fixtureHealthCounts()

	password := opts.Password
	if password != DefaultPassword {
		password = "(from SEED_PASSWORD)"
	}
	fmt.Fprintf(deps.Out, "demo account ready\n")
	fmt.Fprintf(deps.Out, "  email      %s\n", sum.Email)
	fmt.Fprintf(deps.Out, "  password   %s\n", password)
	fmt.Fprintf(deps.Out, "  links      %d (%d active, %d disabled)\n", sum.Links, sum.LinksActive, sum.LinksDisabled)
	fmt.Fprintf(deps.Out, "  clicks     %d human, %d bot\n", sum.HumanClicks, sum.BotClicks)
	fmt.Fprintf(deps.Out, "  reports    %d open\n", sum.Reports)
	fmt.Fprintf(deps.Out, "  blocked    %d domains\n", sum.BlockedDomains)
	fmt.Fprintf(deps.Out, "  health     %d reported, %d duplicate, %d no clicks\n", reported, duplicated, silent)

	return sum, nil
}

// fixtureHealthCounts mirrors the link-health reasons for the default 7-day
// range: reported, same destination, and links that never had a human click.
func fixtureHealthCounts() (reported, duplicated, silent int) {
	byDestination := map[string]int{}
	for _, spec := range fixture() {
		if spec.reportReason != "" {
			reported++
		}
		if spec.human == 0 {
			silent++
		}
		byDestination[spec.destination]++
	}
	for _, count := range byDestination {
		if count > 1 {
			duplicated += count
		}
	}
	return reported, duplicated, silent
}
