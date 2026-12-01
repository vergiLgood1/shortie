import type { ApiErrorBody } from "./errors"

export type Link = {
  id: number
  slug: string
  destination: string
  title: string
  click_count: number
  created_at: string
  updated_at: string
  disabled: boolean
}

export type LinksPage = {
  links: Link[]
  next_cursor: string
}

export class ApiClientError extends Error {
  code: string

  constructor(body: ApiErrorBody) {
    super(body.error.message)
    this.name = "ApiClientError"
    this.code = body.error.code
  }
}

async function throwIfNotOk(res: Response): Promise<void> {
  if (res.ok) return

  let body: ApiErrorBody = {
    error: { code: "unknown", message: "Something went wrong. Try again." },
  }
  try {
    body = (await res.json()) as ApiErrorBody
  } catch {
    // Keep the fallback.
  }
  throw new ApiClientError(body)
}

async function toJson<T>(res: Response): Promise<T> {
  await throwIfNotOk(res)
  return (await res.json()) as T
}

export async function listLinks(params: {
  q?: string
  cursor?: string
} = {}): Promise<LinksPage> {
  const search = new URLSearchParams()
  if (params.q) search.set("q", params.q)
  if (params.cursor) search.set("cursor", params.cursor)

  const res = await fetch(`/api/links?${search.toString()}`, {
    headers: { accept: "application/json" },
  })
  return toJson<LinksPage>(res)
}

export async function getLink(id: number): Promise<Link> {
  const res = await fetch(`/api/links/${id}`, { headers: { accept: "application/json" } })
  const body = await toJson<{ link: Link }>(res)
  return body.link
}

export type LinkPatch = {
  destination?: string
  title?: string
  disabled?: boolean
}

export async function updateLink(id: number, patch: LinkPatch): Promise<Link> {
  const res = await fetch(`/api/links/${id}`, {
    method: "PATCH",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(patch),
  })
  const body = await toJson<{ link: Link }>(res)
  return body.link
}

export async function deleteLink(id: number): Promise<void> {
  const res = await fetch(`/api/links/${id}`, { method: "DELETE" })
  await throwIfNotOk(res)
}
export async function changePassword(input: {
  currentPassword: string
  newPassword: string
}): Promise<void> {
  const res = await fetch("/api/auth/password", {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({
      current_password: input.currentPassword,
      new_password: input.newPassword,
    }),
  })
  await throwIfNotOk(res)
}

export async function logoutAll(): Promise<void> {
  const res = await fetch("/api/auth/logout-all", { method: "POST" })
  await throwIfNotOk(res)
}

export async function deleteAccount(password: string): Promise<void> {
  const res = await fetch("/api/auth/account", {
    method: "DELETE",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ password }),
  })
  await throwIfNotOk(res)
}
