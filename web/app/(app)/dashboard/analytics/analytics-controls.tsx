"use client"

import { Link2, Loader2 } from "lucide-react"
import { useRouter } from "next/navigation"
import { useTransition } from "react"

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import type { Link } from "@/lib/api-client"
import type { OverviewRange } from "@/lib/api-server"
import { rangeLabel } from "@/lib/ranges"
import { cn } from "@/lib/utils"

export function AnalyticsControls({
  links,
  selectedId,
  range,
}: {
  links: Link[]
  selectedId: number
  range: OverviewRange
}) {
  const router = useRouter()
  const [isPending, startTransition] = useTransition()
  const selected = links.find((link) => link.id === selectedId)

  // Both controls navigate with the resolved link, so changing the range never
  // re-picks a different link for the new window behind the user's back.
  function go(nextLink: number, nextRange: OverviewRange) {
    startTransition(() => {
      router.push(
        `/dashboard/analytics?link=${nextLink}&range=${nextRange}`,
        { scroll: false },
      )
    })
  }

  function selectRange(next: string | null) {
    if (next && next !== range) go(selectedId, next as OverviewRange)
  }

  function selectLink(next: string | null) {
    if (!next) return
    const id = Number(next)
    if (Number.isInteger(id) && id !== selectedId) go(id, range)
  }

  return (
    <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
      <Select
        value={String(selectedId)}
        onValueChange={selectLink}
        disabled={links.length === 0}
      >
        <SelectTrigger
          className="w-full sm:w-80"
          aria-label="Select a link"
        >
          <div className="flex min-w-0 flex-1 items-center gap-2">
            {isPending ? (
              <Loader2 className="size-3.5 shrink-0 animate-spin text-muted-foreground" />
            ) : (
              <Link2 className="size-3.5 shrink-0 text-muted-foreground" />
            )}

            <SelectValue>
              {links.length === 0 ? (
                <span className="text-muted-foreground">No links available</span>
              ) : selected ? (
                <span className="flex min-w-0 items-center gap-1.5">
                  <span
                    className={cn(
                      "truncate font-medium",
                      selected.disabled && "text-muted-foreground",
                    )}
                  >
                    {selected.title || `/${selected.slug}`}
                  </span>
                  {selected.title && (
                    <span className="truncate font-mono text-xs text-muted-foreground">
                      /{selected.slug}
                    </span>
                  )}
                  {selected.disabled && (
                    <span className="shrink-0 rounded-full bg-muted px-1.5 py-0.5 text-[10px] font-medium leading-none text-muted-foreground">
                      Disabled
                    </span>
                  )}
                </span>
              ) : (
                <span className="text-muted-foreground">Link #{selectedId}</span>
              )}
            </SelectValue>
          </div>
        </SelectTrigger>

        <SelectContent className="max-w-[calc(100vw-2rem)] rounded-xl sm:w-80">
          {links.map((link) => (
            <SelectItem
              key={link.id}
              value={String(link.id)}
              className="rounded-lg py-2"
            >
              <div className="flex w-full min-w-0 items-center justify-between gap-3">
                <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span
                    className={cn(
                      "truncate text-sm font-medium leading-tight",
                      link.disabled && "text-muted-foreground",
                    )}
                  >
                    {link.title || `/${link.slug}`}
                  </span>
                  {link.title && (
                    <span className="truncate font-mono text-xs text-muted-foreground">
                      /{link.slug}
                    </span>
                  )}
                </div>

                {link.disabled && (
                  <span className="shrink-0 rounded-full border border-border/60 bg-muted/60 px-2 py-0.5 text-[10px] font-medium text-muted-foreground">
                    Disabled
                  </span>
                )}
              </div>
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      <ToggleGroup
        multiple={false}
        value={[range]}
        onValueChange={(value) => selectRange(value[0] ?? null)}
        variant="outline"
        aria-label="Select a range"
        className="hidden *:data-[slot=toggle-group-item]:px-3! sm:flex"
      >
        <ToggleGroupItem value="7d">7d</ToggleGroupItem>
        <ToggleGroupItem value="30d">30d</ToggleGroupItem>
        <ToggleGroupItem value="90d">90d</ToggleGroupItem>
      </ToggleGroup>

      <Select value={range} onValueChange={selectRange}>
        <SelectTrigger
          className="w-full sm:hidden"
          size="sm"
          aria-label="Select a range"
        >
          <SelectValue>{rangeLabel[range]}</SelectValue>
        </SelectTrigger>
        <SelectContent className="rounded-xl">
          <SelectItem value="7d" className="rounded-lg">
            Last 7 days
          </SelectItem>
          <SelectItem value="30d" className="rounded-lg">
            Last 30 days
          </SelectItem>
          <SelectItem value="90d" className="rounded-lg">
            Last 3 months
          </SelectItem>
        </SelectContent>
      </Select>
    </div>
  )
}