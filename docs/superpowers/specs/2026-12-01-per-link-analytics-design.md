# Per-link analytics page

Date: 2026-12-01
Status: awaiting approval
Supersedes: the "do not extend `parseRange`" instruction in
`docs/superpowers/plans/2026-11-28-shortie-web-foundation.md:257`.

## Intent

`/dashboard/analytics` is a placeholder card. It says per-link analytics is not
built, and points at the overview. Meanwhile the API already returns referrers,
countries, and devices per link; nothing renders them. The dashboard can tell
you *how many* clicks you got and nothing about *where* they came from.

This spec builds that page: one link at a time, over a range, with the three
dimensions the API already measures.

## Goals

- Answer "where did this link's clicks come from" for one link: referrer,
  country, device, and the shape of the traffic over time.
- Use the data already in `GET /api/links/{id}/stats`. No new aggregation query.
- Make `/dashboard/analytics` a real destination so the sidebar link is honest.
- Match `web/DESIGN.md`: one accent, tabular numerals, flat cards, no invented
  metrics.

## Non-goals

- CSV or chart export.
- Custom date ranges, hour buckets, or a live/realtime view.
- City, region, browser, OS, or UTM breakdowns. The click row does not carry
  them.
- Comparing two links side by side. The overview already ranks links.
- Replacing the expanded-row chart inside the Links table. That stays as a
  glance; this page is the report.

## Approaches

**A. Per-link report (chosen).** Route selection by `?link=<id>&range=<r>`,
server-rendered, one link at a time. Uses the existing endpoint as designed and
matches the placeholder's own promise ("a page per link, with referrers and
countries"). Cost: a user with ten links makes ten selections to see all ten.

**B. All-links comparison table.** One row per link with clicks per range,
sortable, plus aggregate charts. Rejected: `/dashboard` already renders
`top_links`, `device_split`, and the cross-link area chart, so B would be a
second overview. It also answers "which link wins", not "where did this traffic
come from".

**C. Per-link pages at `/dashboard/analytics/[id]`.** One URL per link, no
selector state. Rejected: a link opened from a stale bookmark or a deleted link
has no recovery path, and the range would either live in the URL anyway or reset
on every navigation. A query parameter keeps one page, one loading path, and one
error state.

## Decisions

1. **One page, two query parameters.** `/dashboard/analytics?link=<id>&range=<r>`.
   The page itself is a server component; the range control, the link selector,
   and the chart are client components. This mirrors `dashboard` and
   `link-health`.
