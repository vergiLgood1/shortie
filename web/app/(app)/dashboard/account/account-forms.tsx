"use client"

import { useRef, useState } from "react"
import { useRouter } from "next/navigation"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { changePassword, deleteAccount, logoutAll } from "@/lib/api-client"

type FieldErrors = {
  current?: string
  next?: string
  confirm?: string
  form?: string
}

export function ChangePasswordForm() {
  const formRef = useRef<HTMLFormElement>(null)
  const [pending, setPending] = useState(false)
  const [errors, setErrors] = useState<FieldErrors>({})

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const current = String(form.get("current") ?? "")
    const next = String(form.get("next") ?? "")
    const confirm = String(form.get("confirm") ?? "")

    const found: FieldErrors = {}
    if (!current) found.current = "Enter your current password."
    if (next.length < 12) found.next = "At least 12 characters."
    else if (next === current) found.next = "Choose a different password."
    if (confirm !== next) found.confirm = "The two passwords do not match."
    if (Object.keys(found).length > 0) {
      setErrors(found)
      return
    }

    setPending(true)
    setErrors({})
    try {
      await changePassword({ currentPassword: current, newPassword: next })
      formRef.current?.reset()
      toast.success("Password changed. Other devices are signed out.")
    } catch (error) {
      setErrors({ form: errorMessage(error) })
    } finally {
      setPending(false)
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Password</CardTitle>
        <CardDescription>
          Changing it signs out every other device. This one stays signed in.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form ref={formRef} onSubmit={onSubmit} className="flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="current">Current password</Label>
            <Input
              id="current"
              name="current"
              type="password"
              autoComplete="current-password"
              aria-invalid={errors.current ? true : undefined}
              aria-describedby={errors.current ? "current-error" : undefined}
            />
            {errors.current ? (
              <p id="current-error" role="alert" className="text-destructive text-xs">
                {errors.current}
              </p>
            ) : null}
          </div>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="next">New password</Label>
            <Input
              id="next"
              name="next"
              type="password"
              autoComplete="new-password"
              aria-invalid={errors.next ? true : undefined}
              aria-describedby={errors.next ? "next-error" : "next-hint"}
            />
            {errors.next ? (
              <p id="next-error" role="alert" className="text-destructive text-xs">
                {errors.next}
              </p>
            ) : (
              <p id="next-hint" className="text-muted-foreground text-xs">
                At least 12 characters, different from the current one.
              </p>
            )}
          </div>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="confirm">Confirm new password</Label>
            <Input
              id="confirm"
              name="confirm"
              type="password"
              autoComplete="new-password"
              aria-invalid={errors.confirm ? true : undefined}
              aria-describedby={errors.confirm ? "confirm-error" : undefined}
            />
            {errors.confirm ? (
              <p id="confirm-error" role="alert" className="text-destructive text-xs">
                {errors.confirm}
              </p>
            ) : null}
          </div>

          {errors.form ? (
            <p role="alert" className="text-destructive text-sm">
              {errors.form}
            </p>
          ) : null}

          <div>
            <Button type="submit" disabled={pending}>
              {pending ? "Changing…" : "Change password"}
            </Button>
          </div>
        </form>
      </CardContent>
    </Card>
  )
}

export function SignOutAllButton() {
  const router = useRouter()
  const [pending, setPending] = useState(false)

  async function signOut() {
    setPending(true)
    try {
      await logoutAll()
      router.replace("/login")
      router.refresh()
    } catch (error) {
      toast.error(errorMessage(error))
      setPending(false)
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Sessions</CardTitle>
        <CardDescription>
          Signing out everywhere ends this session too. You will sign in again.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <Button variant="outline" onClick={signOut} disabled={pending}>
          {pending ? "Signing out…" : "Sign out all devices"}
        </Button>
      </CardContent>
    </Card>
  )
}

export function DeleteAccountDialog({ email }: { email: string }) {
  const router = useRouter()
  const [open, setOpen] = useState(false)
  const [pending, setPending] = useState(false)
  const [typed, setTyped] = useState("")
  const [password, setPassword] = useState("")
  const [error, setError] = useState("")

  const confirmed = typed.trim().toLowerCase() === email.toLowerCase() && password.length > 0

  async function destroy() {
    setPending(true)
    setError("")
    try {
      await deleteAccount(password)
      router.replace("/login?account=deleted")
      router.refresh()
    } catch (caught) {
      setError(errorMessage(caught))
      setPending(false)
    }
  }

  return (
    <>
      <Button variant="destructive" onClick={() => setOpen(true)}>
        Delete account
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete this account?</DialogTitle>
            <DialogDescription>
              Every link and every click is removed with it. This cannot be undone.
            </DialogDescription>
          </DialogHeader>

          <div className="flex flex-col gap-4">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="confirm-email">Type {email} to confirm</Label>
              <Input
                id="confirm-email"
                autoComplete="off"
                value={typed}
                onChange={(event) => setTyped(event.target.value)}
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="delete-password">Password</Label>
              <Input
                id="delete-password"
                type="password"
                autoComplete="current-password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
              />
            </div>
            {error ? (
              <p role="alert" className="text-destructive text-sm">
                {error}
              </p>
            ) : null}
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setOpen(false)} disabled={pending}>
              Cancel
            </Button>
            <Button variant="destructive" onClick={destroy} disabled={!confirmed || pending}>
              {pending ? "Deleting…" : "Delete account"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}

function errorMessage(error: unknown) {
  if (error instanceof Error) return error.message
  return "Something went wrong. Try again."
}
