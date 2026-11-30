# Shortie tools, link health, and safety

Status: draft, waiting on approval.
Builds on `2026-11-29-shortie-dashboard-template-design.md`. Supersedes its
"navDocuments stays a placeholder" ruling (resolved decision 3).

## Goal

Fill the sidebar's last placeholder block, and split one confused word into two
honest features:

- **Report abuse** is a public safety action: a visitor reports someone else's
  link. No account, no shell.
- **Reports** is not a page any more. The useful report a signed-in owner needs
  is **Link health**: which of my links is dead, reported, or duplicated.

The result: `Documents` becomes `Tools`, Link health and Safety join navMain, and
the public report form leaves the signed-in shell it was moved into.

## Non-goals

- CSV export and import. They belong on the Links toolbar and are a later scope.
- A `Reported` tab in the links table.
- API tokens, integrations, or a public API.
- Trash / restore (needs soft delete).
- Scheduled email digest (needs cron plus a working mail domain).
- QR styling (colour, logo, frames) or bulk QR sheets.
- Per-link analytics beyond what `GET /api/links/{id}/stats` already returns.

## Decisions locked

1. The `Documents` group is retired. It becomes **Tools** with two real items:
   **QR codes** and **UTM builder**.
2. **Link health** is analysis, not a tool, so it lives in navMain directly after
   Analytics.
3. **Safety** also lives in navMain, as the fifth item — the same count the
   template shipped.
4. **Report abuse** stays public at `/report`, outside `(app)`. The
   `app/(app)/dashboard/report` page is deleted: that layout calls
   `requireSession()`, and a phishing recipient has no account to sign in with.
5. Link health reports problems only: **no human clicks in range**, **unresolved
   abuse reports**, **duplicate destinations**. Disabled links are excluded —
   disabling is a deliberate state, not a fault.
6. Export stays out of this scope.

## Navigation

| Block | Items |
|---|---|
| navMain | Dashboard `/dashboard`, Links `/dashboard/links`, Analytics `/dashboard/analytics`, Link health `/dashboard/link-health`, Safety `/dashboard/safety` |
| Tools | QR codes `/dashboard/qr-codes`, UTM builder `/dashboard/utm-builder` |
| navSecondary | Settings `/dashboard/settings`, Get Help `#` (known dead link), Report abuse `/report`, Search (command palette) |

Component work:

- Rename `web/components/nav-documents.tsx` → `nav-tools.tsx`, label `Tools`.
- Delete the per-item `More` dropdown (`Open` / `Share` / `Delete`) and the
  trailing `More` menu item. Neither has a destination.
- Fix `app-sidebar.tsx`: `url: "dashboard/report"` was missing its leading slash,
  so from `/dashboard/links` it resolved to `/dashboard/dashboard/report`.

## Page: Link health (`/dashboard/link-health`)

Range toggle `7d | 30d | 90d`, default `7d`, drives `?range=` the same way the
dashboard chart does. Server-rendered from `GET /api/link-health`.

Layout:

1. Four stat cards, `tabular-nums` on every number: **Clicks** (humans, range),
   **Bots** (range), **Links checked**, **Needs attention**.
2. One table of attention rows. Columns: **Link** (`/slug` mono badge + title),
   **Reason** (chip per finding), **Clicks in range**, **Last click**, **Action**.
   Reason chips, in fixed order:
   - `Reported` — at least one unresolved row in `link_reports`.
   - `Duplicate destination` — another enabled link of the same user stores the
     exact same destination string. Every member of the group is flagged, and the
     other slugs are printed under the chips so touch and keyboard users see them.
   - `No clicks` — zero human clicks in range, and the link existed before the
     window started. A link created two minutes ago is not dead yet.
3. Row action **Disable** calls the existing `PATCH /api/links/{id}` through the
   BFF, then `router.refresh()`. No new mutation endpoint.
4. Empty state: **"Nothing needs attention in this range."**
5. Below `md`, rows stack (link, chips, clicks, action) instead of scrolling
   sideways. Same breakpoint the links table already uses.

Bug-avoidance: the checked set is enabled links only, and the disabled count is
shown in the KPI card footer so the exclusion is visible rather than silent.

The `no_clicks` predicate is exact: `links.disabled_at IS NULL`,
`links.created_at < from`, and zero non-bot clicks in `[from, to)`. A link created
inside the window is never "dead yet". `reported` is deliberately **not**
range-bound: an unresolved report stays visible until an admin resolves it.

### API: `GET /api/link-health?range=7d|30d|90d`

`RequireUser`, same range parser as the overview (`parseOverviewRange`), so `7d`
stays seven buckets and an unknown value is a `400`, not a silent default.

