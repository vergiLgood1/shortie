# Shortie runbook

Operator notes for the single free-tier instance. Everything here is a one-shot
command or an environment change; there is no admin web route.

## Takedown a link

```sh
DATABASE_URL='postgres://user:pass@host/db?sslmode=require' \
  go run ./cmd/shortie admin disable promo
```

`disable` sets `links.disabled_at`, so redirects answer 404 and public reads stop
working. The command also evicts the entry from its own process cache, but the
running web process keeps its own copy until that cache entry expires. Treat the
cache TTL as the maximum time a freshly disabled link can still redirect.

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
