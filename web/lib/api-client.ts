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

async function toJson<T>(res: Response): Promise<T> {
  if (!res.ok) {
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