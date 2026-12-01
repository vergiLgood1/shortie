"use client"

import { useEffect, useRef, useState } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import {
  CopyIcon,
  ExternalLinkIcon,
  MoreHorizontalIcon,
  PencilIcon,
  SearchIcon,
  Trash2Icon,
} from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { CreateLinkDialog } from "@/components/links/create-link-dialog"
import { DeleteLinkDialog } from "@/components/links/delete-link-dialog"
import { EditLinkDialog } from "@/components/links/edit-link-dialog"
import { ApiClientError, listLinks, type Link, type LinksPage } from "@/lib/api-client"
import { cn } from "@/lib/utils"

const dateFormat = new Intl.DateTimeFormat("en-US", {
  month: "short",
  day: "numeric",
  year: "numeric",
  timeZone: "UTC",
})

export function LinkTable({
  initial,
  failed,
  canCreate,
}: {
  initial: LinksPage
  failed: boolean
  canCreate: boolean
}) {
  const router = useRouter()
  const searchParams = useSearchParams()
  const query = searchParams.get("q") ?? ""

  const [rows, setRows] = useState<Link[]>(initial.links)
  const [cursor, setCursor] = useState(initial.next_cursor)
  const [search, setSearch] = useState(query)
  const [loading, setLoading] = useState(false)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState("")
  const [copiedId, setCopiedId] = useState<number | null>(null)
  const [reloadKey, setReloadKey] = useState(0)
  const [editId, setEditId] = useState<number | null>(null)
  const [deleting, setDeleting] = useState<Link | null>(null)

  const firstRender = useRef(true)

  // loadMore awaits a request. If the search changed while it was in flight,
  // the first-page effect has already replaced the rows, so appending the old
  // page would mix two result sets.
  const activeQuery = useRef(query)
  useEffect(() => {
    activeQuery.current = query
  }, [query])

  useEffect(() => {
    if (firstRender.current) {
      firstRender.current = false
      return
    }

    let cancelled = false
    setLoading(true)
    setError("")

    listLinks({ q: query })
      .then((page) => {
        if (cancelled) return
        setRows(page.links)
        setCursor(page.next_cursor)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setError(err instanceof ApiClientError ? err.message : "Could not load your links.")
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [query, reloadKey])

  // The search box edits the URL, and the URL drives the request. One source of
  // truth means a refresh or a shared link shows the same rows.
  useEffect(() => {
    const timer = setTimeout(() => {
      if (search === query) return
      const next = new URLSearchParams(searchParams.toString())
      if (search) next.set("q", search)
      else next.delete("q")
      router.replace(`/dashboard/links?${next.toString()}`)
    }, 300)
    return () => clearTimeout(timer)
  }, [search, query, searchParams, router])

  async function loadMore() {
    setLoadingMore(true)
    const requestedQuery = query
    try {
      const page = await listLinks({ q: requestedQuery, cursor })
      if (activeQuery.current !== requestedQuery) return
      setRows((current) => [...current, ...page.links])
      setCursor(page.next_cursor)
    } catch (err) {
      setError(err instanceof ApiClientError ? err.message : "Could not load more links.")
    } finally {
      setLoadingMore(false)
    }
  }

  async function copy(slug: string, id: number) {
    await navigator.clipboard.writeText(`/${slug}`)
    setCopiedId(id)
    setTimeout(() => setCopiedId(null), 1500)
  }

  if (failed) {
    return (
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
    )
  }

  return (
    <div className="flex flex-col gap-4 px-4 lg:px-6">
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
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
        <div className="flex items-center justify-between gap-2 sm:justify-end">
          <p className="text-muted-foreground text-sm tabular-nums">
            {loading ? "Searching…" : `${rows.length}${cursor ? "+" : ""} shown`}
          </p>
          <CreateLinkDialog disabled={!canCreate} label="New link" />
        </div>
      </div>

      {error ? (
        <div role="alert" className="flex items-center gap-3 text-sm">
          <span className="text-destructive">{error}</span>
          <Button variant="outline" size="sm" onClick={() => setReloadKey((key) => key + 1)}>
            Retry
          </Button>
        </div>
      ) : null}

      <div className="overflow-hidden rounded-xl ring-1 ring-border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Short link</TableHead>
              <TableHead className="hidden md:table-cell">Destination</TableHead>
              <TableHead className="text-right">Clicks</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className="hidden lg:table-cell">Created</TableHead>
              <TableHead className="text-right">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {loading
              ? Array.from({ length: 3 }).map((_, index) => (
                  <TableRow key={index}>
                    <TableCell colSpan={6}>
                      <Skeleton className="h-6 w-full" />
                    </TableCell>
                  </TableRow>
                ))
              : rows.map((row) => (
                  <TableRow key={row.id}>
                    <TableCell>
                      <button
                        type="button"
                        onClick={() => copy(row.slug, row.id)}
                        className="inline-flex items-center gap-1.5 font-mono text-sm hover:underline"
                        title="Copy the short link"
                      >
                        /{row.slug}
                        {copiedId === row.id ? (
                          <span className="text-muted-foreground font-sans text-xs">
                            Copied
                          </span>
                        ) : (
                          <CopyIcon className="size-3 text-muted-foreground" />
                        )}
                      </button>
                    </TableCell>
                    <TableCell className="hidden max-w-[22rem] md:table-cell">
                      <span className="block truncate text-muted-foreground" title={row.destination}>
                        {row.title || row.destination}
                      </span>
                    </TableCell>
                    <TableCell className="text-right tabular-nums">
                      {row.click_count}
                    </TableCell>
                    <TableCell>
                      <Badge variant={row.disabled ? "outline" : "secondary"}>
                        {row.disabled ? "Disabled" : "Active"}
                      </Badge>
                    </TableCell>
                    <TableCell className="hidden whitespace-nowrap text-muted-foreground tabular-nums lg:table-cell">
                      {dateFormat.format(new Date(row.created_at))}
                    </TableCell>
                    <TableCell className="text-right">
                      <DropdownMenu>
                        <DropdownMenuTrigger
                          render={
                            <Button
                              variant="ghost"
                              size="icon-sm"
                              aria-label={`Actions for /${row.slug}`}
                            />
                          }
                        >
                          <MoreHorizontalIcon />
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end" className="min-w-40">
                          <DropdownMenuItem onClick={() => setEditId(row.id)}>
                            <PencilIcon />
                            Edit
                          </DropdownMenuItem>
                          <DropdownMenuItem
                            variant="destructive"
                            onClick={() => setDeleting(row)}
                          >
                            <Trash2Icon />
                            Delete
                          </DropdownMenuItem>
                          <DropdownMenuSeparator />
                          <DropdownMenuItem
                            render={
                              <a href={`/${row.slug}`} target="_blank" rel="noreferrer" />
                            }
                          >
                            <ExternalLinkIcon />
                            Open
                          </DropdownMenuItem>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </TableCell>
                  </TableRow>
                ))}
          </TableBody>
        </Table>
      </div>

      {!loading && rows.length === 0 ? (
        <div className="flex flex-col items-center gap-2 rounded-xl border border-dashed px-6 py-10 text-center">
          <p className="font-medium">
            {query ? `No links match "${query}"` : "Create your first link"}
          </p>
          <p className="text-muted-foreground max-w-sm text-sm">
            {query
              ? "Try a shorter search, or clear it to see every link."
              : canCreate
                ? "Use New link above. It takes a destination and an optional custom slug."
                : "Confirm your email from the banner above, then create your first link."}
          </p>
          {query ? (
            <Button variant="outline" size="sm" onClick={() => setSearch("")}>
              Clear search
            </Button>
          ) : null}
        </div>
      ) : null}

      <EditLinkDialog
        linkId={editId}
        open={editId !== null}
        onOpenChange={(open) => {
          if (!open) setEditId(null)
        }}
      />
      <DeleteLinkDialog
        link={deleting}
        open={deleting !== null}
        onOpenChange={(open) => {
          if (!open) setDeleting(null)
        }}
      />

      {cursor ? (
        <div className={cn("flex justify-center", loading && "opacity-50")}>
          <Button variant="outline" onClick={loadMore} disabled={loadingMore || loading}>
            {loadingMore ? "Loading…" : "Load more"}
          </Button>
        </div>
      ) : null}
    </div>
  )
}