# Demo Seed and Persistent Local Postgres Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give a fresh clone a lived-in dashboard in three commands: a persistent local Postgres cluster, a `shortie seed` fixture, and docs that name the demo credentials.

**Architecture:** `infra/scripts/dev.sh` owns the native Postgres 18 cluster under `$HOME/.local/share/shortie-pg`. A new `api/internal/seed` package writes one verified demo user, nine links, deterministic clicks, one open report, and two blocked domains inside a single transaction. `cmd/shortie` dispatches `seed` before loading the server config, next to `admin`.

**Tech Stack:** Go 1.27, pgx/v5 pool, `auth.HashPassword` (argon2id), `math/rand` seeded with 42, bash + `initdb`/`pg_ctl`/`psql`.

**Spec:** `docs/superpowers/specs/2026-12-01-demo-seed-local-dev-design.md`

**Branch:** create `feat/demo-seed` from `feat/tools-link-health` (current HEAD) before Task 1.

## Global Constraints

- No new migrations. Schema stays `api/internal/db/migrations/00001_init.sql`.
- Password hashing must call `auth.HashPassword`; never embed a hash literal.
- Demo slugs are prefixed `demo-`; slugs are globally unique.
- RNG seed is `42`. `now` is `time.Now().UTC().Truncate(time.Hour)`.
- `links.click_count` equals the number of click rows for that link, bots included.
- The literal password `demo12345` is only acceptable for a loopback database.
- `blocked_domains` is global: insert only when the row is missing.
- Nine links, 113 human clicks, 8 bot clicks, 1 open report, 2 blocked domains.
- The seed is idempotent: a second run with the same `now` produces identical rows.

## Review Focus

- A second cluster already holding port 55432 while the script's cluster is stopped: `up` must refuse instead of starting a second postmaster or seeding the wrong database. Owned by Task 1, `up` port check step.
- Seed run before the API has ever booted, on an empty cluster: tables must exist, so `runSeed` migrates first. Owned by Task 4, manual empty-cluster step.
- `DATABASE_URL` pointing at a hosted database: refused unless `SEED_ALLOW_REMOTE=1`. Owned by Task 4, `TestCheckDatabaseURL`.
- A click timestamped in the future or before the link was created: link health and the 7-day range would lie. Owned by Task 2, `TestSeedClickTimestamps`.
- Two runs an hour apart on the same day: click rows must not duplicate or drift. Owned by Task 2, `TestSeedIsIdempotent`.

---

### Task 1: Local cluster script

**Files:**
- Create: `infra/scripts/dev.sh`

**Interfaces:**
- Produces: `infra/scripts/dev.sh up|stop|status|reset --yes|seed|psql [shortie|shortie_test]`.
- Produces env defaults: `SHORTIE_PGDATA=${HOME}/.local/share/shortie-pg`, `SHORTIE_PGPORT=55432`.
- Produces URL shape later tasks use: `postgres://postgres@127.0.0.1:55432/shortie?sslmode=disable`.

- [x] **Step 1: Write the script**

`set -euo pipefail`. Resolve `ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"`. Then:

| command | behaviour |
|---|---|
| `up` | verify `initdb`, `pg_ctl`, `psql`, `createdb` on PATH or exit 1 naming the missing binary; if `pg_ctl -D "$PGDATA" status` succeeds, print both URLs and exit 0; if `pg_isready -h 127.0.0.1 -p "$PGPORT"` succeeds but our cluster is not running, exit 1 with `port $PGPORT is held by another cluster; set SHORTIE_PGPORT`; if `$PGDATA` is missing run `initdb -D "$PGDATA" -U postgres --auth=trust --encoding=UTF8 --no-locale`; start with `pg_ctl -D "$PGDATA" -l "$PGDATA/server.log" -o "-p $PGPORT -k $PGDATA -c listen_addresses=127.0.0.1" -w start`; create `shortie` and `shortie_test` when absent (`psql -tAc "SELECT 1 FROM pg_database WHERE datname='…'"`); print both URLs |
| `stop` | `pg_ctl -D "$PGDATA" -m fast stop`; if the cluster is not running, print that and exit 0 |
| `status` | `pg_ctl status` then `pg_isready -h 127.0.0.1 -p "$PGPORT"`; exit 0 only when both succeed |
| `reset` | require `--yes` as the next argument or exit 2; `stop`; `rm -rf "$PGDATA"`; `up` |
| `seed` | shift the command; `cd "$ROOT/api"`; `DATABASE_URL="$DATABASE_URL" go run ./cmd/shortie seed "$@"` |
| `psql` | `psql -h 127.0.0.1 -p "$PGPORT" -U postgres -d "${1:-shortie}"` |
| anything else | print the usage table, exit 2 |

