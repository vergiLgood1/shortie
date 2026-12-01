import { Suspense } from "react"

import { LinksTable } from "@/components/links/links-table"
import type { Link } from "@/lib/api-client"
import { getAllLinks } from "@/lib/api-server"
import { requireSession, sessionCookieHeader } from "@/lib/session"

export default async function LinksPage({
  searchParams,
}: {
  searchParams: Promise<{ q?: string }>
}) {
  const user = await requireSession()
  const { q } = await searchParams
  const cookie = await sessionCookieHeader()
  const query = (q ?? "").trim()

  // The dashboard table is the one table. It pages on the client, so the search
  // result has to arrive whole: follow the cursor instead of handing it the
  // first page and letting "Page 1 of 1" hide the rest.
  let links: Link[] = []
  let failed = false
  try {
    links = await getAllLinks(cookie, query)
  } catch {
    failed = true
  }

  return (
    <Suspense fallback={null}>
      <LinksTable links={links} canCreate={user.email_verified} failed={failed} />
    </Suspense>
  )
}
