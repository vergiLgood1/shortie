import Link from "next/link"

import { AuthCard } from "@/components/auth/auth-card"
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
  return (
    <div className="w-full max-w-sm md:max-w-4xl">
      <AuthCard>
        {token ? (
          <VerifyEmailForm token={token} />
        ) : (
          <>
            <div className="flex flex-col items-center gap-2 text-center">
              <h1 className="text-2xl font-semibold tracking-tight">
                This link is incomplete
              </h1>
              <p className="text-sm text-balance text-muted-foreground">
                The confirmation link is missing its token. Open the link from
                the email again.
              </p>
            </div>
            <Button
              variant="outline"
              nativeButton={false}
              render={<Link href="/login" />}
            >
              Sign in
            </Button>
          </>
        )}
      </AuthCard>
    </div>
  )
}
