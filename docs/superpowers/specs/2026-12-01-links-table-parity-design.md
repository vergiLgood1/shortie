# Link table parity

## Intent

The dashboard and the Links page render the same record with two different
tables. A link's title, slug, status badge, actions, and empty state look and
behave differently depending on where the user is standing. The Links page
should use the dashboard's table instead of maintaining a second one.

## What was different

| | Dashboard (`components/data-table.tsx`) | Links (`components/links/link-table.tsx`) |
| --- | --- | --- |
| Columns | drag, select, title, slug, status, destination, clicks, created, actions | short link, destination, clicks, status, created, actions |
| Slug | outline badge, copy lives in the menu | monospace button, copies on click |
| Status | outline badge with icon | `secondary` badge, no icon |
| Actions | edit, copy, disable/enable, delete | edit, delete, open |
| Frame | `rounded-lg border`, sticky `bg-muted` header | `rounded-xl ring-1`, plain header |
| Data | all links once, client pagination | server `?q=` search, cursor `Load more` |

## Approach

`components/data-table.tsx` is the one table and is not modified. The Links
page now renders it:

1. `web/components/links/links-table.tsx` (client) holds the search box, keeps
   `?q=` in the URL, and renders `<DataTable links={links} canCreate={...} />`
   below it, keyed by the query so a new search starts at page one.
2. `web/app/(app)/dashboard/links/page.tsx` (server) reads `q`, loads every
   matching link through `getAllLinks`, and renders `LinksTable`. A failed load
   shows the existing retry alert instead of an empty table.
3. `getAllLinks` takes an optional query so search results are complete: the
   API caps a page at 50 and the table paginates on the client, so handing it
   only the first page would hide the rest behind "Page 1 of 1".
4. `components/links/link-table.tsx` is deleted; nothing else imported it.

## Decisions taken

- Search lives on the page, not in the table, because the table has no search
  control and must stay untouched.
- Empty results use `EmptyState`: a search miss offers "Clear search", a user
  with no links gets the create dialog.
- The Links page loses its click-to-copy short-link cell and its "Open" action;
  the shared actions menu (Edit, Copy short link, Disable/Enable, Delete) is
  what both pages now offer.

## Non-goals

- Adding search, tabs, or columns toggling to the dashboard table.
- Changing the dashboard's column set, pagination defaults, or drawer.

## Verification

`bun run typecheck`, `bun run lint`, `bun run build`. In the browser on
`/dashboard/links`: search and clear, create, enable/disable, delete, empty
states, 390px width, and a console free of errors.
