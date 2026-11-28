import { Suspense } from "react"

import { LinkTable } from "@/components/links/link-table"
import { goFetch } from "@/lib/api-server"
import type { LinksPage } from "@/lib/api-client"
import { requireSession, sessionCookieHeader } from "@/lib/session"

export default async function LinksPage({
  searchParams,
}: {
  searchParams: Promise<{ q?: string }>
}) {
  const user = await requireSession()
  const { q } = await searchParams
  const cookie = await sessionCookieHeader()

  const search = q ? `?q=${encodeURIComponent(q)}` : ""
  const res = await goFetch(`/api/links${search}`, { cookie })
  const initial: LinksPage = res.ok ? await res.json() : { links: [], next_cursor: "" }

  return (
    <Suspense fallback={null}>
      <LinkTable initial={initial} canCreate={user.email_verified} />
    </Suspense>
  )
}