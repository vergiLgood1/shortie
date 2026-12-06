# Premium scroll for the landing page

Date: 2026-12-06
Status: implemented, superseded in part

> Decision 1 and the "global smooth-scroll hijack" non-goal are withdrawn by
> `2026-12-07-landing-smooth-scroll-design.md`: the landing page now runs Lenis
> for wheel smoothing, with its own reduced-motion path and anchor handling.
> The set-piece work stands.

## Intent

The landing page is completely still. There is no scroll animation anywhere: the
only motion is the 150ms colour/opacity transition on hover. The product is a
utility, and the page's job is to look designed enough that someone trusts it
with a redirect. The want is that the page "feels premium".

Premium here is a feeling, not a feature. It is bought with one moment executed
perfectly and by leaving the rest alone, not by animating every section.

## Goals

- One scroll set-piece that carries the page: the hero handing off into the
  sample-link card (act 1).
- Two more moments, so the page has three acts rather than one: a scrubbed word
  reveal on the banner (act 2), and a slow parallax on the footer image (act 3).
- A short brand preloader.
- The calm mood survives. Every animation either explains the product or reveals
  type; nothing decorates an empty space.
- `prefers-reduced-motion: reduce` gets the finished page with no motion at all.

## Non-goals

- ~~Global smooth-scroll hijack (Lenis).~~ Withdrawn; see the note above.
- WebGL, Three.js, image sequences, video.
- Horizontal scroll chapters.
- New imagery. The one image operation is re-exporting `footer.png` smaller.
- Changes to the dashboard. `DESIGN.md:145` ("motion is limited to state
  feedback") continues to govern product UI.
- Rewriting landing copy.

## Constraints

- `DESIGN.md:145` limits motion to state feedback, and the landing is currently
  exempt only for typography (`DESIGN.md:206`). This spec is the written
  landing-motion exception, and it adds one line to `DESIGN.md` saying so.
  Without that, the next agent will read the landing as a rule violation.
- `next.config.ts` is empty, so `next/image` serves its own WebP derivatives.
  `public/footer.jpg` is the source, and it must stay at the artwork's native
  2385x1420: act 3 renders it full-bleed under `scale-[1.12]`, so a 1920px
  viewport needs ~2150 source pixels and anything smaller is upscaled. Keep it
  above that floor; the file size is build weight, not delivered weight.
- Free-tier hosting. The page must stay server-rendered with small client
  islands; no motion may gate the first paint of the copy or the form.
- Stack: Next 16.4.6, React 19.3.1, Tailwind 4, bun, `next-themes`.
- `.landing` is a fixed cream world in both light and dark mode. Motion must not
  branch on theme.
- `app/[slug]/route.ts` owns every unmatched single-segment path. No new routes.
- `#links`, `#how`, `#faq` are already live anchors in
  `components/landing/site-header.tsx:60-66`, and act 1 changes the scroll
  offsets around `#links`.

## Approaches

**A. One act, the rest still.** Pin the hero and let the handoff carry the whole
page; leave every other section static. Cheapest and the most disciplined.
Rejected as the deliverable: the ask is that the page feel premium, and one
moment in a 6-section page reads as an accident, not as a system.

**B. Three acts plus a preloader (chosen).** Act 1 hero handoff, act 2 banner
word reveal, act 3 footer parallax, wrapped by a 400ms brand preloader. Gives the
page a rhythm from top to bottom while keeping each act short.

**C. No dependency.** IntersectionObserver reveals plus scroll-driven CSS. Nearly
zero cost, but no pin and no reliable scrub, so the centrepiece of B cannot be
built. Kept, not as the deliverable but as the shape the reduced-motion fallback
takes.

## Decisions

1. ~~**GSAP + ScrollTrigger. No Lenis.**~~ **Superseded:** Lenis is now the
   wheel driver on the landing page (`2026-12-07-landing-smooth-scroll-design.md`);
   it keeps the real window scroll, so the set-pieces needed no rewrite. The
   rest of the decision stands: `scrub: 1` still smooths the scrubbed tweens,
   and reduced motion still gets the finished page. The dependency list is no
   longer gsap-only. Cleanup uses
   `gsap.matchMedia()` and its `revert()`; `@gsap/react` is **not** installed, so
   `useGSAP` is off the table.
2. **Three client islands; the page stays a server component.** New files under
   `components/landing/scroll/`, mirroring how `components/landing/link-form.tsx`
   is already an island. Only the parts that animate are client.
3. **Act 1 gets its own component and owns the hero and showcase markup.**
   Pinning needs one component holding both sections and their refs, and
   `app/page.tsx` sheds ~120 lines. New `components/landing/act-one.tsx` (client);
   the `recordRows` array moves with it. Copy stays word-for-word.
4. **The hero is a sticky stage above `lg`, not a ScrollTrigger pin.** The hero
   gets `position: sticky` inside a wrapper that also holds the showcase, so the
   card rises over the hero with native scroll and no pin-spacer is inserted.
   `id="links"` stays on the showcase, so `#links` still lands on the card. The
   scrubbed timeline is triggered by the showcase entering, and fades and lifts
   the hero's badge, headline, subtitle, and form while the clone flies. Below
   1024px the wrapper is one column: no sticky, the showcase gets a one-time
   reveal, and the dial still draws and counts once. Sticky was chosen over a pin
   because a pin-spacer would move `#links` under the hero and break the anchor.
5. **The slug flight uses a synthetic clone, and `LinkForm` is untouched.** The
   hero form is an empty input, so there is no `/spring-sale` node to move. The
   island renders its own clone, positioned over the form's input as the scrub
   starts, and sends it to the card header. The real `/spring-sale` label stays in
   the header; moving it would break the card layout mid-scroll and leave the
   header empty. No client state is added to `LinkForm`.
6. **The dial draws inside act 1, not on its own trigger.** Above `lg` it is part
   of the scrubbed timeline, so it finishes as the card settles. Below `lg` it is
   a one-time tween fired by the same reveal that brings the card in. Either way
   the ticks draw on a stagger and the centre number counts to its total with
   `snap: { total: 1 }`. `components/landing/click-dial.tsx` gains
   `data-dial-line` attributes and stays presentational (no hooks); the island
   drives it.
7. **Act 2 splits the banner paragraph into word spans.** The paragraph has no
   inline links, so the `<p>` keeps its text for screen readers. Words are inline
   spans and the tween changes opacity only: no transform, so line breaking at
   390px is byte-identical to today.
8. **Act 3's parallax is image-only, and `public/footer.png` becomes
   `public/footer.jpg` first.** A 5.4MB source behind a transform is the one place
   on this page that can genuinely jank; a photographic background does not need
   PNG. `sizes="100vw"` and the existing gradient stay. The soft top edge is a
   `mask-image` gradient on the image, not stacked `backdrop-filter`: backdrop
   blur would blur the cream page behind the image, while the mask actually fades
   the image itself.
9. **A preloader that cannot block, rendered in the server HTML.** The overlay is
   part of the server-rendered page, not a client-mounted island, so it covers the
   first paint instead of popping in after hydration. A tiny inline script sets a
   seen flag on `<html>` from `sessionStorage` before paint, and CSS keeps the
   overlay hidden when that flag is present or when reduced motion is on;
   otherwise a 400ms CSS animation plays it out and ends on `visibility: hidden`.
   There is no JS teardown, so no hydration mismatch and no flash. The content
   underneath is never gated on JS.
10. **`prefers-reduced-motion: reduce` renders every island in its final state and
    registers no timeline.** Implemented once in `lib/motion.ts` and read through
    `gsap.matchMedia()`, which also reacts if the setting changes while the page
    is open.
11. **No `will-change` is left behind.** Set before an animation, cleared when it
    completes.

## Motion spec

One system, not five. Values are starting points the builder may tune.

| | |
|---|---|
| Reveal ease | `power2.out` |
| Reveal | 600ms, `translateY(24px)` → 0, opacity 0 → 1 |
| Reveal stagger | 60ms |
| Reveal trigger | `start: "top 80%"`, `once: true` |
| Scrubbed tweens | ease `none`, `scrub: 1` |
| Sticky stage | `>= 1024px` only |
| Cap | 700ms for state, 400ms for the preloader |

## Files

- new `components/landing/act-one.tsx` (client: hero + showcase + act 1)
- new `components/landing/landing-styles.ts` (the `focus`, `primaryCta`,
  `quietCta` class strings, shared by `page.tsx` and `act-one.tsx`)
- new `components/landing/scroll/word-reveal.tsx` (client: act 2)
- new `components/landing/scroll/footer-parallax.tsx` (client: act 3)
- new `components/landing/scroll/preloader.tsx` (server-rendered markup + inline
  script, per decision 9)
- new `lib/motion.ts` (reduced-motion and desktop queries, shared eases/durations)
- edit `app/page.tsx` (delegate to act-one, wrap acts 2 and 3, mount preloader)
- edit `components/landing/click-dial.tsx` (`data-dial-line` hooks)
- edit `app/globals.css` (preloader curtain, footer image mask)
- edit `web/DESIGN.md` (landing-motion exception, one paragraph)
- edit `web/package.json`, `web/bun.lock` (`gsap`)
- re-export `web/public/footer.png` → `web/public/footer.jpg`
- the plan itself, written after this is approved

## Risks

- **Anchors share the scroll axis with the pin.** `#links`, `#how`, `#faq` and the
  header's links to them must still land on target once the pin spacer exists.
- **Pin plus a mobile address bar that grows and shrinks causes jumps.** Avoided by
  not pinning below `lg`.
- **ScrollTrigger measures layout, so late images and fonts shift its numbers.**
  Needs `ScrollTrigger.refresh()` once fonts and images settle.
- **React double-mounts in development**, so every context must be killed on
  cleanup. `gsap.context()` scoped to a ref, reverted in the effect's return,
  is the tool; `useGSAP` is not available without `@gsap/react`.
- **This is the first motion in the repo.** There is no existing reduced-motion
  handling to copy, so `lib/motion.ts` is new ground.
- **The footer source is 5.4MB**, which slows the build and the image optimiser
  until it is re-exported.

## Left to the builder

- The pin distance, the stagger values, and the clone's flight path.
- The footer re-export command, target width, and format.
- Whether act 2 pins or is scrub-only.
- Whether the preloader shows the wordmark or the mark alone.

## Testing

- `prefers-reduced-motion: reduce`: every act shows its final state, no timeline
  registered, preloader skipped.
- 390×844: no pin, reveals still fire, nothing overflows.
- `#links`, `#how`, `#faq` land correctly after the pin is added.
- Keyboard: space, end, and page-down behave normally.
- Measure the added JS gzip, and confirm the landing copy is still in the
  server-rendered HTML.
- `bun run typecheck`, `bun run lint`, `bun run build` exit 0.
