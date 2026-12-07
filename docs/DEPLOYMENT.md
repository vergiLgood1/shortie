# Deployment

Two hosts, one database, one edge. The steps below take the repository from
nothing to a live Shortie at `shorte.id`. Replace that domain with the real one
in every place it appears, and keep `BASE_URL` equal to the web origin: cookies,
email links, and the origin check all compare against it.

```
browser ──► Vercel (Next.js, sin1) ──► Cloudflare (api.shorte.id) ──► Render (Go, singapore)
                    │                                                     │
                    └── /<slug> handled by the Next route ─────────────────┘
                                                                          ▼
                                                                   Neon (ap-southeast-1)
```

## 1. Neon

1. Create a project in `ap-southeast-1` (closest to Render Singapore).
2. Copy the **pooled** connection string (`...-pooler...`) and append
   `?sslmode=require`. Render runs one process with `pgxpool` capped at 5
   connections, so the pooled endpoint is the right one.
3. Keep the direct string for `psql`, for the admin commands in
   `infra/RUNBOOK.md`, and for `DATABASE_URL_DIRECT`. Migrations refuse to share
   the pooler: PgBouncer hands each transaction a different session, and two
   instances starting at once collide on prepared statement names.

## 2. Render (API)

1. New → Blueprint → pick the repository. Render reads `infra/render.yaml`:
   Docker, free plan, Singapore, one instance, health check `/health`,
   `autoDeploy: false`.
2. Fill the environment (all marked `sync: false` in the blueprint):

   | Variable | Value |
   |---|---|
   | `DATABASE_URL` | Neon pooled string with `sslmode=require` |
   | `DATABASE_URL_DIRECT` | the same database without `-pooler`, used only by migrations |
   | `BASE_URL` | `https://shorte.id` (the web origin, not the API) |
   | `ORIGIN_SECRET` | `openssl rand -base64 32` |
   | `IP_SALT` | `openssl rand -hex 16` |
   | `RESEND_API_KEY` | Resend API key |
   | `FROM_EMAIL` | `Shortie <no-reply@mail.shorte.id>` |
   | `MIGRATE_ON_START` | `true` for this first deploy, `false` afterwards |

   The API refuses to start without `DATABASE_URL`, `IP_SALT`, a valid
   `BASE_URL`, and `ORIGIN_SECRET` when `BASE_URL` is not loopback.
3. Deploy, then poll `https://<service>.onrender.com/health` until it returns
   `{"status":"ok"}`. The endpoint never touches the database, so it answers
   while Neon is still waking up.
4. Settings → Custom Domains → add `api.shorte.id`. Wait for the certificate
   before turning on the Cloudflare proxy in step 4.
5. Settings → Deploy Hook → copy the URL into the GitHub secret
   `RENDER_DEPLOY_HOOK_URL`.

## 3. Vercel (web)

1. Import the repository. Root Directory `web`, Framework Next.js. Vercel
   detects `bun.lock` and runs `bun install` / `bun run build`;
   `web/vercel.json` pins the functions to `sin1`.
2. Environment variables (Production and Preview):

   | Variable | Value |
   |---|---|
   | `API_URL` | `https://api.shorte.id` |
   | `ORIGIN_SECRET` | the same value as Render, byte for byte |

   Nothing else is required at build time: every dashboard page is dynamic, so
   the build never calls the API.
3. Domains → add `shorte.id` and `www.shorte.id`. Leave the Cloudflare records
   for these DNS-only (grey cloud) so Vercel issues its own certificate.
4. Git integration deploys on every push to `main`. There is no deploy hook for
   the web app.

## 4. Cloudflare

1. DNS:

   | Type | Name | Content | Proxy |
   |---|---|---|---|
   | A / ALIAS | `@` | Vercel's target for the domain | DNS only |
   | CNAME | `www` | `cname.vercel-dns.com` | DNS only |
   | CNAME | `api` | `<service>.onrender.com` | Proxied |
   | MX / TXT | `mail` | the records Resend shows | DNS only |

