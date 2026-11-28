import Link from "next/link"

import { Button } from "@/components/ui/button"

import { VerifyEmailForm } from "./verify-email-form"

export default async function VerifyEmailPage({
  searchParams,
}: {
  searchParams: Promise<{ token?: string }>
}) {
  const { token } = await searchParams

  // The token is single use. Verifying during render would let a mail scanner
  // that prefetches links burn it before the person opens the message, so the
  // click is an explicit action in the browser.
  if (!token) {
    return (
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-1">
          <h1 className="text-2xl font-semibold tracking-tight">This link is incomplete</h1>
          <p className="text-muted-foreground text-sm">
            The confirmation link is missing its token. Open the link from the email again.
          </p>
        </div>
        <Button variant="outline" render={<Link href="/login" />}>
          Sign in
        </Button>
      </div>
    )
  }

  return <VerifyEmailForm token={token} />
}