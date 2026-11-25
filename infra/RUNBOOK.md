# Shortie runbook

Operator notes for the single free-tier instance. Everything here is a one-shot
command or an environment change; there is no admin web route.

## Environment

| Variable | Required | Notes |
|---|---|---|
| `DATABASE_URL` | yes | Neon pooled connection string, `sslmode=require` |
| `IP_SALT` | yes | salt for the hashed client IP in logs; rotating it starts a new hash epoch |
| `BASE_URL` | yes | absolute `http`/`https` origin, used for cookie `Secure` and email links |
| `ORIGIN_SECRET` | yes unless `BASE_URL` is localhost | shared secret Cloudflare adds to every proxied request; without it every client behind Cloudflare shares one rate-limit bucket |
| `MIGRATE_ON_START` | no | `true` only on a deploy that ships a migration |
| `RESEND_API_KEY`, `FROM_EMAIL` | no | without them verification and reset links are logged instead of mailed |

The web process refuses to start without `DATABASE_URL`, `IP_SALT`, and a
valid `BASE_URL`; `ORIGIN_SECRET` is also required unless `BASE_URL` points at
localhost.

## Deploy

1. Push to `main`. CI runs vet, staticcheck, `go test -race`, and a Docker build.
2. The deploy job calls the Render deploy hook. Nothing else deploys. If the
   `RENDER_DEPLOY_HOOK_URL` secret is unset the job logs a skip and stays green,
   so CI passes before the Render service exists.
3. Watch `/health` until it answers `{"status":"ok"}`. The endpoint never touches
   the database, so it stays green while Neon wakes up.
4. If the release ships a migration, set `MIGRATE_ON_START=true` for that deploy
   and set it back to `false` afterwards.

## Rollback

Render keeps previous deploys. Pick the last green one in the dashboard and
redeploy it, then confirm `/health`. Database migrations are forward-only: a
rollback that crosses a migration needs a matching down migration.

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