2. **The per-link range gains `90d`.** In `api/internal/analytics/stats.go`,
   `parseRange` (currently `stats.go:158`) gains a `90d` case, and the 400 body
   at `stats.go:146` becomes `range must be 7d, 30d or 90d`. The comment at
   `api/internal/analytics/overview_handler.go:75` ("the per-link stats endpoint
   deliberately stays at 7d and 30d") becomes false and is rewritten to say both
   parsers now agree on 7d/30d/90d and differ only in the canonical label they
   return. Default stays `7d`. Reason: every other dashboard page offers
   7d/30d/90d; a report that cannot show the same window is a dead end.
   This reverses the instruction in
   `docs/superpowers/plans/2026-11-28-shortie-web-foundation.md:257`, which is
   annotated as superseded by this spec.
3. **The window travels with the payload and starts at UTC midnight.**
   `StatsResult` gains `from` and `to` (RFC3339, UTC), and `clicks_by_day`
   becomes dense: one bucket per UTC day in `[from, to)`, zero where nothing
   happened. `from` is the midnight that begins the oldest day in the range, and
   `to` is the moment of the request, so the series always sums to `total`.
   Reason: a bare `to - window` start is not a day boundary, so the oldest
   partial day lands in the totals but not in any bucket, and the chart
   understates the headline. The `from`/`to` pair also spares the browser from
   deriving dates from its own clock, which would put the chart and the total in
   different timezones. The Links-table drawer keeps working: it maps
   `clicks_by_day` into a day-keyed lookup, so dense input is already handled.
4. **Default link comes from a fallback chain.** With no `link` parameter:
   `overview.top_links[0].id` for the same range, else the first link from
   `getAllLinks` (ordered `created_at DESC`, see `queries/links.sql:26`), else
   the "No links yet" card. `OverviewTopLinks` inner-joins clicks in the window
   (`queries/stats.sql:106`), so it is empty for a user whose links saw no
   clicks in range; the second step is what makes a fresh account usable.
5. **The selector lists every link, disabled ones included.** Source is
   `getAllLinks` (`web/lib/api-server.ts:70`), which follows the cursor and
   stops at 40 pages. Past 2000 links the selector silently omits the rest; the
   page still works, and the cap is documented in a comment rather than fixed.
   Disabled links carry a "Disabled" badge.
6. **Interacting writes the resolved link into the URL.** Changing the range
   navigates to `?link=<currently shown id>&range=<new>`, so the link the user
   is reading survives a range change. Without this, the selector would show a
   link the URL does not name, and a range change would silently re-pick the
   busiest link for the new window.
7. **Each breakdown uses the shadcn chart form that fits its shape.** Referrer
   is a horizontal bar chart, because hostnames are long and a bar keeps them
   readable left to right. Country is a donut, because it answers "where is the
   bulk" at a glance and a handful of slices stay separable. Device is a radial
   ring chart, because `mobile`/`desktop`/`tablet` is a short fixed set and the
   rings read as one gauge rather than three competing bars. Series colours come
   from the data ramp (`--chart-1` through `--chart-5`) in rank order, never a
   second hue (`DESIGN.md:289`). The count is never tooltip-only: the bar labels
   each value, and the donut and the rings carry a ranked legend with the number
   in `tabular-nums`. Panels never pad to five rows, so a zero-count row cannot
   appear. Every chart also emits an `sr-only` sentence listing `name count`
   pairs, so a screen reader gets the ranking without the shapes.
8. **Country names, not codes.** `Intl.DisplayNames(["en"], { type: "region" })`
   turns `US` into "United States". The lookup is wrapped in `try`/`catch`
   because `.of()` throws `RangeError` on a structurally invalid region such as
   `unknown`; a throw, an empty result, and the `unknown` sentinel all render as
   "Unknown".
9. **Devices can be `mobile`, `desktop`, `tablet`, or `unknown`.** `classify`
   (`api/internal/server/server.go:179`) sets `tablet` for iPad and tablet user
   agents, and `unknown` for an empty one. `deviceLabels` in
   `web/components/dashboard/device-pie-chart.tsx:23` already names all four;
   export that map and reuse it instead of writing a second one.
10. **Referrer `direct` renders as "Direct".** That is the SQL sentinel for a
    click with no referrer (`queries/stats.sql:22`). Bots are excluded before
    grouping, so no bot sentinel reaches this page.
11. **The stat row is three numbers:** human clicks in the range, bot clicks in
    the range, and clicks per day over that range (`total / days`, one decimal,
    where `days` is the dense bucket count). No number the data cannot support.
12. **The stat cards are KPI cards.** They carry the standard
    `bg-linear-to-t from-primary/5 to-card` gradient that `DESIGN.md:267`
    requires and `link-health` already applies. That 5% tint is surface, not a
    signal; the only indigo marks are the active sidebar item, the active range
    button, and the chart's first series.
13. **Three KPI cards: 1 column below 640px, 2 at 640px, 3 at 1024px.** DESIGN
    only defines a 1/2/4 arrangement, so the three-card case is stated here
    rather than left to the wireframe.
14. **The range control copies `link-health` exactly:** a `ToggleGroup` at `sm`
    and above, a `Select` below it, `rangeLabel` mapping `7d`/`30d`/`90d` to
    "Last 7 days"/"Last 30 days"/"Last 3 months", and the same `aria-label`
    ("Select a range"). The link `Select` gets `aria-label="Select a link"`.
15. **Axis ticks are visible** with `tickFormatter={dayLabel}` and
    `minTickGap={24}`, so 90 points do not collide. The chart carries
    `role="img"` and an `aria-label` summarising total clicks and the range;
    `accessibilityLayer` alone gives keyboard navigation, not a description.
16. **No new dependency.** Charts use `ChartContainer` and `recharts`; controls
    use the existing select, toggle-group, badge, and card primitives.

## Shape

```
Analytics
┌ Product launch ─ demo-launch ──────────────────────────────────────────┐
│ https://example.com/launch                          [demo-launch ▾]     │
│                                              [7 days|30 days|3 months]  │
└────────────────────────────────────────────────────────────────────────┘
┌────────────────┐ ┌────────────────┐ ┌────────────────┐
│ Human clicks   │ │ Bot clicks     │ │ Per day        │
│ 46             │ │ 4              │ │ 0.5            │
└────────────────┘ └────────────────┘ └────────────────┘
┌ Clicks, last 3 months ───────────────────────────────────────┐
│        ▁▂▅▇▆▃▂                                               │
└──────────────────────────────────────────────────────────────┘
┌ Referrer ──────────┐ ┌ Country ───────────┐ ┌ Device ─────────┐
│ google.com  █████18│ │ United States ███20│ │ mobile   ████30 │
│ Direct      ███  12│ │ Indonesia     ██ 9 │ │ desktop  ██  16 │
│ x.com       ██    7│ │ Germany       █  6 │ │ tablet   █    0 │
└────────────────────┘ └────────────────────┘ └─────────────────┘
```

The header shows the link title as the page title, the slug, a "Disabled" badge
when applicable, and the destination on one truncated line with a `title`
attribute. Cards use a 16px radius and a 1px ring; numbers are `tabular-nums`.
Panels render only the rows the API returned: a zero row is a sketch
placeholder, not a padded state.

## Data contract

`GET /api/links/{id}/stats?range=7d|30d|90d` returns:

| Field | Meaning |
|---|---|
| `from`, `to` | window bounds, RFC3339 UTC; `from` is always UTC midnight, `to` is the request time (new) |
| `total` | human clicks in the window |
| `bots` | bot clicks in the window |
| `clicks_by_day` | human clicks per UTC day, **dense**: one entry per day in the window, summing to `total` |
| `top_referrers` | up to 5, `direct` for no referrer |
| `countries` | up to 5 ISO-3166 alpha-2 codes, `unknown` for no country |
| `devices` | up to 5, `mobile`/`desktop`/`tablet`/`unknown` |

## Edge cases

| Case | Behaviour |
|---|---|
| No links at all | "No links yet" card, link to the dashboard table. No stats call. |
| Links exist, none clicked in range | Default falls back to the newest link; the page renders with a flat chart and "No clicks in this range" in each panel. |
| `link` names another user's link, or a missing id | API answers 404; the page shows the "Could not load the report" card. |
| Link exists, zero clicks in range | Flat baseline; each panel shows "No clicks in this range". |
| API down | Error card with a reload instruction, same as `link-health`. |
| Unknown range in URL | Falls back to `7d`. |
| Non-numeric `link` in URL | Treated as absent, so the default chain runs. |
| Disabled link selected | Renders normally, with the "Disabled" badge in the header. |
| More than 2000 links | Selector shows the first 2000 by `created_at DESC`; the page still renders. |
| Very long title, slug, or destination | Truncated, with the full value in `title`. |

## Implementation surface

- `api/internal/analytics/stats.go`: `90d` case, 400 message, `From`/`To` on
  `StatsResult`, `fillDayCounts`.
- `api/internal/analytics/overview_handler.go`: rewrite the stale comment.
- `api/internal/analytics/stats_test.go`: new range cases and the dense-days
  assertion.
- `web/lib/api-server.ts`: `LinkStats` type and `getLinkStats(id, range, cookie)`.
- `web/components/dashboard/device-pie-chart.tsx`: export `deviceLabels`.
- `web/app/(app)/dashboard/analytics/page.tsx`: replace the placeholder.
- `web/app/(app)/dashboard/analytics/*.tsx`: the selector, range control, stat
  row, chart, and the three breakdown panels.
- `docs/superpowers/plans/2026-11-28-shortie-web-foundation.md:257`: mark the
  `parseRange` instruction superseded.

No change is needed in `web/lib/upstream.ts`: the BFF already allows
`/api/links/<id>/stats` (`upstream.ts:28`), and no change is needed in
`api/internal/server/server.go`: the route is already wired.

## Testing

**Go** (`api/internal/analytics/stats_test.go`, package `analytics_test`). The
range parser is unexported, so every case goes through `NewHandler` with
`httptest`:

- `?range=90d` returns 200 and a `from` that is UTC midnight.
- A human click inserted at `now-80d` is inside `total` for `90d` and outside it
  for `30d`.
- `clicks_by_day` has one entry per day: 7 for `7d`, 30 for `30d`, 90 for
  `90d`, consecutive and zero-filled, and its clicks sum to `total` for every
  range (a click in the day before the window must not appear in either).
- `?range=1y` and `?range=garbage` return 400 with the new message.

**Web:** `bun run typecheck`, `bun run lint`, `bun run build`.

**Browser**, against the demo seed (the seed dates clicks relative to the hour it
runs, so only the 90-day total is stable):

- Cold visit with no parameters lands on a link and prints it in the selector.
- `demo-launch` over `90d` reports 46 human clicks; `7d` is less than or equal to
  `90d`.
- Changing the range keeps the same link in the URL and the selector.
- Changing the link updates the header, the chart, and all three panels.
- A link with no clicks shows the flat state.
- `?link=999999` shows the error card.
- Keyboard: selector and range reachable, operable, and labelled; the chart has
  an accessible name.