- [x] **Step 2: Make it executable and start a fresh cluster**

```sh
chmod +x infra/scripts/dev.sh
SHORTIE_PGDATA=/tmp/opencode/shortie-pg-test infra/scripts/dev.sh up
SHORTIE_PGDATA=/tmp/opencode/shortie-pg-test infra/scripts/dev.sh status
```

Expected: `up` prints both URLs, `status` exits 0.

- [x] **Step 3: Prove the second `up` is a no-op**

```sh
SHORTIE_PGDATA=/tmp/opencode/shortie-pg-test infra/scripts/dev.sh up
psql -h 127.0.0.1 -p 55432 -U postgres -tAc "SELECT count(*) FROM pg_database WHERE datname IN ('shortie','shortie_test')"
```

Expected: prints the URLs again, count `2`.

- [x] **Step 4: Prove reset destroys and rebuilds**

```sh
SHORTIE_PGDATA=/tmp/opencode/shortie-pg-test infra/scripts/dev.sh reset
SHORTIE_PGDATA=/tmp/opencode/shortie-pg-test infra/scripts/dev.sh reset --yes
SHORTIE_PGDATA=/tmp/opencode/shortie-pg-test infra/scripts/dev.sh status
```

Expected: first `reset` exits 2 with usage; second exits 0; `status` exits 0.

- [x] **Step 5: Stop the throwaway cluster and start the default one**

```sh
SHORTIE_PGDATA=/tmp/opencode/shortie-pg-test infra/scripts/dev.sh stop
infra/scripts/dev.sh up
```

Expected: default cluster at `$HOME/.local/share/shortie-pg` on 55432, both URLs printed.

- [x] **Step 6: Commit**

```bash
git add infra/scripts/dev.sh
git commit -m "feat(dev): add a persistent local Postgres script"
```

---

### Task 2: Seed core — user, links, clicks

**Files:**
- Create: `api/internal/seed/seed.go`
- Create: `api/internal/seed/data.go`
- Test: `api/internal/seed/seed_test.go`

**Interfaces:**
- Produces: `seed.DefaultEmail = "demo@shortie.test"`, `seed.DefaultPassword = "demo12345"`.
- Produces: `seed.Options{Email, Password string; Reset bool}`.
- Produces: `seed.Deps{Pool *pgxpool.Pool; Out io.Writer; Now func() time.Time}`.
- Produces: `seed.Summary{UserID int64; Email string; Links, LinksActive, LinksDisabled, HumanClicks, BotClicks int}`.
- Produces: `seed.Run(ctx context.Context, deps Deps, opts Options) (Summary, error)`.
- Internal: `type linkSpec struct { slug, destination, title string; age time.Duration; human, bots int; mobileShare float64; disabled bool; reportReason string }`, `func fixture() []linkSpec`, `type click struct { At time.Time; ReferrerHost *string; Country *string; DeviceClass string; IsBot bool }`, `func clicksFor(spec linkSpec, now time.Time, rng *rand.Rand) []click`.

- [ ] **Step 1: Write the failing tests**

`newDeps` calls `dbtest.Setup(t)` and returns `(seed.Deps{Pool: pool, Out: &bytes.Buffer{}, Now: func() time.Time { return now }}, q)`. `fixedNow = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)`.

