"use client"

import { usePathname } from "next/navigation"

import { CreateLinkDialog } from "@/components/links/create-link-dialog"
import { Separator } from "@/components/ui/separator"
import { SidebarTrigger } from "@/components/ui/sidebar"
import type { SessionUser } from "@/lib/session"

const titles: Record<string, string> = {
  "/dashboard": "Overview",
  "/dashboard/links": "Links",
  "/dashboard/analytics": "Analytics",
  "/dashboard/settings": "Settings",
}

export function SiteHeader({ user }: { user: SessionUser }) {
  const pathname = usePathname()
  const title = titles[pathname] ?? "Shortie"
  const showCreate = pathname === "/dashboard" || pathname === "/dashboard/links"

  return (
    <header className="flex h-(--header-height) shrink-0 items-center gap-2 border-b transition-[width,height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-(--header-height)">
      <div className="flex w-full items-center gap-1 px-4 lg:gap-2 lg:px-6">
        <SidebarTrigger className="-ml-1" />
        <Separator orientation="vertical" className="mx-2 h-4 data-vertical:self-auto" />
        <h1 className="text-base font-medium">{title}</h1>
        {showCreate ? (
          <div className="ml-auto">
            <CreateLinkDialog disabled={!user.email_verified} />
          </div>
        ) : null}
      </div>
    </header>
  )
}