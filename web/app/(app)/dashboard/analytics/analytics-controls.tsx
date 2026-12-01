"use client"

import { useRouter } from "next/navigation"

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

const rangeLabel: Record<OverviewRange, string> = {
  "7d": "Last 7 days",
  "30d": "Last 30 days",
  "90d": "Last 3 months",
}

function linkLabel(link: Link): string {
  const name = link.title || link.slug
  return link.disabled ? `${name} (disabled)` : name
}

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
  const selected = links.find((link) => link.id === selectedId)

  // Both controls navigate with the resolved link, so changing the range never
  // re-picks a different link for the new window behind the user's back.
  function go(nextLink: number, nextRange: OverviewRange) {
    router.push(
      `/dashboard/analytics?link=${nextLink}&range=${nextRange}`,
      { scroll: false },
    )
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
      <Select value={String(selectedId)} onValueChange={selectLink}>
        <SelectTrigger className="w-full sm:w-72" aria-label="Select a link">
          <SelectValue>{selected ? linkLabel(selected) : selectedId}</SelectValue>
        </SelectTrigger>
        <SelectContent className="rounded-xl">
          {links.map((link) => (
            <SelectItem key={link.id} value={String(link.id)} className="rounded-lg">
              {linkLabel(link)}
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
          className="w-40 sm:hidden"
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
