import "server-only"

import { cookies } from "next/headers"

import { RANGE_COOKIE, isRange, parseRange, type Range } from "./ranges"

// The URL wins for one visit; otherwise the saved default. The cookie is read
// here rather than in the browser because these pages render on the server.
export async function resolveRange(raw: string | undefined): Promise<Range> {
  if (isRange(raw)) return raw
  const stored = (await cookies()).get(RANGE_COOKIE)?.value
  return parseRange(stored)
}
