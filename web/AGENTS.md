<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

## Design system

Read `DESIGN.md` before any UI change. It is the normative contract for colour, type, spacing, radius, elevation, and component behaviour. Tokens live in `app/globals.css`; `.impeccable/design.json` carries the rendered component snippets.

- One accent only: `--primary` (electric indigo) for the primary action, active nav, and chart series 1.
- Radius ladder: 8px inline nav, 12px controls, 16px cards, pill for badges.
- Flat by default: cards use a 1px ring, not a drop shadow.
- Use `tabular-nums` on every metric, count, and timestamp.
- Never ship placeholder metrics, fake testimonials, or nav links without a real destination.
- UI copy is English.

## Routing

`app/[slug]/route.ts` owns every unmatched single-segment path, because short
links share the web origin. Every top-level page must therefore be a static
route: a page placed under a new dynamic segment (`app/[something]/page.tsx`)
would be shadowed by the short-link handler. Add pages at a literal path such as
`app/dashboard/...` or `app/(auth)/login/...`.