```go
func TestSeedCreatesDemoAccount(t *testing.T) {
	deps, _ := newDeps(t, fixedNow)
	out := deps.Out.(*bytes.Buffer)

	sum, err := seed.Run(context.Background(), deps, seed.Options{
		Email: seed.DefaultEmail, Password: seed.DefaultPassword,
	})
	if err != nil { t.Fatalf("Run() error = %v", err) }

	var verified *time.Time
	if err := deps.Pool.QueryRow(context.Background(),
		`SELECT email_verified_at FROM users WHERE id = $1`, sum.UserID).Scan(&verified); err != nil {
		t.Fatalf("read user: %v", err)
	}
	if verified == nil { t.Fatal("demo user is not verified") }
	if sum.Links != 9 || sum.LinksActive != 8 || sum.LinksDisabled != 1 {
		t.Fatalf("links = %d/%d/%d, want 9/8/1", sum.Links, sum.LinksActive, sum.LinksDisabled)
	}
	if sum.HumanClicks != 113 || sum.BotClicks != 8 {
		t.Fatalf("clicks = %d human / %d bot, want 113/8", sum.HumanClicks, sum.BotClicks)
	}
	if !strings.Contains(out.String(), seed.DefaultEmail) {
		t.Fatalf("output does not name the account: %q", out.String())
	}

	rows, err := deps.Pool.Query(context.Background(),
		`SELECT l.slug, l.click_count, count(c.id)
		   FROM links l LEFT JOIN clicks c ON c.link_id = l.id
		  WHERE l.user_id = $1 GROUP BY l.id, l.slug, l.click_count`, sum.UserID)
	if err != nil { t.Fatalf("read counts: %v", err) }
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var slug string
		var stored, actual int64
		if err := rows.Scan(&slug, &stored, &actual); err != nil { t.Fatalf("scan: %v", err) }
		if stored != actual {
			t.Errorf("%s: click_count = %d, click rows = %d", slug, stored, actual)
		}
		seen++
	}
	if seen != 9 { t.Fatalf("links in database = %d, want 9", seen) }
}
```

```go
func TestSeedIsIdempotent(t *testing.T) {
	deps, _ := newDeps(t, fixedNow)
	ctx := context.Background()

	first, err := seed.Run(ctx, deps, seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword})
	if err != nil { t.Fatalf("first Run() error = %v", err) }
	checksum1, ids1 := snapshot(t, deps.Pool, first.UserID)

	second, err := seed.Run(ctx, deps, seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword})
	if err != nil { t.Fatalf("second Run() error = %v", err) }
	checksum2, ids2 := snapshot(t, deps.Pool, second.UserID)

	if first != second { t.Fatalf("summary changed: %+v then %+v", first, second) }
	if checksum1 != checksum2 { t.Fatal("click rows changed between runs") }
	if !slices.Equal(ids1, ids2) { t.Fatalf("link ids changed: %v then %v", ids1, ids2) }
}

// snapshot returns a checksum of every click row and the link ids in slug order.
func snapshot(t *testing.T, pool *pgxpool.Pool, userID int64) (string, []int64) {
	t.Helper()
	ctx := context.Background()
	var checksum string
	if err := pool.QueryRow(ctx, `SELECT coalesce(md5(string_agg(
		link_id::text || '|' || clicked_at::text || '|' ||
		coalesce(referrer_host,'') || '|' || coalesce(country,'') || '|' ||
		device_class || '|' || is_bot::text, ',' ORDER BY link_id, clicked_at, referrer_host, country, device_class, is_bot)), '') FROM clicks`).Scan(&checksum); err != nil {
		t.Fatalf("checksum: %v", err)
	}
	var ids []int64
	if err := pool.QueryRow(ctx, `SELECT array_agg(id ORDER BY slug) FROM links WHERE user_id = $1`, userID).Scan(&ids); err != nil {
		t.Fatalf("link ids: %v", err)
	}
	return checksum, ids
}
```

