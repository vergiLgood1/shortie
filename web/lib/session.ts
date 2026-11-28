import "server-only"

import { cache } from "react"
import { cookies } from "next/headers"
import { redirect } from "next/navigation"

import { goFetch } from "./api-server"

export type SessionUser = {
  id: number
  email: string
  email_verified: boolean
}

// The API sets a plain cookie over http and a __Host- prefixed one over https,
// so both names have to be read.
export async function sessionCookieHeader(): Promise<string | null> {
  const store = await cookies()
  const cookie = store.get("__Host-shortie_session") ?? store.get("shortie_session")
  if (!cookie) return null
  return `${cookie.name}=${cookie.value}`
}

// cache() keeps one render down to one /api/auth/me call even though the
// layout, the page, and the banner all ask for the session.
export const getSession = cache(async (): Promise<SessionUser | null> => {
  const cookie = await sessionCookieHeader()
  if (!cookie) return null

  const res = await goFetch("/api/auth/me", { cookie }).catch(() => null)
  if (!res || !res.ok) return null

  const body = (await res.json()) as { user?: SessionUser }
  return body.user ?? null
})

export async function requireSession(): Promise<SessionUser> {
  const user = await getSession()
  if (!user) redirect("/login")
  return user
}