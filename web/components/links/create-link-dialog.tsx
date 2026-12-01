"use client"

import { useRef, useState } from "react"
import { useRouter } from "next/navigation"
import { CirclePlusIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { readError } from "@/lib/errors"

type FieldErrors = {
  destination?: string
  slug?: string
  title?: string
  form?: string
}

export function CreateLinkDialog({
  disabled,
  label = "New link",
  initialDestination,
  disabledHint = "Confirm your email first",
}: {
  disabled: boolean
  label?: string
  initialDestination?: string
  disabledHint?: string
}) {
  const router = useRouter()
  const formRef = useRef<HTMLFormElement>(null)
  const [open, setOpen] = useState(false)
  const [pending, setPending] = useState(false)
  const [errors, setErrors] = useState<FieldErrors>({})

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    setPending(true)
    setErrors({})

    const res = await fetch("/api/links", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({
        destination: String(form.get("destination") ?? ""),
        slug: String(form.get("slug") ?? ""),
        title: String(form.get("title") ?? ""),
      }),
    })

    if (!res.ok) {
      const { error } = await readError(res)
      switch (error.code) {
        case "invalid_destination":
          setErrors({ destination: error.message })
          break
        case "invalid_slug":
        case "reserved_slug":
        case "slug_taken":
          setErrors({ slug: error.message })
          break
        case "title_too_long":
          setErrors({ title: error.message })
          break
        default:
          setErrors({ form: error.message })
      }
      setPending(false)
      return
    }

    formRef.current?.reset()
    setPending(false)
    setOpen(false)
    router.refresh()
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        // The trigger stays focusable so its hint is reachable; refuse the open
        // instead of disabling the button outright.
        if (disabled && next) return
        setOpen(next)
        if (!next) setErrors({})
      }}
    >
      <DialogTrigger
        render={
          <Button
            size="default"
            aria-disabled={disabled || undefined}
            title={disabled ? disabledHint : undefined}
            className={disabled ? "opacity-50" : undefined}
            onClick={(event) => {
              if (disabled) {
                event.preventDefault()
                event.stopPropagation()
              }
            }}
          />
        }
      >
        <CirclePlusIcon />
        {label}
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Create a link</DialogTitle>
          <DialogDescription>
            The destination must be a public http or https address.
          </DialogDescription>
        </DialogHeader>

        <form ref={formRef} id="create-link" onSubmit={onSubmit} className="flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="destination">Destination</Label>
            <Input
              id="destination"
              name="destination"
              type="url"
              required
              maxLength={2048}
              placeholder="https://"
              defaultValue={initialDestination}
              aria-invalid={errors.destination ? true : undefined}
            />
            {errors.destination ? (
              <p role="alert" className="text-destructive text-xs">
                {errors.destination}
              </p>
            ) : null}
          </div>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="slug">Custom slug (optional)</Label>
            <Input
              id="slug"
              name="slug"
              pattern="[a-z0-9_\-]{3,32}"
              maxLength={32}
              placeholder="launch"
              aria-describedby="slug-hint"
              aria-invalid={errors.slug ? true : undefined}
            />
            <p id="slug-hint" className="text-muted-foreground text-xs">
              3–32 characters: a–z, 0–9, dash, underscore. Leave empty to generate one.
            </p>
            {errors.slug ? (
              <p role="alert" className="text-destructive text-xs">
                {errors.slug}
              </p>
            ) : null}
          </div>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="title">Title (optional)</Label>
            <Input
              id="title"
              name="title"
              maxLength={200}
              placeholder="Launch post"
              aria-invalid={errors.title ? true : undefined}
            />
            {errors.title ? (
              <p role="alert" className="text-destructive text-xs">
                {errors.title}
              </p>
            ) : null}
          </div>

          {errors.form ? (
            <p role="alert" className="text-destructive text-sm">
              {errors.form}
            </p>
          ) : null}
        </form>

        <DialogFooter>
          <Button variant="outline" onClick={() => setOpen(false)} disabled={pending}>
            Cancel
          </Button>
          <Button type="submit" form="create-link" disabled={pending}>
            {pending ? "Creating…" : "Create link"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}