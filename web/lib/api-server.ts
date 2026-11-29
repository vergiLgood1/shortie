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

export type OverviewRange = "7d" | "30d" | "90d"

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