import { z } from "zod"

const DASHBOARD = "/dashboard"

// After login the app may send the user back to ?next=. Only a relative path
// inside this app is accepted; everything else becomes the dashboard. Without
// this check `?next=https://evil.test` is an open redirect.
const relativePath = z
  .string()
  .startsWith("/")
  .refine((value) => !value.startsWith("//"))
  .refine((value) => !value.includes("\\"))

export function safeNextPath(raw: string | null | undefined): string {
  if (!raw) return DASHBOARD
  const parsed = relativePath.safeParse(raw)
  return parsed.success ? parsed.data : DASHBOARD
}