```go
func TestSeedClickTimestamps(t *testing.T) {
	deps, _ := newDeps(t, fixedNow)
	ctx := context.Background()
	sum, err := seed.Run(ctx, deps, seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword})
	if err != nil { t.Fatalf("Run() error = %v", err) }

	var future int
	if err := deps.Pool.QueryRow(ctx, `SELECT count(*) FROM clicks WHERE clicked_at > $1`, fixedNow).Scan(&future); err != nil {
		t.Fatalf("future count: %v", err)
	}
	if future != 0 { t.Fatalf("clicks after now = %d, want 0", future) }

	var before int
	if err := deps.Pool.QueryRow(ctx,
		`SELECT count(*) FROM clicks c JOIN links l ON l.id = c.link_id WHERE c.clicked_at < l.created_at`).Scan(&before); err != nil {
		t.Fatalf("before-creation count: %v", err)
	}
	if before != 0 { t.Fatalf("clicks before the link existed = %d, want 0", before) }

	var recent int
	if err := deps.Pool.QueryRow(ctx,
		`SELECT count(*) FROM clicks c JOIN links l ON l.id = c.link_id
		  WHERE l.user_id = $1 AND l.slug = 'demo-launch' AND c.is_bot = false AND c.clicked_at >= $2`,
		sum.UserID, fixedNow.AddDate(0, 0, -7)).Scan(&recent); err != nil {
		t.Fatalf("recent count: %v", err)
	}
	if recent < 1 { t.Fatal("demo-launch has no human click in the last 7 days") }
}
```

- [ ] **Step 2: Run the tests to verify they fail**

```sh
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' \
  go test ./internal/seed/ -v
```

Expected: FAIL, `undefined: seed.Run` / package does not exist.

- [ ] **Step 3: Write `data.go`**

`fixture()` returns exactly these rows, in this order:

| slug | destination | title | age | human | bots | mobileShare | notes |
|---|---|---|---|---|---|---|---|
| `demo-launch` | `https://example.com/launch` | `Product launch` | 90d | 46 | 4 | 0.80 | |
| `demo-newsletter` | `https://example.com/newsletter?utm_source=demo&utm_medium=email` | `November newsletter` | 75d | 31 | 3 | 0.20 | |
| `demo-docs` | `https://example.com/docs` | `Docs home` | 60d | 18 | 1 | 0.62 | `reportReason: "Impersonates a login page"` |
| `demo-pricing` | `https://example.com/pricing` | `Pricing` | 45d | 9 | 0 | 0.62 | |
| `demo-webinar` | `https://example.com/webinar` | `Webinar signup` | 21d | 0 | 0 | 0.62 | |
| `demo-old-campaign` | `https://example.com/old-campaign` | `Old campaign` | 60d | 0 | 0 | 0.62 | |
| `demo-dup-a` | `https://example.com/duplicate` | `Duplicate A` | 30d | 3 | 0 | 0.62 | |
| `demo-dup-b` | `https://example.com/duplicate` | `Duplicate B` | 12d | 2 | 0 | 0.62 | |
| `demo-disabled` | `https://example.com/archived` | `Archived landing` | 50d | 4 | 0 | 0.62 | `disabled: true` |

`clicksFor` rules:

- Human clicks: the first is pinned at `now - time.Duration(2+rng.Intn(118))*time.Hour` so every clicked link has a human click inside 7 days. Remaining `human-1` are sampled.
- Bot clicks: all sampled.
- Sampled click: pick `daysAgo` in `[0, maxDays]` where `maxDays = min(89, int(spec.age.Hours()/24)-1)`, using weights `math.Exp(-float64(daysAgo)/30) * weekendFactor(day)` where `weekendFactor` is `0.55` for Sat/Sun and `1` otherwise; then `time.Date(day.Y, day.M, day.D, 8+rng.Intn(13), rng.Intn(60), 0, 0, time.UTC)`.
- Clamp any timestamp not strictly before `now` to `now - time.Duration(5+rng.Intn(90))*time.Minute`.
- Human device: `mobile` when `rng.Float64() < spec.mobileShare`, otherwise `desktop`.
- Human country/referrer: weighted pick from `US .40, DE .20, ID .25, GB .15` and `google.com .40, x.com .20, news.ycombinator.com .15, direct .25` (direct → `nil`).
- Bot row: `ReferrerHost = "crawler"`, `Country = nil`, `DeviceClass = ""`, `IsBot = true`.

