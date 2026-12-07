import "server-only"

import { z } from "zod"

// The Go origin. Server Components and the BFF both talk to this host; the
// browser only ever talks to the Next origin.
export const API_URL = (process.env.API_URL ?? "http://localhost:8080").replace(/\/+$/, "")

// The paths the browser is allowed to reach through the BFF. Anything else is
// a 404, so a bug in the UI cannot turn this route into an open proxy.
const literalPaths = new Set([
  "/api/auth/signup",
  "/api/auth/login",
  "/api/auth/logout",
  "/api/auth/me",
  "/api/auth/verify",
  "/api/auth/verify/resend",
  "/api/auth/password",
  "/api/auth/password/reset",
  "/api/auth/password/reset/confirm",
  "/api/auth/logout-all",
  "/api/auth/account",
  "/api/links",
  "/api/overview",
  "/api/link-health",
  "/api/blocked-domains",
  "/api/report",
])

const linkByID = z.string().regex(/^\/api\/links\/[0-9]+$/)
const linkStats = z.string().regex(/^\/api\/links\/[0-9]+\/stats$/)
const linkQR = z.string().regex(/^\/api\/links\/[0-9]+\/qr\.svg$/)

export function isAllowedPath(path: string): boolean {
  if (literalPaths.has(path)) return true
  return (
    linkByID.safeParse(path).success ||
    linkStats.safeParse(path).success ||
    linkQR.safeParse(path).success
  )
}

// Cloudflare sets x-real-ip on Vercel. Locally nothing does, and Go treats the
// loopback address as the client.
export function clientIpFrom(request: Request): string {
  const real = request.headers.get("x-real-ip")
  if (real) return real

  const forwarded = request.headers.get("x-forwarded-for")
  if (forwarded) {
    const first = forwarded.split(",")[0]?.trim()
    if (first) return first
  }
  return "127.0.0.1"
}

type UpstreamHeaderInput = {
  cookie?: string | null
  clientIp?: string | null
  country?: string | null
  origin?: string | null
  contentType?: string | null
  accept?: string | null
  userAgent?: string | null
  secFetchSite?: string | null
}

// Only the headers Go reads are forwarded. Incoming x-forwarded-* is dropped on
// purpose: the client does not get to pick its own address.
export function upstreamHeaders(input: UpstreamHeaderInput): Headers {
  const headers = new Headers()

  if (input.cookie) headers.set("cookie", input.cookie)
  if (input.contentType) headers.set("content-type", input.contentType)
  if (input.accept) headers.set("accept", input.accept)
  if (input.userAgent) headers.set("user-agent", input.userAgent)
  if (input.secFetchSite) headers.set("sec-fetch-site", input.secFetchSite)
  if (input.origin) headers.set("origin", input.origin)
  if (input.country) headers.set("cf-ipcountry", input.country)
  // Never send CF-Connecting-IP from here. Cloudflare reads that header as
  // proof the request already passed through its edge and answers a proxied
  // upstream with error 1000 "DNS points to prohibited IP" before the origin
  // runs. X-Client-IP carries the same value under a name Cloudflare ignores.
  if (input.clientIp) headers.set("x-client-ip", input.clientIp)

  const secret = process.env.ORIGIN_SECRET
  if (secret) headers.set("x-origin-secret", secret)

  return headers
}