```json
{
  "range": "7d",
  "from": "2026-11-22T14:03:00Z",
  "to": "2026-11-29T14:03:00Z",
  "links_total": 6,
  "links_active": 6,
  "links_disabled": 0,
  "human_clicks": 4,
  "bot_clicks": 4,
  "items": [
    {
      "id": 12,
      "slug": "launch",
      "title": "Launch post",
      "destination": "https://example.com/launch",
      "clicks": 0,
      "last_clicked_at": null,
      "reasons": ["no_clicks"],
      "duplicate_slugs": []
    }
  ]
}
```

`reasons` is never empty: a link that is not flagged does not appear in `items`.
Order: `reported`, `duplicate`, `no_clicks`; rows sorted by first reason, then
oldest last click, then slug.

Field sources, so no number gets a second definition:

- `links_total` and `links_active` come from the existing `OverviewTotals` query;
  `links_disabled = links_total - links_active`.
- `human_clicks` and `bot_clicks` come from the existing `OverviewRange` query.
- `last_clicked_at` is the link's most recent **human** click of all time, not just
  inside the range; `null` when it has never been clicked.
- `items` is capped at 100 rows. When the cap trims the list the response sets
  `"items_truncated": true` and the page says so under the table. Without the cap
  a 2 000-link account would ship a 2 000-row RSC payload. `attention_total`
  carries the uncapped count so the **Needs attention** card never shows the
  cap value as if it were the total.

### Queries to add (`internal/db/queries/stats.sql`)

- `LinkHealthClicks` :many — every enabled link of the user, left-joined to its
  clicks; `count(c.id) FILTER (WHERE c.is_bot = false AND c.clicked_at >= @from
  AND c.clicked_at < @to)` for `clicks`, and
  `max(c.clicked_at) FILTER (WHERE c.is_bot = false)` for `last_clicked_at`. The
  join stays unbounded so the last click is all-time; the window lives in the
  filter.
- `LinkHealthOpenReports` :many — `link_reports` joined to `links`, filtered
  `l.user_id = @owner AND r.resolved_at IS NULL`, grouped by `r.link_id`.
- `LinkHealthDuplicateDestinations` :many — enabled links of the user grouped by
  `destination` with `HAVING count(*) > 1`, returning `destination` plus
  `array_agg(slug ORDER BY slug)`.

Destination comparison is the exact stored string. Destinations are trimmed on
write but never normalised, and normalising here would merge genuinely different
URLs (trailing slash, path case), so false negatives are preferred to false
merges.

## Page: Safety (`/dashboard/safety`)

Read-only reference: what Shortie refuses to shorten, and why.

- Explainer card: a blocked domain also blocks its subdomains; links already
  stored are not rewritten, they just stop being creatable.
- Table: **Domain**, **Reason** (falls back to `—`), **Added** (`tabular-nums`
  date). Server-rendered, no client state.
- Empty state: **"No domains are blocked."**
- Cap at 200 rows, ordered by domain. No pagination; the list is small.

### API: `GET /api/blocked-domains`

`RequireUser`. Response: `{"domains":[{"domain":"evil.test","reason":"phishing","created_at":"…"}]}`.

`reason` is published verbatim, so it stays a short classification, never an
internal note about the report that led to the block.

The existing `ListBlockedDomains` query feeds `blocklist.Refresh` and stays
domain-only. Widening it and capping it for the page would silently stop blocking
domain 201, so the page gets its own query: `ListBlockedDomainsDetailed` selects
`domain`, `coalesce(reason, '')`, and `created_at`, ordered by domain with
`LIMIT 200`. `internal/abuse/blocklist.go` is untouched.

## Page: QR codes (`/dashboard/qr-codes`)

Grid of enabled links. Each card:

- `<img src="/api/links/{id}/qr.svg?scale=6" alt="QR code for /slug">`
- `/slug` in mono, destination truncated.
- **Download SVG** (`<a href="…/qr.svg?scale=10" download="{slug}.svg">`) and
  **Copy short link**.
- Client-side text filter by slug, title, or destination. Empty state:
  **"Create a link to get its QR code."**

Disabled links are hidden: their redirect is off, so their QR would be a
dead end. The page says so in one line under the title.

### API: `GET /api/links/{id}/qr.svg?scale=1..16`

`RequireUser`, `404` for another user's link. Content is `BASE_URL + "/" + slug`
from Go's config — never the request host, so it cannot be poisoned.
`Content-Type: image/svg+xml; charset=utf-8`, `Cache-Control: private, max-age=86400`.

Implementation: add `github.com/skip2/go-qrcode`, take `Bitmap()`, emit SVG `<rect>`
modules with a 4-module quiet zone. Default scale 6, clamped 1–16. No raster, no
client library.

