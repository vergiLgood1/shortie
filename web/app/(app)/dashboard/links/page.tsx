import { Suspense } from "react"

import { LinkTable } from "@/components/links/link-table"
import type { LinksPage } from "@/lib/api-client"
import { goFetch } from "@/lib/api-server"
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

  // The table keeps its own copy of the rows so "Load more" can append. After a
  // create, edit, or delete calls router.refresh(), a new key remounts it with
  // the server's fresh rows instead of leaving stale state on screen.
  const signature = [
    initial.links.map((link) => `${link.id}:${link.updated_at}:${link.click_count}`).join(","),
    initial.next_cursor,
    res.ok ? "ok" : "failed",
  ].join("|")

  return (
    <Suspense fallback={null}>
      <LinkTable
        key={signature}
        initial={initial}
        failed={!res.ok}
        canCreate={user.email_verified}
      />
    </Suspense>
  )
}