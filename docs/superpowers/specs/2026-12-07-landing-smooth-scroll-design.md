# Smooth scroll on the landing page

Date: 2026-12-07
Status: awaiting approval
Depends on: `2026-12-07-faq-pin-design.md` (the pinned FAQ must keep working)

## Intent

The landing page is the only place with scroll-driven set-pieces — the hero
handoff, the banner hold, the FAQ hold, the footer parallax. Today the wheel
is raw, so those set-pieces move in browser-sized jumps and the pacing changes
with the mouse. Lenis gives the page one smooth scroll so the set-pieces read
at the pace they were designed for.

Scope is the landing page only. The dashboard, auth pages, and settings keep
native scrolling: they are tables and forms where smooth scroll adds risk and
no benefit.

## Goals

- One smooth wheel scroll on `/` at every width. Touch is never smoothed, so a
  phone keeps the browser's own momentum; the instance exists there only for a
  trackpad or a wheel.
- The four set-pieces and every `ScrollTrigger` keep firing on the same
  positions; the pinned FAQ still steps 1 → 6 and releases.
- `#how` and `#faq` links still land on their block.
- Reduced motion gets plain native scrolling, with no Lenis instance at all.

## Non-goals

- No smooth scroll on any other route.
- No scroll snapping, no horizontal scroll, no parallax added.
- No `scrollerProxy`, no GSAP ticker driving Lenis.
- No change to the set-pieces themselves; this only changes how the wheel
  moves the page.

## Anti-goals

- A page that keeps scrolling after the wheel stops.
- A pin that tears or stutters because two systems write the scroll position.
- Touch scrolling that feels delayed on a phone.

## Constraint that decides the design

Lenis keeps the real window scroll: it does not translate a wrapper. GSAP's
`ScrollTrigger` therefore stays bound to `window` with no proxy. The only wire
needed is `lenis.on("scroll", ScrollTrigger.update)`. A proxy or a ticker race
is what breaks sticky pins; neither is used.

## Behaviour

### Where it lives

A new client component, `web/components/landing/smooth-scroll.tsx`, rendered
once inside `app/page.tsx`, wrapping nothing — it starts Lenis in an effect and
renders its children (or `null`) untouched. `app/layout.tsx` is not touched.

### Instance

```ts
const lenis = new Lenis({ autoRaf: true, smoothWheel: true })
lenis.on("scroll", ScrollTrigger.update)
ScrollTrigger.refresh()
```

- `autoRaf` runs Lenis' own frame loop, so no `gsap.ticker` hookup.
- The stylesheet `lenis/dist/lenis.css` is imported by the component; it
  carries the `html.lenis` rules Lenis relies on.
- Cleanup: `lenis.destroy()` on unmount.
- A `ScrollTrigger.refresh()` after the instance starts, and once more when
  the display font settles, matching `act-one.tsx`.

### Anchors

Lenis' own `anchors: true` calls `scrollTo` but never cancels the click, so the
browser's instant hash jump wins and the ease is lost. The component therefore
uses a capture-phase `click` listener of its own: for a same-document `a[href^="#"]`
with a matching element it calls `event.preventDefault()` and `lenis.scrollTo`
on that element, and for everything else it does nothing. The listener only
exists while an instance exists, so reduced motion keeps native anchor jumps.

### FAQ question clicks

The pinned FAQ scrolls to a step with `window.scrollTo({ behavior: "smooth" })`.
When Lenis owns the scroll that native animation fights the frame loop, so the
FAQ click path asks `Lenis.get(document.documentElement)` first and calls its
`scrollTo` when an instance is present, falling back to the native call when it
is not (mobile, reduced motion). No shared module is introduced: Lenis keeps a
static instance registry keyed by the scrolled element.

### Reduced motion

The effect returns before constructing Lenis when
`window.matchMedia(REDUCED_MOTION_QUERY).matches` is true, and listens for the
query changing so a mid-session switch tears the instance down. With no
instance, the page scrolls natively and every set-piece is already in its
final state.

### Touch and mobile

Lenis is not given `smoothTouch`; touch scrolling stays native, so the mobile
accordion keeps the browser's own momentum.

## Files

- Create: `web/components/landing/smooth-scroll.tsx`.
- Modify: `web/app/page.tsx`: render it once around the landing content.
- Modify: `web/DESIGN.md`: one sentence in the landing exception naming Lenis
  as the wheel driver for those set-pieces, landing only.

## Verification

- Desktop 1280×900: the wheel moves the page smoothly; the hero handoff, the
  banner hold, the FAQ steps 1 → 6 and release, and the footer parallax all
  still fire in order.
- The FAQ pin does not tear: the stage stays at `top: 0` and the stage height
  stays constant through the whole hold.
- Click the "FAQ" nav link and an `#how` link: both ease and land on the right
  block, with no instant jump first.
- Click a FAQ question: the page eases to that step, the answer changes at once,
  and the scroll arrives without the driver walking the intermediate answers.
- Wheel once and stop: the page stops with the wheel.
- Reduced motion: no `html.lenis` class, native scroll, everything static.
- Mobile 390×844: `html.lenis` is present but touch scrolling feels native (no
  `smoothTouch`); the accordion still works.
- Dashboard (`/dashboard`) at 1280×900: no `html.lenis` class, native scroll.
- `bun run typecheck && bun run lint && bun run build`.
