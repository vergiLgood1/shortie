import { goFetch } from "@/lib/api-server"

// Short links live on the web origin, so the link a user shares is the same
// host as the dashboard. Go resolves the slug and writes the click.
export async function GET(
  request: Request,
  ctx: { params: Promise<{ slug: string }> },
) {
  const { slug } = await ctx.params

  // A dynamic segment never contains a slash, but a double-encoded path could
  // still smuggle one in. Reject it here rather than forwarding it upstream.
  if (!slug || slug.includes("/")) {
    return new Response(null, { status: 404, headers: { "cache-control": "no-store" } })
  }

  const headers: Record<string, string> = {}
  for (const name of ["user-agent", "referer", "cf-ipcountry"]) {
    const value = request.headers.get(name)
    if (value) headers[name] = value
  }

  const res = await goFetch(`/${encodeURIComponent(slug)}`, {
    headers,
    redirect: "manual",
  })

  const location = res.headers.get("location")
  if (res.status === 302 && location) {
    return new Response(null, {
      status: 302,
      headers: { location, "cache-control": "no-store" },
    })
  }

  return new Response(null, { status: 404, headers: { "cache-control": "no-store" } })
}