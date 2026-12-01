"use client"

import * as React from "react"
import { useTheme } from "next-themes"
import { toast } from "sonner"

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import {
  DEFAULT_RANGE,
  RANGE_COOKIE,
  isRange,
  rangeLabel,
  type Range,
} from "@/lib/ranges"

const rangeOptions: Range[] = ["7d", "30d", "90d"]
const themeOptions = ["light", "dark", "system"]

// next-themes cannot know the resolved theme during the server render, so the
// selected value is withheld until the first client render.
const subscribe = () => () => {}

export function SettingsForm({ initialRange }: { initialRange: string }) {
  const { theme, setTheme } = useTheme()
  const mounted = React.useSyncExternalStore(
    subscribe,
    () => true,
    () => false,
  )
  const [range, setRange] = React.useState<Range>(
    isRange(initialRange) ? initialRange : DEFAULT_RANGE,
  )

  function selectTheme(next: string | undefined) {
    if (next) setTheme(next)
  }

  function selectRange(next: string | undefined) {
    if (!isRange(next)) return
    const picked = next
    setRange(picked)
    document.cookie = `${RANGE_COOKIE}=${picked}; path=/; max-age=31536000; samesite=lax`
    toast.success("Default range saved")
  }

  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle>Appearance</CardTitle>
          <CardDescription>
            Follows the system setting until you pick one. The D key toggles light and
            dark from anywhere in the dashboard.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <ToggleGroup
            multiple={false}
            value={mounted && theme ? [theme] : []}
            onValueChange={([next]) => selectTheme(next)}
            variant="outline"
            aria-label="Theme"
          >
            {themeOptions.map((option) => (
              <ToggleGroupItem key={option} value={option} className="capitalize">
                {option}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Default range</CardTitle>
          <CardDescription>
            Used by the dashboard, analytics, and link health when the URL has no range.
            Picking a range on the page itself still wins for that visit.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <ToggleGroup
            multiple={false}
            value={[range]}
            onValueChange={([next]) => selectRange(next)}
            variant="outline"
            aria-label="Default range"
          >
            {rangeOptions.map((option) => (
              <ToggleGroupItem key={option} value={option}>
                {rangeLabel[option]}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Keyboard</CardTitle>
          <CardDescription>Shortcuts that work anywhere in the dashboard.</CardDescription>
        </CardHeader>
        <CardContent>
          <dl className="flex flex-col gap-2 text-sm">
            <div className="flex items-center justify-between gap-4">
              <dt className="text-muted-foreground">Toggle light and dark</dt>
              <dd>
                <kbd className="rounded-md border px-1.5 py-0.5 font-mono text-xs">D</kbd>
              </dd>
            </div>
            <div className="flex items-center justify-between gap-4">
              <dt className="text-muted-foreground">Open the search palette</dt>
              <dd>
                <kbd className="rounded-md border px-1.5 py-0.5 font-mono text-xs">
                  ⌘K
                </kbd>{" "}
                <span className="text-muted-foreground text-xs">or Ctrl+K</span>
              </dd>
            </div>
          </dl>
        </CardContent>
      </Card>
    </>
  )
}