- [ ] **Step 4: Write `seed.go`**

`Run` resolves defaults (`Email` empty → `DefaultEmail`, `Now` nil → `time.Now`), then:

```go
now := deps.Now().UTC().Truncate(time.Hour)
hash, err := auth.HashPassword(opts.Password)
tx, err := deps.Pool.Begin(ctx)   // defer tx.Rollback(ctx)
if opts.Reset { DELETE FROM users WHERE email = $1 }
```

SQL the plan pins:

```sql
INSERT INTO users (email, password_hash, email_verified_at, created_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (email) DO UPDATE
  SET password_hash = EXCLUDED.password_hash,
      email_verified_at = EXCLUDED.email_verified_at
RETURNING id
-- $3 = now.AddDate(0, 0, -30), $4 = now.AddDate(0, 0, -120)

INSERT INTO links (user_id, slug, destination, title, click_count, created_at, updated_at, disabled_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (slug) DO UPDATE
  SET destination = EXCLUDED.destination,
      title = EXCLUDED.title,
      click_count = EXCLUDED.click_count,
      updated_at = EXCLUDED.updated_at,
      disabled_at = EXCLUDED.disabled_at
RETURNING id
-- click_count = human + bots, created_at = now - spec.age,
-- disabled_at = now.AddDate(0,0,-10) when spec.disabled else NULL

DELETE FROM clicks WHERE link_id = $1
INSERT INTO clicks (link_id, clicked_at, referrer_host, country, device_class, is_bot)
VALUES ($1, $2, $3, $4, $5, $6)
```

One `rng := rand.New(rand.NewSource(42))` for the whole run, created before the link loop. Totals accumulate in Go. Commit, then print to `deps.Out`:

```
demo account ready
  email      demo@shortie.test
  password   demo12345
  links      9 (8 active, 1 disabled)
  clicks     113 human, 8 bot
```

Print the password value only when it equals `DefaultPassword`; otherwise print `(from SEED_PASSWORD)`.

- [ ] **Step 5: Run the tests to verify they pass**

```sh
cd api && gofmt -l ./internal/seed && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' \
  go test ./internal/seed/ -v
```

Expected: PASS, `gofmt` prints nothing.

- [ ] **Step 6: Commit**

```bash
git add api/internal/seed
git commit -m "feat(seed): add a deterministic demo account fixture"
```

---

### Task 3: Seed extras — reports, blocked domains, health reasons

**Files:**
- Modify: `api/internal/seed/seed.go`
- Modify: `api/internal/seed/data.go`
- Test: `api/internal/seed/seed_test.go`

**Interfaces:**
- Produces: `seed.Summary.Reports int`, `seed.Summary.BlockedDomains int`.
- Consumes: `analytics.NewLinkHealthService(q).Health(ctx, userID, from, to)` returning `analytics.LinkHealth` with `Items []HealthItem{Slug, Reasons, DuplicateSlugs}` and the `ReasonReported`/`ReasonDuplicate`/`ReasonNoClicks` constants.

- [ ] **Step 1: Write the failing tests**

