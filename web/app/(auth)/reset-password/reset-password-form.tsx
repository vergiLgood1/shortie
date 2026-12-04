"use client"

import { useState } from "react"
import Link from "next/link"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { readError } from "@/lib/errors"

export function ResetPasswordForm({ token }: { token: string }) {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")
  const [done, setDone] = useState(false)

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    setPending(true)
    setError("")

    const res = await fetch("/api/auth/password/reset/confirm", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({
        token,
        password: String(form.get("password") ?? ""),
      }),
    })

    if (!res.ok) {
      setError((await readError(res)).error.message)
      setPending(false)
      return
    }

    setDone(true)
    setPending(false)
  }

  if (done) {
    return (
      <div className="flex flex-col gap-3">
        <p className="text-sm" role="status">
          Password changed. Every old session was signed out.
        </p>
        <Button nativeButton={false} render={<Link href="/login" />}>
          Sign in
        </Button>
      </div>
    )
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-4">
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="password">New password</Label>
        <Input
          id="password"
          name="password"
          type="password"
          required
          minLength={12}
          maxLength={256}
          autoComplete="new-password"
          aria-describedby="password-hint"
        />
        <p id="password-hint" className="text-xs text-muted-foreground">
          At least 12 characters.
        </p>
      </div>

      {error ? (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      ) : null}

      <Button type="submit" disabled={pending}>
        {pending ? "Saving…" : "Set new password"}
      </Button>
      <p className="text-center text-xs text-muted-foreground">
        Link already used or expired?{" "}
        <Link
          href="/forgot-password"
          className="text-foreground underline underline-offset-4"
        >
          Request a new one
        </Link>
        .
      </p>
    </form>
  )
}
