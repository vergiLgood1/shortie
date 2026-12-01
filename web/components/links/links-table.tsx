"use client"

import { useEffect, useRef, useState } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import { SearchIcon } from "lucide-react"

import { DataTable } from "@/components/data-table"
import { EmptyState } from "@/components/dashboard/empty-state"
import { CreateLinkDialog } from "@/components/links/create-link-dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import type { Link } from "@/lib/api-client"

// The Links page renders the dashboard's table untouched. Only the search box
// lives here: the query belongs in the URL so a refresh or a shared link shows
// the same rows, and the server does the matching.
export function LinksTable({
  links,
  canCreate,
  failed,
}: {
  links: Link[]
  canCreate: boolean
  failed: boolean
}) {
  const router = useRouter()
  const searchParams = useSearchParams()
  const query = searchParams.get("q") ?? ""

  const [search, setSearch] = useState(query)
  const dragging = useRef(query)

  useEffect(() => {
    if (search === dragging.current) return
    const timer = setTimeout(() => {
      dragging.current = search
      const next = new URLSearchParams(searchParams.toString())
      if (search) next.set("q", search)
      else next.delete("q")
      router.replace(`/dashboard/links?${next.toString()}`)
    }, 300)
    return () => clearTimeout(timer)
  }, [search, searchParams, router])

  return (
    <div className="flex flex-col gap-4">
      <div className="px-4 lg:px-6">
        <div className="relative w-full sm:max-w-xs">
          <SearchIcon className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            type="search"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Search by slug or destination"
            aria-label="Search links"
            className="pl-8"
          />
        </div>
      </div>

      {failed ? (
        <div className="px-4 lg:px-6">
          <div
            role="alert"
            className="flex flex-col items-start gap-3 rounded-xl border border-dashed px-6 py-10"
          >
            <p className="font-medium">Could not load your links</p>
            <p className="text-muted-foreground max-w-md text-sm">
              The API did not answer, so this is not an empty list. Your links are still
              there.
            </p>
            <Button variant="outline" size="sm" onClick={() => router.refresh()}>
              Try again
            </Button>
          </div>
        </div>
      ) : links.length === 0 ? (
        <div className="px-4 lg:px-6">
          {query ? (
            <EmptyState title={`No links match "${query}"`}>
              <div className="flex flex-col items-center gap-3">
                Try a shorter search, or clear it to see every link.
                <Button variant="outline" size="sm" onClick={() => setSearch("")}>
                  Clear search
                </Button>
              </div>
            </EmptyState>
          ) : (
            <EmptyState title="Create your first link">
              <div className="flex flex-col items-center gap-3">
                {canCreate
                  ? "A destination and an optional custom slug are all it takes."
                  : "Confirm your email from the banner above, then create your first link."}
                <CreateLinkDialog
                  disabled={!canCreate}
                  label="Create your first link"
                />
              </div>
            </EmptyState>
          )}
        </div>
      ) : (
        <DataTable key={query} links={links} canCreate={canCreate} />
      )}
    </div>
  )
}
