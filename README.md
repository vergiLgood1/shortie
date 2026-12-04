# Shortie

A small URL shortener: create a short link, share it, watch the clicks.

The interesting part is not the feature list. It is that the whole thing runs on
free tiers with one process, one database, and no monthly bill beyond a domain.

## Status

| Part | State |
|---|---|
| API (auth, links, redirect, stats, abuse, admin CLI) | done, tested |
| Web pages and dashboard | done for the signed-in scope, tested by hand |
| Live deployment | not deployed yet |
| Warm and cold latency numbers | not measured yet |

Nothing in this file is a measured claim until the "Measured" section has real
output from `infra/scripts/measure.sh`.

## Stack

| Layer | Choice | Why |
|---|---|---|
| Language | Go, standard library `net/http` | one static binary, no framework to keep updated |
| Web | Next.js 16 App Router, Tailwind, shadcn/ui | server components read the API, the browser never holds an API token |
| Database | Postgres on Neon, `pgx/v5` + `sqlc` | typed queries without an ORM; scale to zero fits free tier |
| Migrations | `goose` embedded in the binary | no separate migration runner on a free host |
| Hosting | Render free web service, Docker | sleeps after idle, which the design accepts |
| Edge | Cloudflare proxy | TLS, caching rules, and `CF-IPCountry` for analytics |
| Uptime | Better Stack free plan | alerts on `/health` |
| Email | Resend | verification and password reset only |

## How a request flows

```
                            Browser
                           |  pages, forms, /api/*
                           v
               Next.js (web/, one origin)
               |                    |
   /api/* pass-through        server components
   (BFF, injects the secret)  (direct fetch)
               \                    /
                v                  v
                        Cloudflare
                            |  X-Origin-Secret, CF-Connecting-IP, CF-IPCountry
                            v
   Render (one Go process, 512 MB)
   +--------------------------------------------------+
   | RequestID -> RealIP -> AccessLog -> RequireOrigin |
   |                                                   |
   |  GET /{slug}   -> LRU cache -> Postgres lookup    |
   |                     |                             |
   |                     +-> 302 no-store + click event|
   |                                                   |
   |  /api/...   -> auth, links, stats, report      |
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
# 1. Postgres: one cluster in ~/.local/share/shortie-pg, created once
infra/scripts/dev.sh up

# 2. the demo account: nine links, 90 days of clicks, an open report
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

# 5. open http://localhost:3000 and sign in
```

| Demo account | |
|---|---|
| Email | `demo@shortie.test` |
| Password | `demo12345` |

`infra/scripts/dev.sh` also takes `status`, `stop`, `seed`, `psql`, and
`reset --yes`. The seed flags, the reset, and the troubleshooting list live in
[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md).

To build the database by hand instead, run `initdb -D /tmp/shortie-pg -U postgres
--auth=trust`, start it with `pg_ctl -D /tmp/shortie-pg -o "-p 55432 -k /tmp"
start`, create `shortie`, and point `DATABASE_URL` at it.

`web/.env.example` lists the two variables the web app reads: `API_URL`, the Go
origin that server components call directly, and `ORIGIN_SECRET`, the same value
the API expects when it is not on loopback. The browser never calls the Go
origin itself: `/api/*` on the Next origin is a pass-through that adds the
secret and forwards the session cookie.

Without `RESEND_API_KEY` the mailer writes verification and reset links to the
API log instead of sending them. Creating a link requires a verified address; an
unverified session can sign in and look around, but the create button is
disabled and the API answers `403 email_unverified`.

## Tests

```sh
cd api
TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' \
  go test -race ./...
```

Integration tests share one database and serialize themselves with a Postgres
advisory lock, so `go test ./...` is safe to run as a whole.

```sh
cd web
bun run typecheck
bun run lint
bun run build
```

## API

| Method | Path | Notes |
|---|---|---|
| `POST` | `/api/auth/signup` | sets the session cookie, mails a verification link, 3 per minute per IP |
| `POST` | `/api/auth/login` | session cookie, `SameSite=Lax`, `HttpOnly` |
| `POST` | `/api/auth/logout` | deletes the session row |
| `POST` | `/api/auth/verify/resend` | signed in only, 3 per hour per IP, silent when already verified |
| `GET` | `/api/auth/verify?token=` | confirms the address; JSON when `Accept: application/json`, HTML for links from older emails |
| `GET` | `/api/auth/me` | `id`, `email`, `email_verified` |
| `POST` | `/api/auth/password/reset` | same answer for known and unknown addresses |
| `GET`/`POST` | `/api/auth/password/reset/confirm` | single use, one hour expiry, drops all sessions |
| `GET` | `/api/links` | cursor paginated, `?q=` filters slug and destination |
| `POST` | `/api/links` | requires a verified email; custom or random 7 character slug |
| `PATCH` | `/api/links/{id}` | destination, title, disabled |
| `DELETE` | `/api/links/{id}` | evicts the cache entry |
| `GET` | `/api/links/{id}` | one link, `404` for a link owned by someone else |
| `GET` | `/api/links/{id}/stats?range=7d\|30d` | bots counted separately |
| `GET` | `/api/overview?range=7d\|30d\|90d` | totals, per-day clicks, device split, top links, five recent links |
| `POST` | `/api/report` | abuse report, 5 per hour per IP |
| `GET` | `/{slug}` | 302, `Cache-Control: no-store` |
| `GET` | `/health` | never touches the database |

## Security

- argon2id (64 MB, t=1, p=4) with a random salt; unknown emails still pay a hash.
- Opaque session tokens, stored only as SHA-256. Cookies are `HttpOnly`,
  `SameSite=Lax`, `Secure` and `__Host-` prefixed on https.
- Sessions end after 7 idle days and 30 days absolute; password reset drops
  every session.
- Email and reset tokens are hashed, single use, and only the newest link of a
  kind works.
- Login is limited per IP and per account; signup, reset, resend and report have
  their own quotas. Email sends are also capped per address.
- CSRF: state changes are POST with `SameSite=Lax` plus an `Origin` /
  `Sec-Fetch-Site` check. (typo fixed below)
- The browser only talks to the Next origin. `/api/*` there is a Route Handler
  with a path allowlist that injects `X-Origin-Secret`, forwards the session
  cookie and `CF-Connecting-IP`, and copies `Set-Cookie` unchanged.
- Destinations allow only `http`/`https` and pass a parent-domain blocklist.
  There is no server-side fetch of a destination.
- `CF-Connecting-IP` is trusted only with the Cloudflare `X-Origin-Secret`.
  Raw addresses are never stored, only a salted hash.
- HSTS on https, `nosniff`, `X-Frame-Options: DENY`, a same-origin referrer
  policy, and `Cache-Control: no-store` on auth JSON.
- Known gaps for tier 1: no MFA, no CAPTCHA (quotas are the mitigation), and
  signup still reveals an existing address with `409` because it signs the user
  in immediately.

## Operator commands

Takedown, click reconciliation, abuse reports, and salt rotation are documented
in [infra/RUNBOOK.md](infra/RUNBOOK.md). First-time hosting setup, environment
variables, DNS, and Cloudflare rules are in [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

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
