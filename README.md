# Shortie

A small URL shortener: create a short link, share it, watch the clicks.

The interesting part is not the feature list. It is that the whole thing runs on
free tiers with one process, one database, and no monthly bill beyond a domain.

## Status

| Part | State |
|---|---|
| API (auth, links, redirect, stats, abuse, admin CLI) | done, tested |
| Web pages and dashboard | next, waiting on visual direction |
| Live deployment | not deployed yet |
| Warm and cold latency numbers | not measured yet |

Nothing in this file is a measured claim until the "Measured" section has real
output from `infra/scripts/measure.sh`.

## Stack

| Layer | Choice | Why |
|---|---|---|
| Language | Go, standard library `net/http` | one static binary, no framework to keep updated |
| Database | Postgres on Neon, `pgx/v5` + `sqlc` | typed queries without an ORM; scale to zero fits free tier |
| Migrations | `goose` embedded in the binary | no separate migration runner on a free host |
| Hosting | Render free web service, Docker | sleeps after idle, which the design accepts |
| Edge | Cloudflare proxy | TLS, caching rules, and `CF-IPCountry` for analytics |
| Uptime | Better Stack free plan | alerts on `/health` |
| Email | Resend | verification and password reset only |

## How a request flows

```
                    Cloudflare
                        |  adds X-Origin-Secret, CF-Connecting-IP, CF-IPCountry
                        v
   Render (one Go process, 512 MB)
   +--------------------------------------------------+
   | RequestID -> RealIP -> AccessLog -> RequireOrigin |
   |                                                   |
   |  GET /{slug}   -> LRU cache -> Postgres lookup    |
   |                     |                             |
   |                     +-> 302 no-store + click event|
   |                                                   |
   |  /api/v1/...   -> auth, links, stats, report      |
   |  /health       -> no database access             |
   +--------------------------------------------------+
              |                          |
        click buffer              pgxpool (max 5)
        flush every 2s                  |
              +-------------------> Neon Postgres
```

Click events go through an in-memory buffer that never blocks the redirect. If
the buffer is full a click is dropped and counted; a slow database must not turn
into a slow redirect.

## Run locally

```sh
# 1. a database
initdb -D /tmp/shortie-pg -U postgres --auth=trust
pg_ctl -D /tmp/shortie-pg -o "-p 55432 -k /tmp" start
createdb -h 127.0.0.1 -p 55432 -U postgres shortie_test

# 2. the service
cd api
DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' \
IP_SALT='dev-salt' BASE_URL='http://localhost:8080' \
MIGRATE_ON_START=true go run ./cmd/shortie

# 3. try it
curl -s -X POST localhost:8080/api/v1/auth/signup \
  -H 'Content-Type: application/json' \
  -d '{"email":"you@example.test","password":"rahasia123"}' -c /tmp/cookies.txt
curl -s -X POST localhost:8080/api/v1/links \
  -H 'Content-Type: application/json' -b /tmp/cookies.txt \
  -d '{"destination":"https://example.com","slug":"demo"}'
curl -i localhost:8080/demo
```

Without `RESEND_API_KEY` the mailer writes verification and reset links to the
log instead of sending them.

## Tests

```sh
cd api
TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' \
  go test -race ./...
```

Integration tests share one database and serialize themselves with a Postgres
advisory lock, so `go test ./...` is safe to run as a whole.

## API

| Method | Path | Notes |
|---|---|---|
| `POST` | `/api/v1/auth/signup` | sets the session cookie, mails a verification link |
| `POST` | `/api/v1/auth/login` | session cookie, `SameSite=Lax`, `HttpOnly` |
| `POST` | `/api/v1/auth/logout` | deletes the session row |
| `GET` | `/api/v1/auth/verify?token=...` | single use, 24 hour expiry |
| `POST` | `/api/v1/auth/password/reset` | same answer for known and unknown addresses |
| `GET`/`POST` | `/api/v1/auth/password/reset/confirm` | single use, one hour expiry, drops all sessions |
| `GET` | `/api/v1/links` | cursor paginated, `?q=` filters slug and destination |
| `POST` | `/api/v1/links` | custom slug or random 7 character slug |
| `PATCH` | `/api/v1/links/{id}` | destination, title, disabled |
| `DELETE` | `/api/v1/links/{id}` | evicts the cache entry |
| `GET` | `/api/v1/links/{id}/stats?range=7d\|30d` | bots counted separately |
| `POST` | `/api/v1/report` | abuse report, 5 per hour per IP |
| `GET` | `/{slug}` | 302, `Cache-Control: no-store` |
| `GET` | `/health` | never touches the database |

## Operator commands

Takedown, click reconciliation, abuse reports, and salt rotation are documented
in [infra/RUNBOOK.md](infra/RUNBOOK.md).

## Measured

Not measured yet. Once deployed:

```sh
./infra/scripts/measure.sh https://<domain>/<slug>
./infra/scripts/measure.sh --cold https://<domain>/<slug>
```

Record the output of both here, verbatim, without rounding it up.

## Evidence

Real users and real clicks only. Empty until the deployment has any.

| Metric | Value |
|---|---|
| Accounts | not measured |
| Links created | not measured |
| Human clicks | not measured |