`scale` that is missing, non-numeric, or out of range falls back to the default
instead of returning `400`; the value is cosmetic.

BFF: `lib/upstream.ts` allowlist gains `/api/links/[0-9]+/qr\.svg`, plus the two
literal paths `/api/link-health` and `/api/blocked-domains`. The BFF already
streams the body and copies headers, so the route handler needs no change.

## Page: UTM builder (`/dashboard/utm-builder`)

Pure client tool, no API, no persistence.

- Fields: destination (required, http/https), `utm_source`, `utm_medium`,
  `utm_campaign`, `utm_term`, `utm_content`.
- Composition uses `new URL()` + `searchParams.set`, so existing non-UTM query
  params on the destination survive and UTM params are replaced, not appended
  twice.
- Live preview in a mono, `break-all` block. Invalid destination shows an inline
  error and disables both buttons.
- **Copy URL**, and **Create link**, which opens `CreateLinkDialog` with the
  composed destination prefilled. `CreateLinkDialog` gains an optional
  `initialDestination` prop (used as the field's `defaultValue`); every existing
  call site is untouched. The dialog's content unmounts on close, so reopening it
  after editing the UTM fields shows the latest value without extra state.

## Report abuse revert

- Delete `web/app/(app)/dashboard/report/`.
- Restore `web/app/report/page.tsx` and `report-form.tsx` from `HEAD`
  (`git checkout HEAD -- web/app/report`).
- navSecondary entry becomes label `Report abuse`, url `/report`.

## Header

`web/components/site-header.tsx` gains titles: Link health, Safety, QR codes, UTM
builder. There is no `/dashboard/report` route any more.

## Design contract

- Attention chips use neutral chrome with the meaning in the word, per
  `DESIGN.md`. Only destructive actions use `--destructive`.
- `tabular-nums` on every count, date, and percentage.
- Radius ladder unchanged: cards 16, controls 12, badges pill.
- No `href="#"` anywhere after this scope except the known `Get Help` entry,
  which stays tracked as the single documented deviation.
- No placeholder metrics; every number has a source or the page does not ship.

## Tests

Go, `TEST_DATABASE_URL` set:

- Link health: a link older than the window with no clicks is flagged
  `no_clicks`; a link created inside the window with no clicks is not; a link
  with an unresolved report is flagged `reported` and also `no_clicks` when both
  apply; two links sharing a destination are both flagged with each other's slug;
  a disabled link is absent from `items` and counted in `links_disabled`; bot
  clicks do not count as human clicks.
- QR: a unit test on the payload builder asserts `BASE_URL + "/" + slug`. An SVG
  contains modules, not readable text, so asserting the slug inside the body would
  be a false test. The HTTP test asserts `200` plus `image/svg+xml` for the owner,
  `404` for another user, and that an out-of-range `scale` falls back instead of
  failing.
- Blocklist: the detailed query returns reason and created_at, honours the 200
  cap, and `ListBlockedDomains` still returns plain domains for the in-memory
  matcher.

Web: `bun run typecheck`, `bun run lint`, `bun run build`. Browser pass at 1280
and 390 px, light and dark, for all four pages, plus one unverified account to
confirm Link health and QR pages behave with zero links.

## Files touched (expected)

API:
`internal/analytics/link_health.go` (new), `link_health_test.go` (new),
`internal/db/queries/stats.sql`, `internal/db/queries/abuse.sql`,
`internal/links/qr.go` (new), `qr_test.go` (new), `internal/links/handler.go`,
`internal/abuse/blocklist.go`, `internal/server/server.go`, regenerated
`internal/db/sqlcgen/*`, `go.mod`, `go.sum`.

Web:
`app/(app)/dashboard/link-health/page.tsx` (new),
`…/link-health/health-table.tsx` (new),
`app/(app)/dashboard/safety/page.tsx` (new),
`app/(app)/dashboard/qr-codes/page.tsx` (new),
`…/qr-codes/qr-grid.tsx` (new),
`app/(app)/dashboard/utm-builder/page.tsx` (new),
`…/utm-builder/utm-form.tsx` (new),
`app/report/page.tsx` + `report-form.tsx` (restored),
`app/(app)/dashboard/report/*` (deleted),
`components/app-sidebar.tsx`, `components/nav-tools.tsx` (renamed from
`nav-documents.tsx`), `components/site-header.tsx`,
`components/links/create-link-dialog.tsx`, `lib/api-server.ts`,
`lib/upstream.ts`.

Docs: this file.

## Left to the builder

- Exact empty-state and helper copy.
- Icons for the new nav items (lucide).
- Whether the Link health stat cards reuse `Card` directly or a small local
  component; `SectionCards` is overview-specific and stays untouched.