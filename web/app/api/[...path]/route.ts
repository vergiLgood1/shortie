import { API_URL, clientIpFrom, isAllowedPath, upstreamHeaders } from "@/lib/upstream"

export const dynamic = "force-dynamic"

type RouteContext = { params: Promise<{ path: string[] }> }

const dropHeaders = new Set([
  "content-encoding",
  "content-length",
  "transfer-encoding",
  "connection",
  "keep-alive",
  // Set-Cookie is copied below from getSetCookie() so multiple cookies keep
  // their own header line instead of being folded into one.
  "set-cookie",
])

async function forward(request: Request, context: RouteContext): Promise<Response> {
  const { path } = await context.params
  const target = "/api/" + path.join("/")

  if (!isAllowedPath(target)) {
    return Response.json(
      { error: { code: "not_found", message: "no such endpoint" } },
      { status: 404 },
    )
  }

  const headers = upstreamHeaders({
    cookie: request.headers.get("cookie"),
    clientIp: clientIpFrom(request),
    country: request.headers.get("cf-ipcountry") ?? request.headers.get("x-vercel-ip-country"),
    origin: request.headers.get("origin"),
    contentType: request.headers.get("content-type"),
    accept: request.headers.get("accept"),
    userAgent: request.headers.get("user-agent"),
    secFetchSite: request.headers.get("sec-fetch-site"),
  })

  const method = request.method
  const body = method === "GET" || method === "HEAD" ? undefined : await request.arrayBuffer()

  const upstream = await fetch(API_URL + target + new URL(request.url).search, {
    method,
    headers,
    body,
    redirect: "manual",
    cache: "no-store",
  })

  const responseHeaders = new Headers()
  upstream.headers.forEach((value, key) => {
    if (!dropHeaders.has(key.toLowerCase())) responseHeaders.set(key, value)
  })
  for (const cookie of upstream.headers.getSetCookie()) {
    responseHeaders.append("set-cookie", cookie)
  }

  return new Response(upstream.body, {
    status: upstream.status,
    statusText: upstream.statusText,
    headers: responseHeaders,
  })
}

export function GET(request: Request, context: RouteContext) {
  return forward(request, context)
}

export function POST(request: Request, context: RouteContext) {
  return forward(request, context)
}

export function PATCH(request: Request, context: RouteContext) {
  return forward(request, context)
}

export function DELETE(request: Request, context: RouteContext) {
  return forward(request, context)
}