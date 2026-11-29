"use client"

import * as React from "react"
import Link from "next/link"
import {
  ChartAreaIcon,
    CommandIcon,
    FileChartColumnIcon,
    FileIcon,
    FileTextIcon,
    DatabaseIcon,
    LayoutDashboardIcon,
    Link2Icon,
    Settings2Icon,
    CircleHelpIcon,
    SearchIcon,
  } from "lucide-react"

import { NavDocuments } from "@/components/nav-documents"
import { NavMain } from "@/components/nav-main"
import { NavSecondary } from "@/components/nav-secondary"
import { NavUser } from "@/components/nav-user"
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from "@/components/ui/sidebar"
import type { SessionUser } from "@/lib/session"

const navMain = [
  { title: "Dashboard", url: "/dashboard", icon: <LayoutDashboardIcon /> },
  { title: "Links", url: "/dashboard/links", icon: <Link2Icon /> },
  { title: "Analytics", url: "/dashboard/analytics", icon: <ChartAreaIcon /> },
  { title: "Reports", url: "/report", icon: <FileTextIcon /> },
  { title: "Settings", url: "/dashboard/settings", icon: <Settings2Icon /> },
]

const navSecondary = [
  {
    title: "Settings",
    url: "/dashboard/settings",
    icon: <Settings2Icon />,
  },
  {
    title: "Get Help",
    url: "#",
    icon: <CircleHelpIcon />,
  },
  {
    title: "Search",
    icon: <SearchIcon />,
    onSelect: () => window.dispatchEvent(new Event("shortie:open-palette")),
  },
]

// Still the template's placeholders: the user wants to decide their real
// destinations later.
const documents = [
  { name: "Data Library", url: "#", icon: <DatabaseIcon /> },
  { name: "Reports", url: "#", icon: <FileChartColumnIcon /> },
  { name: "Word Assistant", url: "#", icon: <FileIcon /> },
]

export function AppSidebar({
  user,
  ...props
}: React.ComponentProps<typeof Sidebar> & { user: SessionUser }) {
  return (
    <Sidebar collapsible="offcanvas" {...props}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              className="data-[slot=sidebar-menu-button]:p-1.5!"
              render={<Link href="/dashboard" />}
            >
              <CommandIcon className="size-5!" />
              <span className="text-base font-semibold">Shortie</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        <NavMain items={navMain} canCreate={user.email_verified} />
        <NavDocuments items={documents} />
        <NavSecondary items={navSecondary} className="mt-auto" />
      </SidebarContent>
      <SidebarFooter>
        <NavUser user={user} />
      </SidebarFooter>
    </Sidebar>
  )
}