# Demo seed and persistent local Postgres

Date: 2026-12-01
Status: proposed

## Intent

Anyone who clones Shortie should get a dashboard that looks lived-in after three
commands, without inventing clicks by hand:

```sh
infra/scripts/dev.sh up      # one persistent Postgres cluster
cd api && go run ./cmd/shortie seed
cd web && bun dev
```

The same account is the one used for screenshots and manual reviews, so the data
must be deterministic: running the seed twice gives the same numbers, not a
different graph.

## Why now

The `/tmp/opencode/shortie-pg` cluster that backed the last verification sweep was
removed with `/tmp`. Rebuilding it by hand (initdb, createdb, migrate, signup,
create links, insert clicks, file a report) took a whole session and produced a
different dataset each time. The dashboard pages now have enough behaviour —
link health reasons, QR filtering, safety list, analytics ranges — that a fixed
fixture pays for itself.

## Goals

- A Postgres cluster outside `/tmp` that survives reboot, started by one script.
- `shortie` and `shortie_test` databases both exist after `up`.
- A demo account whose data exercises every page: analytics ranges, link health
  reasons, QR grid, safety list, public report page.
- Seed is idempotent and deterministic. Second run changes nothing.
- Reseed from scratch with one flag.
- Credentials never hardcoded for a non-local database.

## Non-goals

- No Docker/Compose for now. The database is the only moving part; a native
  cluster adds no second build step and no daemon dependency.
- No container images for web or API beyond the existing `infra/Dockerfile`.
- No production seeding. A remote database is refused without an explicit
  override.
- No second demo user, no unverified-user fixture, no fake testimonials or
  metrics on marketing pages.
- No reset of global tables that other work depends on (`blocked_domains` is
  seeded only when a row is missing).

## Constraints

- Schema is `api/internal/db/migrations/00001_init.sql`; no migrations are added.
- `click_count` is a denormalised total of every click row, bots included
  (`admin reconcile` proves the definition). Seed must keep it consistent.
- Password hashing is argon2id in `internal/auth/password.go`. The seed must use
  `auth.HashPassword`, not a copy.
- `links.slug` is globally unique, so demo slugs carry a `demo-` prefix.
- `blocked_domains` is global; seeding it twice must not duplicate rows.
- Local Postgres is the same 18.7 already installed at `/usr/bin/postgres`; the
  script must not download or build a server.
- Seed writes with explicit SQL through the pool where sqlc has no insert that
  controls `created_at`, `click_count`, or `disabled_at`. Password hashing still
  comes from `auth.HashPassword`.

## Approaches

### A. Go subcommand `shortie seed` (chosen)

`api/cmd/shortie/main.go` already dispatches `admin` before loading config, and
`internal/admin` shows the shape: parse args, open the pool, run, print. A
sibling `internal/seed` package gets the same treatment.

- Reuses `auth.HashPassword` and `db.Open`; writes with explicit SQL so the
  fixture controls `created_at`, `click_count`, and `disabled_at`.
- Can print credentials and the resulting summary to stdout.
- Runs inside the API module, so `go test` covers it against `TEST_DATABASE_URL`.
- Costs one package plus one dispatch branch.

### B. SQL fixture executed by psql

- No Go code.
- Cannot hash a password without a precomputed literal (fragile, and the hash
  would be a committed secret).
- Click timestamps and counts drift by hand; idempotency needs `DO` blocks.
- Rejected: the hash problem alone makes it dishonest about "same password as
  signup".

### C. Extend the admin CLI

- Reuses `admin.Deps` and the `shortie admin` dispatch.
- Admin commands are operator actions against production (takedown, reconcile);
  a demo fixture next to them invites `admin seed` on a live database.
- Rejected: different audience, different safety story.

## Design

### `shortie seed` command

```
shortie seed [--email demo@shortie.test] [--password ...] [--reset]
```

- Reads `DATABASE_URL` like `admin`. Refuses to run when the URL host is not
  loopback (`127.0.0.1`, `localhost`, `::1`) unless `SEED_ALLOW_REMOTE=1`.
- Password resolution: `--password`, then `SEED_PASSWORD`, then the literal
  `demo12345`. The literal is only accepted on loopback; remote requires a flag
  or env value.
- `--reset` deletes the demo user (`ON DELETE CASCADE` clears links, clicks,
  reports and sessions) and rebuilds. Without `--reset`, an existing demo user is
  reused; its links are upserted by slug; its clicks are deleted and regenerated,
  so the second run lands on the same counts.
- Writes a summary: email, password, link count, human clicks, bot clicks,
  reported/duplicate/stale rows, blocked-domain count.

### Seed dataset

Deterministic RNG seeded with `42`. All timestamps are relative to "now" truncated
to the hour, so a run is stable within the hour and obviously fresh across days.

Demo user: `demo@shortie.test`, verified (`email_verified_at = now() - 30 days`),
created 120 days ago.

