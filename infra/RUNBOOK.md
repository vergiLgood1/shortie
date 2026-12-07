# Shortie runbook

Operator notes for the single free-tier instance. Everything here is a one-shot
command or an environment change; there is no admin web route.

## Environment

| Variable | Required | Notes |
|---|---|---|
| `DATABASE_URL` | yes | Neon pooled connection string, `sslmode=require` |
| `DATABASE_URL_DIRECT` | no | same database without `-pooler`; migrations use it because a transaction pooler cannot hold a schema-change session |
| `IP_SALT` | yes | salt for the hashed client IP in logs; rotating it starts a new hash epoch |
| `BASE_URL` | yes | absolute `http`/`https` origin, used for cookie `Secure` and email links |
| `ORIGIN_SECRET` | yes unless `BASE_URL` is localhost | shared secret Cloudflare adds to every proxied request; without it every client behind Cloudflare shares one rate-limit bucket |
| `MIGRATE_ON_START` | no | `true` only on a deploy that ships a migration |
| `RESEND_API_KEY`, `FROM_EMAIL` | no | without them verification and reset links are logged instead of mailed |

The API process refuses to start without `DATABASE_URL`, `IP_SALT`, and a
valid `BASE_URL`; `ORIGIN_SECRET` is also required unless `BASE_URL` points at
localhost.

The web app (Vercel) needs only `API_URL` and the same `ORIGIN_SECRET`. The full
first-time setup, DNS records, and Cloudflare rules are in
[docs/DEPLOYMENT.md](../docs/DEPLOYMENT.md).

## Security limits

All counters are in memory, so a deploy resets them. That is acceptable because
the service runs one instance.

| Control | Limit |
|---|---|
| Signup | 3 per minute per IP |
| Login | 10 per minute per IP, plus 10 failures per account per 15 minutes |
| Reset request | 5 per hour per IP |
| Verification resend | 3 per hour per IP, signed in only |
| Abuse report | 5 per hour per IP |
| Emails to one address | 5 per hour, across verification and reset |
| Password | 12 to 256 characters |
| Session | 7 idle days, 30 days absolute |

Creating a link requires `users.email_verified_at`. Unverified sessions get
`403 email_unverified`; `POST /api/auth/verify/resend` sends a new link.
Only the newest verification or reset link works, so an older email stops
working as soon as a resend is sent.

A repeated failure against one account locks that account's sign-in for 15
minutes. An attacker can trigger this on purpose; it is a deliberate trade-off
against credential stuffing spread across many IPs.

## Email deliverability

Before the first real signup, finish the sending domain in Resend and publish:

- SPF: the Resend `include` on the sending subdomain.
- DKIM: the keys Resend shows for that subdomain.
- DMARC: start with `v=DMARC1; p=quarantine; rua=mailto:...` once SPF and DKIM
  pass, so a forged sender cannot reuse the domain.

Verify with `dig TXT <subdomain>` and send one test message to a Gmail address.
Without these records verification and reset mail lands in spam or is rejected,
which makes the verified-email requirement for link creation a dead end.

## Deploy

1. Push to `main`. CI runs vet, staticcheck, govulncheck, `go test -race`, the
   Docker build, and the web typecheck/lint/build.
2. The deploy job calls the Render deploy hook. Nothing else deploys the API. If
   the `RENDER_DEPLOY_HOOK_URL` secret is unset the job logs a skip and stays
   green, so CI passes before the Render service exists. Vercel deploys the web
   app from the same push through its Git integration.
3. Watch `/health` until it answers `{"status":"ok"}`. The endpoint never touches
   the database, so it stays green while Neon wakes up.
4. If the release ships a migration, set `MIGRATE_ON_START=true` for that deploy
   and set it back to `false` afterwards.

## Rollback

Render keeps previous deploys. Pick the last green one in the dashboard and
redeploy it, then confirm `/health`. A rollback that crosses a migration needs a
matching down migration. On Vercel, promote the previous deployment.

## Rotate `IP_SALT`

1. Generate a new value and set it in Render.
2. Deploy. Analytics and abuse limits keep working; the old hashes simply stop
   matching new rows, which is the point of rotating.

Rotate after any suspected leak of the environment, and never store the old
value.

## Takedown a link

```sh
DATABASE_URL='postgres://user:pass@host/db?sslmode=require' \
  go run ./cmd/shortie admin disable promo
```

`disable` sets `links.disabled_at`, so redirects answer 404 and public reads stop
working. The command also evicts the entry from its own process cache, but the
running web process keeps its own copy for up to one minute. Treat that minute
as the maximum time a freshly disabled link can still redirect. Restart the
service if the link must die instantly.

## Recompute a click counter

```sh
DATABASE_URL='postgres://user:pass@host/db?sslmode=require' \
  go run ./cmd/shortie admin reconcile promo
```

Prints the recomputed `click_count`. Use it when a failed analytics flush left
the counter behind the `clicks` table.

## Read abuse reports

```sh
DATABASE_URL='postgres://user:pass@host/db?sslmode=require' \
  go run ./cmd/shortie admin reports
```

Lists unresolved reports, newest first, capped at 100 rows.

## Block a domain

Blocked domains are matched on label boundaries, so `evil.test` also blocks
`sub.evil.test` but never `notevil.test`.

```sql
INSERT INTO blocked_domains (domain, reason) VALUES ('evil.test', 'phishing');
```

The web process reloads the list every five minutes. Restart the service if the
block must apply immediately.

## Check dropped clicks

Clicks are buffered in memory and flushed every two seconds. A full buffer drops
new clicks and increments a counter; check the log for `click flush failed`, then
compare `links.click_count` with the `clicks` table:

```sql
SELECT l.slug, l.click_count, count(c.id) AS recorded
FROM links l LEFT JOIN clicks c ON c.link_id = l.id
GROUP BY l.slug, l.click_count
HAVING l.click_count <> count(c.id);
```

Run `admin reconcile <slug>` for any row that disagrees.
