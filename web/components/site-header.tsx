"use client"

import * as React from "react"
import { usePathname } from "next/navigation"
import { MoonIcon, SearchIcon, SunIcon } from "lucide-react"
import { useTheme } from "next-themes"

import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { SidebarTrigger } from "@/components/ui/sidebar"

const titles: Record<string, string> = {
  "/dashboard": "Overview",
  "/dashboard/links": "Links",
  "/dashboard/analytics": "Analytics",
  "/dashboard/link-health": "Link health",
  "/dashboard/safety": "Safety",
  "/dashboard/qr-codes": "QR codes",
  "/dashboard/utm-builder": "UTM builder",
  "/dashboard/settings": "Settings",
  "/dashboard/account": "Account",
  "/dashboard/get-help": "Get Help",
}

// The resolved theme is unknown during the server render, so the icon is chosen
// only after the first client render.
const subscribe = () => () => {}

export function SiteHeader() {
  const pathname = usePathname()
  const title = titles[pathname] ?? "Shortie"
  const { resolvedTheme, setTheme } = useTheme()
  const mounted = React.useSyncExternalStore(
    subscribe,
    () => true,
    () => false,
  )
  const dark = mounted && resolvedTheme === "dark"

  return (
    <header className="flex h-(--header-height) shrink-0 items-center gap-2 border-b transition-[width,height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-(--header-height)">
      <div className="flex w-full items-center gap-1 px-4 lg:gap-2 lg:px-6">
        <SidebarTrigger className="-ml-1" />
        <Separator
          orientation="vertical"
          className="mx-2 h-4 data-vertical:self-auto"
        />
        <h1 className="text-base font-medium">{title}</h1>

        <div className="ml-auto flex items-center gap-1 lg:gap-2">
          <Button
            variant="outline"
            onClick={() => window.dispatchEvent(new Event("shortie:open-palette"))}
            aria-label="Search"
            aria-keyshortcuts="Meta+K Control+K"
          >
            <SearchIcon />
            <span className="hidden md:inline">Search</span>
            <kbd className="text-muted-foreground ml-1 hidden font-mono text-[10px] lg:inline">
              ⌘K
            </kbd>
          </Button>

          <Button
            variant="secondary"
            size="icon"
            onClick={() => setTheme(dark ? "light" : "dark")}
            aria-label={dark ? "Switch to light theme" : "Switch to dark theme"}
          >
            {dark ? <SunIcon /> : <MoonIcon />}
          </Button>
        </div>
      </div>
    </header>
  )
}
