import "server-only"

import type { Link } from "./api-client"
import { API_URL } from "./upstream"

type GoFetchInit = {
  method?: string
  body?: unknown
  cookie?: string | null
  headers?: Record<string, string>
  redirect?: RequestRedirect
}

// Server-side call to the Go origin. The browser never uses this; it goes
// through the BFF instead. Both paths build their headers in lib/upstream.ts.
export async function goFetch(path: string, init: GoFetchInit = {}): Promise<Response> {
  const headers = new Headers(init.headers)

  const secret = process.env.ORIGIN_SECRET
  if (secret) headers.set("x-origin-secret", secret)
  if (init.cookie) headers.set("cookie", init.cookie)

  let body: string | undefined
  if (init.body !== undefined) {
    headers.set("content-type", "application/json")
    body = JSON.stringify(init.body)
  }

  return fetch(API_URL + path, {
    method: init.method ?? "GET",
    headers,
    body,
    cache: "no-store",
    redirect: init.redirect ?? "follow",
  })
}

import type { Range } from "./ranges"

// The range names live in lib/ranges.ts so the selector, the parser, and the
// API types cannot drift.
export type OverviewRange = Range

export type Overview = {
  range: OverviewRange
  from: string
  to: string
  links_total: number
  links_active: number
  clicks_all_time: number
  clicks: number
  clicks_previous: number
  bots: number
  clicks_by_day: { day: string; clicks: number; mobile: number; desktop: number }[]
  device_split: { name: string; clicks: number }[]
  top_links: { id: number; slug: string; title: string; clicks: number }[]
  recent_links: Link[]
}

export async function getOverview(
  range: OverviewRange,
  cookie: string | null,
): Promise<Overview> {
  const res = await goFetch(`/api/overview?range=${range}`, { cookie })
  if (!res.ok) throw new Error("could not load the overview")
  return (await res.json()) as Overview
}

// The list endpoint pages by cursor and caps each page at 50, so the dashboard
// table would silently show the first 50 links while the KPI counts all of
// them. Follow the cursor to the end, with a page ceiling so a bad cursor
// cannot loop forever (40 pages is 2000 links).
const LINK_PAGE_LIMIT = 40
export async function getAllLinks(cookie: string | null, q = ""): Promise<Link[]> {
  const out: Link[] = []
  let cursor = ""

  for (let page = 0; page < LINK_PAGE_LIMIT; page++) {
    const search = new URLSearchParams()
    if (q) search.set("q", q)
    if (cursor) search.set("cursor", cursor)
    const res = await goFetch(`/api/links?${search.toString()}`, { cookie })
    // Throwing rather than breaking: an empty array would read as "this user
    // has no links" and a late failure would silently truncate the list.
    if (!res.ok) throw new Error("could not load the links")

    const body = (await res.json()) as { links: Link[]; next_cursor?: string }
    out.push(...body.links)

    if (!body.next_cursor || body.links.length === 0) break
    cursor = body.next_cursor
  }

  return out
}

export type BlockedDomain = {
  domain: string
  reason: string
  created_at: string
}

export async function getBlockedDomains(cookie: string | null): Promise<BlockedDomain[]> {
  const res = await goFetch("/api/blocked-domains", { cookie })
  if (!res.ok) throw new Error("could not load the blocklist")
  return ((await res.json()) as { domains: BlockedDomain[] }).domains
}

export type HealthReason = "reported" | "duplicate" | "no_clicks"

export type HealthItem = {
  id: number
  slug: string
  title: string
  destination: string
  clicks: number
  last_clicked_at: string | null
  reasons: HealthReason[]
  duplicate_slugs: string[]
}

export type LinkHealth = {
  range: OverviewRange
  from: string
  to: string
  links_total: number
  links_active: number
  links_disabled: number
  human_clicks: number
  bot_clicks: number
  items: HealthItem[]
  attention_total: number
  items_truncated: boolean
}

export async function getLinkHealth(
  range: OverviewRange,
  cookie: string | null,
): Promise<LinkHealth> {
  const res = await goFetch(`/api/link-health?range=${range}`, { cookie })
  if (!res.ok) throw new Error("could not load the link health report")
  return (await res.json()) as LinkHealth
}

export type LinkStats = {
  from: string
  to: string
  total: number
  bots: number
  clicks_by_day: { day: string; clicks: number }[]
  top_referrers: { name: string; clicks: number }[]
  countries: { name: string; clicks: number }[]
  devices: { name: string; clicks: number }[]
}

export async function getLinkStats(
  id: number,
  range: OverviewRange,
  cookie: string | null,
): Promise<LinkStats> {
  const res = await goFetch(`/api/links/${id}/stats?range=${range}`, { cookie })
  if (!res.ok) throw new Error("could not load the link stats")
  return (await res.json()) as LinkStats
}
