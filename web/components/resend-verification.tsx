"use client"

import { useState } from "react"

import { Button } from "@/components/ui/button"
import { readError } from "@/lib/errors"

type State = "idle" | "sending" | "sent" | "error"

// Used by the dashboard banner and by the account card; both send the same
// request and report the same outcome, so there is one implementation.
export function ResendVerificationButton() {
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
    <div className="flex items-center gap-3">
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
  )
}
