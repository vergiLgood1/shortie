import { z } from "zod"

const DASHBOARD = "/dashboard"
const BASE = "http://shortie.invalid"

// After login the app may send the user back to ?next=. Only a relative path
// inside this app is accepted; everything else becomes the dashboard. Without
// this check `?next=https://evil.test` is an open redirect.
//
// A literal check on the raw string is not enough. Browsers and the URL parser
// drop tab, CR and LF from a URL, so "/\r/evil.test" turns into "//evil.test"
// after parsing and leaves the origin. The value is therefore validated by
// parsing it against a fixed base and requiring the origin to survive.
const relativePath = z
  .string()
  .startsWith("/")
  .refine((value) => !/[\u0000-\u001f\u007f]/.test(value))
  .refine((value) => !value.includes("\\"))
  .refine((value) => {
    try {
      return new URL(value, BASE).origin === BASE
    } catch {
      return false
    }
  })

export function safeNextPath(raw: string | null | undefined): string {
  if (!raw) return DASHBOARD
  const parsed = relativePath.safeParse(raw)
  if (!parsed.success) return DASHBOARD

  // Hand the router the parsed path, not the original text, so nothing the URL
  // parser would normalize away survives into the navigation.
  const url = new URL(parsed.data, BASE)
  return url.pathname + url.search + url.hash
}