```go
func TestSeedLinkHealthReasons(t *testing.T) {
	deps, q := newDeps(t, fixedNow)
	ctx := context.Background()
	sum, err := seed.Run(ctx, deps, seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword})
	if err != nil { t.Fatalf("Run() error = %v", err) }

	health, err := analytics.NewLinkHealthService(q).Health(ctx, sum.UserID, fixedNow.AddDate(0, 0, -7), fixedNow)
	if err != nil { t.Fatalf("Health() error = %v", err) }

	reasons := map[string][]string{}
	duplicates := map[string][]string{}
	for _, item := range health.Items {
		reasons[item.Slug] = item.Reasons
		duplicates[item.Slug] = item.DuplicateSlugs
	}

	if !slices.Equal(reasons["demo-docs"], []string{"reported"}) {
		t.Fatalf("demo-docs reasons = %v, want [reported]", reasons["demo-docs"])
	}
	if !slices.Equal(reasons["demo-dup-a"], []string{"duplicate"}) ||
		!slices.Equal(duplicates["demo-dup-a"], []string{"demo-dup-b"}) {
		t.Fatalf("demo-dup-a = %v / %v", reasons["demo-dup-a"], duplicates["demo-dup-a"])
	}
	if !slices.Equal(reasons["demo-dup-b"], []string{"duplicate"}) ||
		!slices.Equal(duplicates["demo-dup-b"], []string{"demo-dup-a"}) {
		t.Fatalf("demo-dup-b = %v / %v", reasons["demo-dup-b"], duplicates["demo-dup-b"])
	}
	for _, slug := range []string{"demo-webinar", "demo-old-campaign"} {
		if !slices.Equal(reasons[slug], []string{"no_clicks"}) {
			t.Fatalf("%s reasons = %v, want [no_clicks]", slug, reasons[slug])
		}
	}
	if _, ok := reasons["demo-disabled"]; ok { t.Fatal("disabled link appears in link health") }
	if health.LinksTotal != 9 || health.LinksActive != 8 || health.LinksDisabled != 1 {
		t.Fatalf("health links = %d/%d/%d, want 9/8/1", health.LinksTotal, health.LinksActive, health.LinksDisabled)
	}
	if health.AttentionTotal != 5 { t.Fatalf("AttentionTotal = %d, want 5", health.AttentionTotal) }
}

func TestSeedDoesNotDuplicateBlockedDomains(t *testing.T) {
	deps, _ := newDeps(t, fixedNow)
	ctx := context.Background()
	opts := seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword}
	if _, err := seed.Run(ctx, deps, opts); err != nil { t.Fatalf("first Run() error = %v", err) }
	if _, err := seed.Run(ctx, deps, opts); err != nil { t.Fatalf("second Run() error = %v", err) }

	var count int
	if err := deps.Pool.QueryRow(ctx,
		`SELECT count(*) FROM blocked_domains WHERE domain IN ('malware.example','phish.example')`).Scan(&count); err != nil {
		t.Fatalf("blocked count: %v", err)
	}
	if count != 2 { t.Fatalf("blocked domains = %d, want 2", count) }

	var reason string
	if err := deps.Pool.QueryRow(ctx,
		`SELECT coalesce(reason,'') FROM blocked_domains WHERE domain = 'phish.example'`).Scan(&reason); err != nil {
		t.Fatalf("phish reason: %v", err)
	}
	if reason != "phishing" { t.Fatalf("phish.example reason = %q, want phishing", reason) }
}
```

- [ ] **Step 2: Run the tests to verify they fail**

```sh
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' \
  go test ./internal/seed/ -run 'TestSeedLinkHealth|TestSeedDoesNot' -v
```

Expected: FAIL, `undefined: seed.Summary.Reports` or an empty reasons map.

- [ ] **Step 3: Implement the extras in `seed.go`**

After the links, inside the same transaction:

```sql
INSERT INTO link_reports (link_id, reporter_email, reason, created_at)
SELECT $1, NULL, $2, $3
WHERE NOT EXISTS (
  SELECT 1 FROM link_reports WHERE link_id = $1 AND resolved_at IS NULL
)
-- $3 = now.AddDate(0, 0, -2)

INSERT INTO blocked_domains (domain, reason) VALUES ($1, $2)
ON CONFLICT (domain) DO NOTHING
-- malware.example -> NULL, phish.example -> "phishing"
```

Set `Summary.Reports` from `SELECT count(*) FROM link_reports r JOIN links l ON l.id = r.link_id WHERE l.user_id = $1 AND r.resolved_at IS NULL`, `Summary.BlockedDomains` to the number of ensured domains (2). Extend the printed block with:

```
  reports    1 open
  blocked    2 domains
  health     1 reported, 2 duplicate, 2 no clicks
```

The `health` line is computed from the fixture, not from a query: links with a `reportReason`, links whose destination repeats, and links with `human == 0`. It describes the default 7-day range only.

- [ ] **Step 4: Run the tests to verify they pass**

```sh
cd api && gofmt -l ./internal/seed && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' \
  go test ./internal/seed/ -v
```

Expected: PASS, five tests.

- [ ] **Step 5: Commit**

```bash
git add api/internal/seed
git commit -m "feat(seed): add reports and blocked domains"
```

---

### Task 4: `shortie seed` command and remote guard

**Files:**
- Create: `api/internal/seed/guard.go`
- Modify: `api/cmd/shortie/main.go`
- Test: `api/internal/seed/guard_test.go`

**Interfaces:**
- Produces: `seed.CheckDatabaseURL(raw string, allowRemote bool) (loopback bool, err error)`.
- Produces CLI: `shortie seed [--email] [--password] [--reset]`, env `DATABASE_URL`, `SEED_PASSWORD`, `SEED_ALLOW_REMOTE=1`.

- [ ] **Step 1: Write the failing table test**

```go
func TestCheckDatabaseURL(t *testing.T) {
	cases := []struct{
		name, url string
		allow     bool
		wantLoop  bool
		wantErr   bool
	}{
		{"loopback ipv4", "postgres://postgres@127.0.0.1:55432/shortie", false, true, false},
		{"localhost", "postgres://postgres@localhost:5432/shortie", false, true, false},
		{"ipv6", "postgres://postgres@[::1]:5432/shortie", false, true, false},
		{"remote refused", "postgres://user:pw@db.example.com:5432/shortie", false, false, true},
		{"remote allowed", "postgres://user:pw@db.example.com:5432/shortie", true, false, false},
		{"not a url", "://bad", false, false, true},
	}
	...
}
```

`allowRemote == true` never returns an error for a well-formed URL.

- [ ] **Step 2: Run it to verify it fails**

```sh
cd api && go test ./internal/seed/ -run TestCheckDatabaseURL -v
```

Expected: FAIL, `undefined: seed.CheckDatabaseURL`.

- [ ] **Step 3: Write `guard.go`**

Parse with `net/url`. Loopback hosts: `127.0.0.1`, `::1`, `localhost` (case-insensitive, strip brackets via `Hostname()`). Empty host or parse error → error naming the raw URL's scheme failure, not the password. Non-loopback with `allowRemote == false` → `fmt.Errorf("refusing to seed non-loopback database %q (set SEED_ALLOW_REMOTE=1)", host)`.

- [ ] **Step 4: Run the guard test to verify it passes**

```sh
cd api && go test ./internal/seed/ -run TestCheckDatabaseURL -v
```

Expected: PASS, six cases.

- [ ] **Step 5: Wire the subcommand in `main.go`**

Before `config.Load()`:

```go
if len(os.Args) > 1 && os.Args[1] == "seed" {
	os.Exit(runSeed(logger, os.Args[2:]))
}
```

`runSeed` mirrors `runAdmin`: read `DATABASE_URL` (missing → exit 2), `flag.NewFlagSet("seed", flag.ContinueOnError)` with `-email` (default `seed.DefaultEmail`), `-password`, `-reset`; `allowRemote := os.Getenv("SEED_ALLOW_REMOTE") == "1"`; call `seed.CheckDatabaseURL` (error → stderr, exit 1); password order flag → `SEED_PASSWORD` → `seed.DefaultPassword` when loopback, otherwise exit 1 telling the operator to set `SEED_PASSWORD`; open the pool with `db.Open`; `db.Migrate`; call `seed.Run` with `Out: os.Stdout`; any error → exit 1. Accept `-h`/`--help` by printing the flagset usage and exiting 0.

