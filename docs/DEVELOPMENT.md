# Local development

Shortie runs as two native processes and one Postgres cluster. Nothing here
needs Docker.

## Prerequisites

| Tool | Version | Check |
|---|---|---|
| Go | 1.27+ | `go version` |
| bun | any current | `bun --version` |
| Postgres server and client | 18.x | `postgres --version`, `psql --version` |

`initdb`, `pg_ctl`, `pg_isready`, `psql`, and `createdb` must be on `PATH`.
The script never downloads or builds a database server.

## Start

```sh
# 1. the cluster: created once, then started
infra/scripts/dev.sh up

# 2. the demo account: nine links, 90 days of clicks, one open report
infra/scripts/dev.sh seed

# 3. the API. BASE_URL is the web origin, because it is what the browser
#    Origin header and the links in email are compared against.
cd api
DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie?sslmode=disable' \
  IP_SALT='dev-salt' BASE_URL='http://localhost:3000' \
  MIGRATE_ON_START=true go run ./cmd/shortie

# 4. the web app, in a second terminal
cd web
bun install
cp .env.example .env.local    # API_URL=http://localhost:8080
bun dev
```

Open http://localhost:3000 and sign in with the demo account.

## Demo account

| | |
|---|---|
| Email | `demo@shortie.test` |
| Password | `demo12345` |
| State | verified, created 120 days ago |

The fixture exercises every dashboard page:

- Nine links: eight active, one disabled.
- 113 human clicks and 8 bot clicks across 90 days, so the 7d, 30d, and 90d
  ranges differ.
- One reported link, one pair with the same destination, two links that never
  had a click.
- Two blocked domains (`malware.example`, `phish.example`) and one open abuse
  report.

`blocked_domains` is global. The seed adds those two rows to whatever local
database it runs against; see the guard below.

## Seed flags

```sh
infra/scripts/dev.sh seed                 # idempotent; safe to re-run
infra/scripts/dev.sh seed --reset         # delete the demo user, rebuild
infra/scripts/dev.sh seed --email me@local.test
infra/scripts/dev.sh seed --password 'another-pass'
```

| Input | Effect |
|---|---|
| `--email` | Demo address. Default `demo@shortie.test`. |
| `--password` | Password. Falls back to `SEED_PASSWORD`, then `demo12345` on loopback. |
| `--reset` | `DELETE` the demo user first; `ON DELETE CASCADE` clears its links, clicks, and reports. |
| `SEED_PASSWORD` | Password when it is not passed as a flag. Required for a non-loopback database. |
| `SEED_ALLOW_REMOTE=1` | Allow seeding a database that is not on loopback. Off by default. |

Two runs with the same clock produce identical clicks: the RNG is seeded with
`42`, clicks are deleted and rebuilt, and `links.click_count` is recomputed from
the row count. Timestamps are relative to `now` truncated to the hour, so a run
in a later hour slides the whole history forward by that delta while the counts
stay the same.

## Reset

```sh
infra/scripts/dev.sh reset --yes
```

This stops the cluster, deletes `~/.local/share/shortie-pg`, and creates an
empty one. Every account and link is gone. Use `dev.sh stop` when you only want
to stop Postgres.

## Tests

```sh
cd api
TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' \
  go test -race ./...
```

Integration tests share `shortie_test` and serialize with a Postgres advisory
lock. The demo data lives in `shortie`; the tests never touch it.

## Troubleshooting

**`port 55432 is held by another cluster`.** Another Postgres is already
listening. Either stop it or pick a port:

```sh
SHORTIE_PGPORT=55433 infra/scripts/dev.sh up
```

`dev.sh up` prints the `DATABASE_URL` for the cluster it started, so pass that
same value to the API and to `dev.sh seed`.

**`pg_ctl: another server might be running` after a crash.** The cluster has a
stale `postmaster.pid`. Run `infra/scripts/dev.sh stop`, then `up`. If stop
refuses, remove `~/.local/share/shortie-pg/postmaster.pid` only after confirming
no `postgres` process is using that directory.

**The demo account disappeared.** The cluster lives in `$HOME`, not `/tmp`, so
it survives a reboot. It does not survive `dev.sh reset --yes` or a manual
`rm -rf`. Run `dev.sh up` and `dev.sh seed` again.

**`relation "users" does not exist`.** The database exists but was never
migrated. `shortie seed` migrates on its own; if you are calling the API instead,
set `MIGRATE_ON_START=true` for that run.

**`prepared statement name is already in use`.** The migration ran through a
pooled endpoint while another instance migrated at the same time. Set
`DATABASE_URL_DIRECT` to the non-pooled connection string; migrations use it
when present and never use named prepared statements.

**Cloudflare answers `403 error code: 1000` / "DNS points to prohibited IP".**
Something sent a `CF-Connecting-IP` header from outside Cloudflare. Cloudflare
reads that header as proof the request already crossed its edge and refuses to
proxy it. The web app forwards the browser address as `X-Client-IP` for this
reason; do not rename it back.
