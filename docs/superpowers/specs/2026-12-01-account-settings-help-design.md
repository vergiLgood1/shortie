# Account, Settings, and Get Help — design

Date: 2026-12-01
Status: awaiting approval
Supersedes: `/dashboard/settings` placeholder ("Account settings are not built yet")

## Intent

Three sidebar destinations that currently lie or do nothing become real pages:

| Page | Route | Answers |
|---|---|---|
| Account | `/dashboard/account` | Who am I signed in as, and how do I change or remove that account? |
| Settings | `/dashboard/settings` | How do I want the console to look and default? |
| Get Help | `/dashboard/get-help` | Why did this happen, and who do I ask? |

Today the user menu item "Account" points at `/dashboard/settings`, which holds a
placeholder, and "Get Help" is `url: "#"` — a dead link, which `DESIGN.md`
forbids.

## Goals

- A signed-in user can change their password, sign out every device, and delete
  their account without leaving the dashboard.
- A user who is stuck can answer the common questions from the page itself.
- The three pages are honest: every control does something, every link goes
  somewhere, no metric or promise the product cannot keep.

## Non-goals

- Changing the account email. Deferred deliberately: it needs a token table,
  mail to both addresses, double confirmation, and session invalidation, and a
  half-built version is an account-takeover path.
- Contact form, ticket system, or support inbox integration.
- Cross-device preference sync. Settings stay per browser.
- A deletion-notice email. Deleting requires the account password, so a stolen
  session alone cannot trigger it; mail adds a template, a send path, and a
  "deleted but the mail failed" failure mode for a little-used message.
- Two-factor authentication, passkeys, session listing with device names.

## Anti-goals

- A Settings page whose toggles persist nothing.
- A Get Help page that promises response times nobody agreed to.
- A Danger zone that deletes on one click.

## What exists today (constraints)

- `users(id, email, password_hash, email_verified_at, created_at)`;
  `sessions`, `links`, and their dependants all
  `REFERENCES users (id) ON DELETE CASCADE` (`00001_init.sql`).
- `auth.Service` already has `Signup`, `Login`, `Logout`, `UserFromToken`,
  `HashPassword`, `VerifyPassword`, argon2id.
- `httpx.RequireUser` puts an `auth.User` in the context; `httpx.RequireOrigin`
  already wraps the whole router for CSRF.
- `/api/auth/me` and `POST /api/auth/verify/resend` are written as small
  handlers in `internal/server`, not in `internal/auth`, because `httpx`
  imports `auth` and the reverse would cycle. New account handlers follow that
  pattern.
- Rate limiting is `httpx.NewLimiter(n, window)` per route, keyed by hashed IP.
- Every browser call reaches Go through the BFF, which only forwards paths
  listed in `web/lib/upstream.ts:isAllowedPath`. A new endpoint that is not
  added there returns 404 before Go sees it.
- Two queries the design needs already exist in `email_tokens.sql`:
  `UpdatePasswordHash` and `DeleteSessionsForUser`. Reuse them; do not add a
  second copy under `users.sql` or `sessions.sql`, or sqlc refuses the
  duplicate name.
- The dashboard resolves its session through `requireSession()`; the API base
  and web origin are the same host, so `fetch("/api/...")` from a client
  component carries the session cookie.
- Web has no test runner: verification is `typecheck`, `lint`, `build`, and a
  browser pass. Go has `go test -race` against `shortie_test`.
- `DESIGN.md` requires: one accent, 12px controls, 16px cards, 1px ring, no
  shadow, `tabular-nums` on numbers, danger colour for destruction only, and a
  confirmation before a destructive action.

## Decisions

### 1. Two pages, not one (chosen: A)

Account owns identity. Settings owns appearance and defaults. The user menu
links to Account; the sidebar keeps Settings. Alternatives considered: one page
with two tabs (menu and sidebar cannot name different intents) and folding
Settings into Account (drops a sidebar entry users expect).

### 2. Identity actions are built; email change is not (chosen: option 2)

Ship change password, sign out all devices, delete account. Defer email change.
The three shipped actions cover what people open an Account page for; email
change is the most expensive and the most dangerous of the four.

### 3. Settings stores preferences where the reader can see them

| Preference | Storage | Default | Read by |
|---|---|---|---|
| Theme | `localStorage` (`theme`, next-themes) | `system` | `ThemeProvider` on every page |
| Default range | cookie `shortie_range` | `7d` | Dashboard, Analytics, and Link Health when the URL has no `range` |