2. SSL/TLS → Overview → **Full (strict)**.
3. Rules → Transform Rules → Modify Request Header:

   - Rule name: `origin secret`
   - When: `http.host eq "api.shorte.id"`
   - Then: set static `X-Origin-Secret` to the Render value.

   The header value is visible to every zone admin. Rotate it in Render, Vercel,
   and this rule in one sitting if that access changes. The Go binary rejects
   requests without it, so anyone who finds the `onrender.com` hostname still
   cannot use the API or poison a rate-limit bucket.
4. Optional, free plan allows one rate-limiting rule: `http.host eq
   "api.shorte.id" and http.request.uri.path eq "/api/auth/login"`, 20 requests
   per minute per IP. The API already limits login to 10/min per IP; the edge
   rule protects the instance from a burst that never reaches the handler.
5. Cache: leave the default. API responses are `no-store`; there is nothing to
   tune.

Short links are served by the Next route (`app/[slug]/route.ts`), so the only
public origin is `shorte.id`. Routing `/<slug>` straight from Cloudflare to
Render would save one hop, but every top-level page (`/login`, `/report`,
`/dashboard/*`) shares the same path space, so the rule has to list every page
and stay correct as pages are added. Not worth it at this traffic level; revisit
only if `infra/scripts/measure.sh` shows the redirect is the bottleneck.

## 5. GitHub

One secret: `RENDER_DEPLOY_HOOK_URL`. The deploy job skips with a log line while
it is unset, so the pipeline is green before the Render service exists.

Push to `main` → CI runs Go vet, staticcheck, govulncheck, `go test -race`,
the Docker build, and the web typecheck/lint/build → Render deploys the API →
Vercel deploys the web app.

## 6. Resend

1. Add `mail.shorte.id` as a sending domain, publish the SPF and DKIM records it
   shows, and wait for verification.
2. Add DMARC once SPF and DKIM pass:
   `v=DMARC1; p=quarantine; rua=mailto:dmarc@shorte.id`.
3. Send one verification mail to a Gmail address and confirm it lands in the
   inbox, not spam. Link creation requires a verified email, so a mail that never
   arrives is a dead end for every new account.

## 7. Smoke test

```sh
curl -fsS https://api.shorte.id/health          # {"status":"ok"}
curl -sI https://shorte.id/login | head -1      # 200
curl -sI https://shorte.id/<slug> | head -1     # 302 for a seeded link
```

Then in the browser: sign up, click the verification mail, create a link, open
it, rename and disable it from the table, request a password reset.

Record warm and cold redirect latency in `README.md` under "Measured":

```sh
./infra/scripts/measure.sh https://shorte.id/<slug>
./infra/scripts/measure.sh --cold https://shorte.id/<slug>
```

## Every deploy after the first

1. Push to `main`. CI must be green.
2. If the release ships a migration, set `MIGRATE_ON_START=true`, deploy, then
   set it back to `false`. Migrations are forward-only goose files embedded in
   the binary; they run before the server accepts traffic.
3. Watch `/health`, then open the dashboard once to confirm the API answers.

## Rollback

Render keeps previous deploys: pick the last green one and redeploy it, then
check `/health`. A rollback that crosses a migration needs a matching down
migration; without one, roll forward instead. On Vercel, promote the previous
deployment from the Deployments tab.

## Free-tier behaviour

| Limit | Consequence |
|---|---|
| Render sleeps after 15 minutes idle | first request pays a 30–60 s cold start; the redirect route has no database call to warm |
| One Render instance | in-memory rate limits and the click buffer are valid; a second instance would double every allowance |
| Restart or deploy | rate-limit counters reset, and buffered clicks (≤2 s) are lost; `admin reconcile` if a counter looks behind |
| Neon autosuspend | first query after idle is slow; the pool reconnects on its own |
| Vercel function limits | the BFF and `/<slug>` are plain proxies, so the default limits are far from binding |

## Rotations

- `ORIGIN_SECRET`: render → Vercel → Cloudflare transform rule, all in one
  deploy window; any mismatch makes every API call 403.
- `IP_SALT`: Render only. Analytics keeps working; old hashed addresses simply
  stop matching.
- `RESEND_API_KEY`: Render only; takes effect on restart.