| slug | destination | state | purpose |
|---|---|---|---|
| `demo-launch` | `https://example.com/launch` | 46 human clicks, 4 bots, last click today | top link, mobile-heavy |
| `demo-newsletter` | `https://example.com/newsletter?utm_source=demo&utm_medium=email` | 31 human, 3 bots | desktop-heavy, UTM visible |
| `demo-docs` | `https://example.com/docs` | 18 human, 1 bot | open report → **Reported** |
| `demo-pricing` | `https://example.com/pricing` | 9 human | steady tail |
| `demo-webinar` | `https://example.com/webinar` | 0 clicks, created 21 days ago | **No clicks** |
| `demo-old-campaign` | `https://example.com/old-campaign` | 0 clicks, created 60 days ago | **No clicks** in 30d and 90d |
| `demo-dup-a` | `https://example.com/duplicate` | 3 human | **Duplicate destination** |
| `demo-dup-b` | `https://example.com/duplicate` | 2 human | **Duplicate destination** |
| `demo-disabled` | `https://example.com/archived` | 4 human, `disabled_at` set | hidden from QR and health |

Clicks spread over 90 days with a weekly rhythm and a recency bias, so the 7d,
30d and 90d analytics ranges differ. Devices: 62% mobile, 38% desktop. Countries:
US, DE, ID, GB. Referrers: `google.com`, `news.ycombinator.com`, `x.com`, and
`NULL` (direct). Bots are 7% of rows, `device_class` empty, referrer `crawler`.

Global rows, inserted only when absent:

- `blocked_domains`: `malware.example` (null reason), `phish.example` (phishing).
- One open `link_reports` row for `demo-docs`, reason
  "Impersonates a login page" (matches the public report form's length limits).

`links.click_count` is set to the total click rows of the link (human + bots),
matching `admin reconcile`.

### Local cluster

`infra/scripts/dev.sh up` creates the cluster once, then starts it:

- `PGDATA=${SHORTIE_PGDATA:-$HOME/.local/share/shortie-pg}`
- `PGPORT=${SHORTIE_PGPORT:-55432}`, Unix socket in `$PGDATA` (no `/tmp` socket).
- `initdb --auth=trust --username=postgres` (same trust model the README already
  documents; the port is bound to loopback).
- `createdb shortie`, `createdb shortie_test`.
- `pg_ctl start -l $PGDATA/server.log`, `pg_ctl status` for `status`.

The script checks whether the port is already held by another cluster and exits
with a clear message rather than starting on top of it. `stop` uses `pg_ctl -m
fast`. `reset` stops, removes `$PGDATA`, and calls `up`; it asks for `--yes`.

### Helper script

`infra/scripts/dev.sh`:

| command | effect |
|---|---|
| `up` | init (once) + start, print `DATABASE_URL` and the test URL |
| `stop` | `pg_ctl -m fast stop` |
| `status` | `pg_ctl status` + `pg_isready` |
| `reset --yes` | destroy the cluster and rebuild empty |
| `seed` | `cd api && go run ./cmd/shortie seed` against the local URL |
| `psql [shortie\|shortie_test]` | interactive shell |

The script fails loudly when `initdb`/`pg_ctl` are missing instead of falling back
to something else.

### Docs

- `docs/DEVELOPMENT.md`: prerequisites, three-command start, demo credentials,
  seed flags, reset, test database, troubleshooting (port 55432 busy, stale
  `postmaster.pid`).
- `README.md` "Run locally": keep the hand-rolled commands as the explanation, add
  the script path as the recommended shortcut, link the new doc.
- `.gitignore`: nothing new is required because the cluster lives in `$HOME`.

## Testing

- `internal/seed`: run once against `TEST_DATABASE_URL`, assert user verified,
  9 links, expected reasons via `analytics.NewLinkHealthService`, two blocked
  domains, one open report, `click_count` equals row count.
- Run twice: counts and `links.id` set unchanged; no duplicate blocked domains.
- `--reset`: old rows gone, same summary numbers.
- Remote guard: `DATABASE_URL` host `db.example.com` returns an error before any
  query runs.
- Script: `dev.sh up` on a fresh `SHORTIE_PGDATA`, `status` exits 0, `up` again is
  a no-op, `reset --yes` leaves an empty cluster.
- Manual: start cluster, seed, web login, screenshot all six dashboard pages.

## Open decisions (settled here)

- Postgres runs natively, not in Docker: one dependency less, and the host already
  has the binaries.
- Cluster lives in `$HOME/.local/share/shortie-pg`, not `/tmp`, so demo data
  survives reboot and `/tmp` cleanup.
- Demo password defaults to `demo12345` on loopback only; the seed prints it and
  the docs repeat it. A remote run must supply `SEED_PASSWORD`.
- Seed replaces clicks on every run rather than appending, so click totals never
  drift between runs.
