"use client"

import { MailWarningIcon } from "lucide-react"
import { usePathname } from "next/navigation"

import { ResendVerificationButton } from "@/components/resend-verification"

export function UnverifiedBanner({ email }: { email: string }) {
  const pathname = usePathname()

  // The account page owns this action, so showing the banner there would put
  // the same resend button on screen twice.
  if (pathname === "/dashboard/account") return null

  return (
    <div className="border-b bg-muted/50">
      <div className="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:justify-between lg:px-6">
        <div className="flex items-start gap-2">
          <MailWarningIcon className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
          <p className="text-sm">
            <span className="font-medium">Confirm your email to create links.</span>{" "}
            <span className="text-muted-foreground">We sent a link to {email}.</span>
          </p>
        </div>
        <div className="pl-6 sm:pl-0">
          <ResendVerificationButton />
        </div>
      </div>
    </div>
  )
}
