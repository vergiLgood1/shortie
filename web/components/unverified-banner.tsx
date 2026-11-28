"use client"

import { useState } from "react"
import { MailWarningIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import { readError } from "@/lib/errors"

type State = "idle" | "sending" | "sent" | "error"

export function UnverifiedBanner({ email }: { email: string }) {
  const [state, setState] = useState<State>("idle")
  const [message, setMessage] = useState("")

  async function resend() {
    setState("sending")
    setMessage("")

    const res = await fetch("/api/auth/verify/resend", { method: "POST" })

    if (res.status === 204) {
      setState("sent")
      setMessage("Sent. Check your inbox.")
      return
    }

    setState("error")
    setMessage((await readError(res)).error.message)
  }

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
        <div className="flex items-center gap-3 pl-6 sm:pl-0">
          {message ? (
            <p
              role={state === "error" ? "alert" : "status"}
              className={
                state === "error" ? "text-destructive text-xs" : "text-muted-foreground text-xs"
              }
            >
              {message}
            </p>
          ) : null}
          <Button
            variant="outline"
            size="sm"
            onClick={resend}
            disabled={state === "sending" || state === "sent"}
          >
            {state === "sending" ? "Sending…" : state === "sent" ? "Sent" : "Resend email"}
          </Button>
        </div>
      </div>
    </div>
  )
}