"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import {
  ChartAreaIcon,
  FileTextIcon,
  LayoutDashboardIcon,
  Link2Icon,
  Settings2Icon,
} from "lucide-react"

import {
  Command,
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandSeparator,
} from "@/components/ui/command"
import { ApiClientError, listLinks, type Link } from "@/lib/api-client"

const destinations = [
  { title: "Dashboard", url: "/dashboard", icon: LayoutDashboardIcon },
  { title: "Links", url: "/dashboard/links", icon: Link2Icon },
  { title: "Analytics", url: "/dashboard/analytics", icon: ChartAreaIcon },
  { title: "Reports", url: "/report", icon: FileTextIcon },
  { title: "Settings", url: "/dashboard/settings", icon: Settings2Icon },
]

type Results = { key: string; links: Link[] } | { key: string; error: string }

const DEBOUNCE_MS = 200

export function CommandPalette() {
  const router = useRouter()
  const [open, setOpen] = React.useState(false)
  const [query, setQuery] = React.useState("")
  const [results, setResults] = React.useState<Results | null>(null)

  React.useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (
        event.key?.toLowerCase() === "k" &&
        (event.metaKey || event.ctrlKey)
      ) {
        event.preventDefault()
        setOpen((value) => !value)
      }
    }
    function onOpenRequest() {
      setOpen(true)
    }

    window.addEventListener("keydown", onKeyDown)
    window.addEventListener("shortie:open-palette", onOpenRequest)
    return () => {
      window.removeEventListener("keydown", onKeyDown)
      window.removeEventListener("shortie:open-palette", onOpenRequest)
    }
  }, [])

  // Results are keyed by the query they answer, so a slow response never
  // overwrites a newer search. Typing is debounced; only the callbacks set
  // state, so the effect body stays a plain subscription.
  React.useEffect(() => {
    if (!open) return
    const key = query.trim()
    let cancelled = false

    const timer = setTimeout(() => {
      listLinks({ q: key })
        .then((page) => {
          if (cancelled) return
          setResults({ key, links: page.links })
        })
        .catch((err: unknown) => {
          if (cancelled) return
          setResults({
            key,
            error:
              err instanceof ApiClientError
                ? err.message
                : "Could not search your links.",
          })
        })
    }, DEBOUNCE_MS)

    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [open, query])

  const current = results?.key === query.trim() ? results : null
  const links = current && "links" in current ? current.links : []
  const searchError = current && "error" in current ? current.error : ""
  const searching = query.trim().length > 0

  function choose(path: string) {
    setOpen(false)
    router.push(path)
  }

  return (
    <CommandDialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next)
        if (!next) setQuery("")
      }}
      title="Search Shortie"
      description="Find a link or jump to a page"
    >
      <Command shouldFilter={false}>
        <CommandInput
          placeholder="Search links or pages…"
          value={query}
          onValueChange={setQuery}
        />
        <CommandList>
          <CommandEmpty>
            {searchError ||
              (query.trim() ? "No links found." : "Start typing…")}
          </CommandEmpty>
          {/* Pages never match the search, so they would keep the highlight on
              the first page while the user is looking for a link. They only
              compete for it on an empty query. */}
          {searching ? null : (
            <>
              <CommandGroup heading="Navigation">
                {destinations.map((destination) => {
                  const Icon = destination.icon
                  return (
                    <CommandItem
                      key={destination.url}
                      value={destination.url}
                      onSelect={() => choose(destination.url)}
                    >
                      <Icon />
                      {destination.title}
                    </CommandItem>
                  )
                })}
              </CommandGroup>
              <CommandSeparator />
            </>
          )}
          <CommandGroup heading="Links">
            {links.map((link) => (
              <CommandItem
                key={link.id}
                value={`${link.slug} ${link.title} ${link.destination}`}
                onSelect={() =>
                  choose(`/dashboard/links?q=${encodeURIComponent(link.slug)}`)
                }
              >
                <Link2Icon />
                <span className="truncate font-mono">/{link.slug}</span>
                <span className="truncate text-muted-foreground">
                  {link.title || link.destination}
                </span>
              </CommandItem>
            ))}
          </CommandGroup>
        </CommandList>
      </Command>
    </CommandDialog>
  )
}
