import "server-only"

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