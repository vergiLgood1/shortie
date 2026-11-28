import Link from "next/link"

import { Button } from "@/components/ui/button"

import { ResetPasswordForm } from "./reset-password-form"

export default async function ResetPasswordPage({
  searchParams,
}: {
  searchParams: Promise<{ token?: string }>
}) {
  const { token } = await searchParams

  if (!token) {
    return (
      <div className="flex flex-col gap-4">
        <h1 className="text-2xl font-semibold tracking-tight">This link is incomplete</h1>
        <p className="text-muted-foreground text-sm">
          The reset link is missing its token. Open the link from the email again, or
          request a fresh one.
        </p>
        <Button variant="outline" render={<Link href="/forgot-password" />}>
          Request a new link
        </Button>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold tracking-tight">Choose a new password</h1>
        <p className="text-muted-foreground text-sm">
          This link works once. Signing in again will be required on every device.
        </p>
      </div>
      <ResetPasswordForm token={token} />
    </div>
  )
}