import Link from "next/link"

import { AuthCard } from "@/components/auth/auth-card"

import { ForgotPasswordForm } from "./forgot-password-form"

export default function ForgotPasswordPage() {
  return (
    <div className="w-full max-w-sm md:max-w-4xl">
      <AuthCard>
        <div className="flex flex-col items-center gap-2 text-center">
          <h1 className="text-2xl font-semibold tracking-tight">
            Reset your password
          </h1>
          <p className="text-sm text-balance text-muted-foreground">
            We email you a link. We answer the same way whether or not the
            address has an account.
          </p>
        </div>
        <ForgotPasswordForm />
        <p className="text-center text-sm text-muted-foreground">
          Remembered it?{" "}
          <Link
            href="/login"
            className="text-foreground underline underline-offset-4"
          >
            Sign in
          </Link>
          .
        </p>
      </AuthCard>
    </div>
  )
}
