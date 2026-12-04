import Link from "next/link"

import { AuthCard } from "@/components/auth/auth-card"
import { Button } from "@/components/ui/button"

import { ResetPasswordForm } from "./reset-password-form"

export default async function ResetPasswordPage({
  searchParams,
}: {
  searchParams: Promise<{ token?: string }>
}) {
  const { token } = await searchParams

  return (
    <div className="w-full max-w-sm md:max-w-4xl">
      <AuthCard>
        {token ? (
          <>
            <div className="flex flex-col items-center gap-2 text-center">
              <h1 className="text-2xl font-semibold tracking-tight">
                Choose a new password
              </h1>
              <p className="text-sm text-balance text-muted-foreground">
                This link works once. Signing in again will be required on every
                device.
              </p>
            </div>
            <ResetPasswordForm token={token} />
          </>
        ) : (
          <>
            <div className="flex flex-col items-center gap-2 text-center">
              <h1 className="text-2xl font-semibold tracking-tight">
                This link is incomplete
              </h1>
              <p className="text-sm text-balance text-muted-foreground">
                The reset link is missing its token. Open the link from the
                email again, or request a fresh one.
              </p>
            </div>
            <Button
              variant="outline"
              nativeButton={false}
              render={<Link href="/forgot-password" />}
            >
              Request a new link
            </Button>
          </>
        )}
      </AuthCard>
    </div>
  )
}