The default range is a cookie, not `localStorage`, because those pages are
server components: they resolve the fallback during render, and a server render
cannot read `localStorage`. Writing the cookie client-side needs no endpoint and
no migration.

All three range pages read it. A setting called "Default range" that two of
three range pages ignore is worse than no setting. The default stays `7d`,
which is what the pages hardcode today; the setting exists to change it, not to
move it.

`components/chart-area-interactive.tsx:80` currently force-pushes `?range=7d`
when the viewport first reports mobile. That effect is removed: with a saved
default it would silently undo the preference on a phone, and the range it
forces is already the default. The other two pages have no such effect.

Table density is **dropped**. It would need changes inside the 800-line
`components/data-table.tsx`, and shipping the switch without the change would
be a preference that does nothing.

### 4. Get Help is static content, sourced from the code

No CMS, no endpoint, no email sending. Every FAQ answer restates something the
code actually does (listed below), so the page cannot drift without a code
change. FAQ rows use native `<details>`/`<summary>`: accessible, keyboard
operable, no new dependency.

### 5. Password change keeps this device signed in

Changing the password should not log the user out of the tab they are using. It
must kill every other session, because that is the reason to change a password.

## Design

### Navigation

- `app-sidebar.tsx`: `Get Help` → `/dashboard/get-help`.
- `nav-user.tsx`: `Account` → `/dashboard/account`.
- Settings keeps `/dashboard/settings`.

### API