- [ ] **Step 6: Seed the default cluster twice and compare**

```sh
cd api
export DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie?sslmode=disable'
go run ./cmd/shortie seed
go run ./cmd/shortie seed
```

Expected: both runs print the same block, `links 9`, `clicks 113 human, 8 bot`.

- [ ] **Step 7: Verify the guards and reset**

```sh
cd api
DATABASE_URL='postgres://u:p@db.example.com/x' go run ./cmd/shortie seed; echo "exit=$?"
DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie?sslmode=disable' \
  SEED_PASSWORD='another-pass' go run ./cmd/shortie seed
DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie?sslmode=disable' \
  go run ./cmd/shortie seed --reset
```

Expected: remote exits 1 without connecting; the `SEED_PASSWORD` run prints `password   (from SEED_PASSWORD)`; `--reset` rebuilds and prints the same counts.

- [ ] **Step 8: Prove the empty-cluster path**

```sh
infra/scripts/dev.sh reset --yes
cd api && DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie?sslmode=disable' go run ./cmd/shortie seed
```

Expected: seed migrates first, then prints the full block; no `relation "users" does not exist`.

- [ ] **Step 9: Commit**

```bash
git add api/internal/seed/guard.go api/internal/seed/guard_test.go api/cmd/shortie/main.go
git commit -m "feat(cli): add the seed subcommand with a remote guard"
```

---

### Task 5: Docs and end-to-end verification

**Files:**
- Create: `docs/DEVELOPMENT.md`
- Modify: `README.md` ("Run locally" section)

**Interfaces:**
- Consumes: `infra/scripts/dev.sh` commands and the seed output from Tasks 1–4.

- [ ] **Step 1: Write `docs/DEVELOPMENT.md`**

Sections: Prerequisites (Go 1.27+, bun, Postgres 18 server and client), Start (`infra/scripts/dev.sh up`, `go run ./cmd/shortie seed`, `bun dev` in `web/`), Demo account (email `demo@shortie.test`, password `demo12345`, verified, nine links), Seed flags (`--email`, `--password`, `--reset`, `SEED_PASSWORD`, `SEED_ALLOW_REMOTE`), Reset (`dev.sh reset --yes` destroys the cluster), Tests (the `TEST_DATABASE_URL` command already in the README), Troubleshooting (port 55432 held by another cluster → `SHORTIE_PGPORT`; stale `postmaster.pid` → `dev.sh stop` then `up`; data survived `/tmp` cleanup because the cluster is in `$HOME`).

- [ ] **Step 2: Update the README**

Replace the hand-rolled four-step "Run locally" block with the script path as the recommended start and keep the env explanation. Use `shortie` as the dev database name, not `shortie_test`. Add the seed command and the demo credentials table. Link `docs/DEVELOPMENT.md`. Leave the native `initdb` commands as a short "or do it by hand" note.

- [ ] **Step 3: Run the full Go suite**

```sh
cd api && gofmt -l . && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' \
  go test -race ./...
```

Expected: `gofmt` empty, every package `ok`.

- [ ] **Step 4: Run the web checks**

```sh
cd web && bun run typecheck && bun run lint && bun run build
```

Expected: all three exit 0.

- [ ] **Step 5: Log in and walk the pages**

Start the API with `DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie?sslmode=disable' PORT=8080 BASE_URL='http://localhost:3001' IP_SALT='dev-salt' go run ./cmd/shortie` and the web app on 3001. Log in as `demo@shortie.test` / `demo12345`; open `/dashboard`, `/dashboard/links`, `/dashboard/analytics`, `/dashboard/link-health`, `/dashboard/qr-codes`, `/dashboard/safety`; confirm no console errors (`next dev` log has no error lines, `curl` returns 200), the Link health table shows the five expected rows with visible reason text, and the QR page lists only enabled links.

- [ ] **Step 6: Commit**

```bash
git add docs/DEVELOPMENT.md README.md
git commit -m "docs: document the local cluster and the demo seed"
```
