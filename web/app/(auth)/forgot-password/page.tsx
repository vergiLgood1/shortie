import Link from "next/link"

import { ForgotPasswordForm } from "./forgot-password-form"

export default function ForgotPasswordPage() {
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold tracking-tight">Reset your password</h1>
        <p className="text-muted-foreground text-sm">
          We email you a link. We answer the same way whether or not the address has an
          account.
        </p>
      </div>
      <ForgotPasswordForm />
      <p className="text-muted-foreground text-sm">
        Remembered it?{" "}
        <Link href="/login" className="text-foreground underline underline-offset-4">
          Sign in
        </Link>
        .
      </p>
    </div>
  )
}