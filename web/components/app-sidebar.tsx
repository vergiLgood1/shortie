"use client"

import {
  ActivityIcon,
  ChartAreaIcon,
  CircleHelpIcon,
  FileExclamationPoint,
  LayoutDashboardIcon,
  Link2Icon,
  QrCodeIcon,
  SearchIcon,
  Settings2Icon,
  ShieldCheckIcon,
  TagIcon,
} from "lucide-react"
import Link from "next/link"
import * as React from "react"

import { NavMain } from "@/components/nav-main"
import { NavSecondary } from "@/components/nav-secondary"
import { NavTools } from "@/components/nav-tools"
import { BrandMark } from "@/components/brand/mark"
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
  { title: "Link health", url: "/dashboard/link-health", icon: <ActivityIcon /> },
  { title: "Safety", url: "/dashboard/safety", icon: <ShieldCheckIcon /> },
]

const navSecondary = [
  {
    title: "Settings",
    url: "/dashboard/settings",
    icon: <Settings2Icon />,
  },
  {
    title: "Get Help",
    url: "/dashboard/get-help",
    icon: <CircleHelpIcon />,
  },
  {
    title: "Report abuse",
    url: "/report",
    icon: <FileExclamationPoint />,
  },
  {
    title: "Search",
    icon: <SearchIcon />,
    onSelect: () => window.dispatchEvent(new Event("shortie:open-palette")),
  },
]

const tools = [
  { name: "QR codes", url: "/dashboard/qr-codes", icon: <QrCodeIcon /> },
  { name: "UTM builder", url: "/dashboard/utm-builder", icon: <TagIcon /> },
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
              <BrandMark className="size-5!" />
              <span className="text-base font-semibold">Shortie</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        <NavMain items={navMain} />
        <NavTools items={tools} />
        <NavSecondary items={navSecondary} className="mt-auto" />
      </SidebarContent>
      <SidebarFooter>
        <NavUser user={user} />
      </SidebarFooter>
    </Sidebar>
  )
}