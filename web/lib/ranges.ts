// One label map for every range control and every card that names its window,
// so the selector, the KPI captions, and the chart title cannot drift apart.
export const rangeLabel: Record<"7d" | "30d" | "90d", string> = {
  "7d": "Last 7 days",
  "30d": "Last 30 days",
  "90d": "Last 3 months",
}

// The cookie holds the saved default. Server components cannot read
// localStorage, so the preference has to travel with the request.
export const RANGE_COOKIE = "shortie_range"
export const DEFAULT_RANGE = "7d"

export type Range = "7d" | "30d" | "90d"

export function isRange(value: string | undefined): value is Range {
  return value === "7d" || value === "30d" || value === "90d"
}

// An unknown or missing value falls back to the default, so a hand-edited URL
// or a stale cookie cannot send an invalid range to the API.
export function parseRange(raw: string | undefined): Range {
  return isRange(raw) ? raw : DEFAULT_RANGE
}