All three require a session and are mounted with `httpx.RequireUser` outside the
limiter (the existing resend-verification comment explains why: an anonymous
caller must not burn a signed-in user's quota). `RequireOrigin` already applies.

#### `POST /api/auth/password`

Body: `{ "current_password": string, "new_password": string }`

- 400 `invalid_input` for an empty current password, or a new password outside
  12–256 characters (same policy as signup).
- 400 `invalid_input` with "the new password must be different" when the two
  match.
- 401 `invalid_password` when the current password fails the argon2id check.
  No rate-limit guard entry is written here; the limiter is the defence.
- 204 on success. Rehashes with a fresh salt, updates `password_hash`, deletes
  every session for the user **except** the one presenting the request.
- 500 `internal` on store failure.

#### `POST /api/auth/logout-all`

- 204 always (idempotent), deletes every session row for the user and clears
  both cookie names.
- The client then sends the user to `/login`.

#### `DELETE /api/auth/account`

Body: `{ "password": string }`

- 401 `invalid_password` when the password fails.
- 400 `invalid_input` when the field is missing.
- 204 on success: deletes the `users` row; links, sessions, and dependent rows
  go with it through `ON DELETE CASCADE`. Both cookies are cleared.
- The client sends the user to `/login?account=deleted`, and the login page
  renders one muted line: "Your account was deleted."

#### Queries (sqlc, regenerate before writing Go)

Reuse from `email_tokens.sql`: `UpdatePasswordHash`, `DeleteSessionsForUser`.

Add to `users.sql`:

```sql
-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;
```

Add to `sessions.sql`:

```sql
-- name: DeleteOtherSessionsForUser :exec
DELETE FROM sessions
WHERE user_id = sqlc.arg(user_id) AND token_hash <> sqlc.arg(keep_hash);
```

Add to `email_tokens.sql`:

```sql
-- name: DeleteUnusedEmailTokensForUser :exec
DELETE FROM email_tokens
WHERE user_id = sqlc.arg(user_id)
  AND kind = sqlc.arg(kind)
  AND used_at IS NULL;
```

No migration: the schema already supports all three actions.

#### Service methods (`internal/auth/service.go`)

```go
func (s *Service) ChangePassword(ctx context.Context, userID int64, currentToken, current, next string) error
func (s *Service) LogoutAll(ctx context.Context, userID int64) error
func (s *Service) DeleteAccount(ctx context.Context, userID int64, password string) error
```

`ChangePassword` loads the user by ID, verifies `current` against
`password_hash`, rejects an identical new password, hashes, updates, then calls
`DeleteOtherSessionsForUser` with the SHA-256 of `currentToken` and
`DeleteUnusedEmailTokensForUser` with kind `reset`.

Killing the other sessions is not enough on its own: a reset link minted before
the change still works afterwards (`email_flow.go` only marks a token used when
it is consumed). Dropping the unused reset tokens closes that door, which is the
reason someone changes a password.
`DeleteAccount` verifies the password before deleting; a missing user row
returns `ErrInvalidPassword` so the response cannot distinguish the two.

New sentinel: `ErrInvalidPassword = errors.New("auth: invalid password")`.

#### Handlers (`internal/server/account.go`)

Small `http.HandlerFunc`s mirroring `me`, each resolving the user and the raw
session cookie from the context and request. Shared helpers:
`sessionToken(r)` and `clearSessionCookies(w, secure)`; `logout` in
`internal/auth/handler.go` is refactored to use the same cookie-clearing code so
the two cannot drift.

Limits: password `5/hour`, logout-all `10/hour`, delete `3/hour`.

`web/lib/upstream.ts` gains the three paths in `literalPaths`, or the browser
gets a 404 before Go is reached.

### Account page (`/dashboard/account`)

Server component: `requireSession()`. Four cards.

```
Account
  email@example.com                         [Verified]
  (unverified) Resend verification  — reuses the banner's fetch logic

Password
  Current password   [........]
  New password       [........]  At least 12 characters.
  Confirm new         [........]
  [Change password]
  Other devices are signed out when the password changes.

Sessions
  This device is signed in. Signing out everywhere ends this session too.
  [Sign out all devices]      (outline)

Danger zone
  Deleting the account removes every link and every click with it. This cannot be undone.
  [Delete account]            (destructive) → dialog
     Type the account email to confirm  [........]
     Password                            [........]
     [Cancel] [Delete account]
```

Client islands: `account-forms.tsx` exporting `ChangePasswordForm`,
`SignOutAllButton`, `DeleteAccountDialog`, plus a small
`ResendVerificationButton` extracted from `unverified-banner.tsx` and reused by
both.

The banner sits in `app/(app)/layout.tsx` and would otherwise show a second
resend control on this same screen. `UnverifiedBanner` gains a `usePathname()`
guard that hides it on `/dashboard/account`, so the card is the authoritative
place for that action while the other pages keep the banner. Errors render under the field (`role="alert"`), success as a toast.
Pending state disables the submit button and changes its label.

Validation mirrors the server: 12-character minimum, confirm must match, both
checked before the request. The confirm field never leaves the browser.

### Settings page (`/dashboard/settings`)

Client component; the page is a thin server wrapper with `metadata`.

```
Appearance            Light | Dark | System          (ToggleGroup, default variant)
                      Uses the same value as the D shortcut and the OS setting.

Default range         7d | 30d | 90d (ToggleGroup)
                      Applied to the Dashboard, Analytics, and Link Health when
                      their URL has no range. Picking a range on the page itself
                      still wins for that visit.

Keyboard              D  Toggle light and dark
                      ⌘K / Ctrl+K  Open the search palette
```

The appearance group reads `useTheme()` and only renders the selected value after
mount (`mounted` guard) to avoid a hydration mismatch. Writing the range sets:

```ts
document.cookie = `shortie_range=${value}; path=/; max-age=31536000; samesite=lax`
```

The three range pages each gain the same two lines: when `range` is absent or
invalid, read `cookieStore.get("shortie_range")` and accept it only if it is one
of `7d`, `30d`, `90d`; otherwise `7d`. Their three private `parseRange` copies
move into `lib/ranges.ts` so the fallback order lives in one place.

### Get Help page (`/dashboard/get-help`)

Server component, three sections, no client JavaScript.

**Start here** — three cards, each one action and a deep link:

| Card | Body | Link |
|---|---|---|
| Create your first link | Verify your email, then paste a destination. | `/dashboard` |
| Read a report | Range, human vs bot clicks, and the three breakdowns. | `/dashboard/analytics` |
| Find a broken link | Reported, duplicate, or silent links in one table. | `/dashboard/link-health` |

**Questions** — `<details>` rows, each answer traceable to code:

| Question | Answer rests on |
|---|---|
| Why can't I create a link? | Unverified email returns `403 email_unverified` (`links/handler.go:53`). Resend from Account or the banner. |
| What counts as a human click? | Redirects are recorded per link; user agents classified as bots are counted separately and excluded from the totals (`stats.sql`). |
| Why do the bars not add up to an even range? | The window starts at UTC midnight, so every bucket is a whole day and the series sums to the total. |
| Why is a domain blocked? | The Safety page lists blocked domains and reasons; a blocked domain also blocks its subdomains. Links already created keep working. |
| Can I change a link's slug? | No. Only destination, title, and enabled state can change; the slug is permanent. |
| Why did my link stop working? | It was disabled from the Links page, deleted, or its slug was never created. Disabled links return a 404 to visitors. |
| How many clicks can I see? | One report per link, 7 or 30 days or 3 months, human clicks with bots beside them. |

**Limits** — a two-column definition list read off the code: destination must be
`http`/`https` and at most 2048 characters; slug 3–32 characters of `a-z`, `0-9`,
dash, underscore; title at most 200; password at least 12; 50 links per page;
rate limits of 3 signups, 10 sign-ins, 5 resets, 5 reports, 3 verification
resends per window described.

**Still stuck** — two rows:

- `mailto:support@itsdiyo.my.id` — "Report a problem, ask about an account, or
  suggest a change." No response-time promise.
- `/report` — "Report a link that abuses Shortie." Works without an account.

### Shared additions

- `lib/api-client.ts`: `changePassword`, `logoutAll`, `deleteAccount`, each
  throwing `ApiClientError` like the existing link calls.
- `lib/ranges.ts`: grows `RANGE_COOKIE`, `DEFAULT_RANGE`, `isRange`, and
  `parseRange`, replacing the three private copies on the range pages. The
  Settings page, the three range pages, and `rangeLabel` all import from here.
- `lib/upstream.ts`: the three new paths in `literalPaths`.

### Accessibility and design contract

- Every field has a `Label htmlFor`; errors are `role="alert"` and linked with
  `aria-describedby`; invalid fields set `aria-invalid`.
- Dialogs keep focus inside, close on Escape, and the destructive action is
  never the default-focused button.
- Counts and dates use `tabular-nums`.
- Danger fill only on the delete button; the card around it stays neutral.
- No new accent surfaces: the three pages are cards, fields, and text.

## Testing

**Go — `internal/auth/service_test.go`**

- `ChangePassword`: wrong current → `ErrInvalidPassword`, hash unchanged.
- `ChangePassword`: identical new password → `ErrInvalidInput`.
- `ChangePassword`: shorter than 12 → `ErrInvalidInput`.
- `ChangePassword`: success updates the hash, keeps the presenting session, and
  deletes a second session for the same user.
- `ChangePassword`: an unused reset token issued before the change no longer
  resets the password afterwards; a verify token is untouched.
- `LogoutAll`: removes every session row for the user, leaves another user's
  session alone.
- `DeleteAccount`: wrong password → `ErrInvalidPassword`, user still present.
- `DeleteAccount`: success removes the user and its links.

**Go — `internal/server/account_test.go`**

- No cookie → 401 on all three.
- Password: 204 on success; 401 `invalid_password` on a wrong current password;
  400 `invalid_input` on a short new password; the response body stays empty.
- Logout-all → 204 and the session no longer authenticates.
- Delete → 204, `Set-Cookie` clears both names, `/api/auth/me` with the old
  cookie is 401 afterwards.

**Web** — `bun run typecheck && bun run lint && bun run build`, then a browser
pass at 390px and 1440px:

1. Account shows the demo email as Verified; resend button absent when verified.
2. Wrong current password shows the field error; correct one shows a toast and
   the session stays.
3. Sign out all devices lands on `/login` and back-button does not restore the
   dashboard.
4. Delete account dialog refuses a mistyped email; after deletion `/login`
   shows the deletion line, and the old session is gone.
5. Settings: theme choice survives a reload; the default range changes
   Dashboard, Analytics, and Link Health when their URL has no `range`; a
   `?range=` in any of those URLs still wins; on a 390px viewport the Dashboard
   no longer rewrites the range to `7d`.
6. Get Help: every link resolves; `mailto:` addresses the real inbox; FAQ opens
   with keyboard only.

## Risks

- **Deleting the demo account breaks the seeded demo.** Accepted: the seed is a
  local tool and `shortie seed` recreates it. Tests never delete the demo user.
- **Session invalidation must not miss a cookie name.** Both `shortie_session`
  and `__Host-shortie_session` are cleared, and the shared helper is used by
  logout too.
- **The password change keeps a token that was possibly stolen.** That is the
  existing session model: the token in this browser stays, every other token
  dies. Documented in the card copy.

## Left to the builder

Exact card order and copy beyond the strings above, the `<details>` styling
(hairline separators, 12px label, no chevron animation), and whether the Account
page keeps the four cards on one column at every width (proposal: one column,
`max-w-2xl`, because each card is a single form).
