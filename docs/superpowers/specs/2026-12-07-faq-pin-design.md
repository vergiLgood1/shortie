# FAQ pin

Date: 2026-12-07
Status: awaiting approval
Supersedes: the "not a scroll-scrubbed set-piece" clause of
`docs/superpowers/specs/2026-12-07-faq-motion-design.md`

## Intent

The FAQ now reveals itself once and crossfades its answers, but the block
still travels past the reader like any other section. The request: hold the
FAQ in place like the banner, and let the scroll walk the six questions in
order; the pin releases when the last question has finished.

This makes the FAQ the page's second pinned moment, so the "banner owns the
only pin" line in `DESIGN.md` and in the earlier spec goes away. The banner
holds one sentence and an image; the FAQ holds a list and swaps its answer.
They are different enough to sit next to each other, and the FAQ is the last
beat before the footer, which is where a held moment reads as an ending.

Chosen shape (A of two, in conversation): keep the two-column layout. The
six questions stay visible and the active one is ink while the rest are
muted; the answer panel changes with the scroll. The list is the map, the
answer is the payload.

## Goals

- The FAQ holds below the header while the scroll advances questions 1 → 6.
- Exactly one question is active at a time; its answer is the only one
  visible, legibly, with no height jump between answers.
- Reaching question 6 ends the hold: the section releases and the footer
  takes over.
- Clicking a question still selects it, by scrolling to that step, so the
  block stays operable with a keyboard and with a mouse.
- Reduced motion and mobile keep a static, fully usable FAQ.

## Non-goals

- No scroll-snap, no autoplay, no timer. (Wheel smoothing arrived later, page-wide, in `2026-12-07-landing-smooth-scroll-design.md`; the FAQ does not own it.)
- No numbering, rules, or progress bar beside the list (already refused).
- No copy change, no new route, no new dependency.
- No horizontal travel, no third set-piece, no change to the banner.
- No pin on mobile or under reduced motion.

## Anti-goals

- The FAQ becoming the longest block on the page. The banner holds 70svh of
  motion inside 170svh; the FAQ must stay in the same order of magnitude.
- Losing the keyboard: if the only way to change the answer becomes the
  scroll position, the block fails the person using Tab.
- A pin that fights the reader: if scrolling fast makes the answer flicker
  through six states, the crossfade must still land on the last one.

## Constraints

- `components/data-table.tsx`, `components/landing/link-form.tsx`,
  `app/[slug]/route.ts` must not be touched.
- Landing stays on the fixed cream world; tokens in `lib/motion.ts` are
  reused (`REVEAL`, `SCRUB`, `DESKTOP_QUERY`, `REDUCED_MOTION_QUERY`).
- Sticky, not ScrollTrigger `pin`: the same reason the hero and banner use
  `position: sticky` — no `pin-spacer` wrapper.
- The desktop answer panel must not animate layout. Only opacity.
- `#faq` must still land on the top of the block.

## Approaches considered

1. **Stepped index driven by scroll progress (chosen).** One ScrollTrigger
   on the tall section reports progress; progress maps to a question index in
   React state. The existing state machine (question colours, visible answer)
   does the rest. The answer crossfade becomes a CSS `transition-opacity`,
   so the desktop swap need not run on the scroll path at all.
2. **One scrubbed timeline per answer.** Six tweens on one scrubbed
   timeline, each fading an answer in and the previous out. More moving
   parts, and a partially scrubbed crossfade leaves two answers half-visible
   while the finger rests between steps. Rejected.
3. **One pair per screen (shape B).** Rejected in conversation: the list
   disappears and the stage reads empty between steps.

## Behaviour

### Desktop, motion allowed (≥1024px)

```
section#faq            (padding only; the page file keeps it)
  Faq root             lg:h-[420svh] relative        ← containing block
    stage              lg:sticky lg:top-0 lg:h-svh lg:flex lg:items-center
      content wrapper    relative, max-w 1201, centered
        heading + subtitle (entrance reveal, once)
        list (6 questions) active = ink, rest muted
        answer stack       six answers in one grid cell, active opacity 1
        tree images        absolute, behind the text, ≥1536px only
```

`position: sticky` travels only inside its containing block, so the height
must land on the element that directly contains the sticky stage. `Faq`
therefore renders its own tall root (`relative`, `lg:h-[420svh]`). No class is
added to `section#faq`.

Amended: the page's `max-w-[1201px]` wrapper moved from `page.tsx` into `Faq`.
The trees must line up with the content column, not with the full-width
section, so the wrapper and the trees now share one coordinate system.

- Travel is `root height − stage height` = `320svh`, so one question per
  `53.3svh` of scroll: the standard resting step for a six-step hold.
- Index: `min(5, floor(progress × 6))`. Question 6 owns the last sixth, so
  reaching it ends the pin on the same beat as the section end — the hold
  releases as the last answer finishes arriving.
- Progress is read from a single `ScrollTrigger` (`start: "top top"`,
  `end: "bottom bottom"`, no scrub) whose `onUpdate` and `onRefresh` set the
  index. A `ScrollTrigger.refresh()` runs on `document.fonts.ready` and once
  on `load`, matching `act-one.tsx`.
- The list does not scroll or move. The heading, list and stage keep their
  current positions; only the answer content and the question colours change.

### Answers without a height jump

All six answers render, stacked in the same grid cell
(`grid`, each child `col-start-1 row-start-1`). The panel is as tall as the
tallest answer, so the stage never reflows while the scroll walks the list.
Only the active child is `opacity: 1`; the others are `opacity: 0`, are
`inert` and `aria-hidden`, and take no pointer events.

The swap is sequential, not a true crossfade: the outgoing answer fades out in
100ms, the incoming one starts after a 100ms delay and fades in over 150ms
(`motion-safe:` throughout). Overlapping them at 50/50 printed both answers on
top of each other for a frame, which measured as two live texts in the same
box; a sequential swap also matches the 150ms product rule.

This replaces the `useGSAP` swap hook from
`2026-12-07-faq-motion-design.md`: the scroll already selects the answer, and
one CSS transition covers every breakpoint. The swap hook is deleted, not
kept beside the new driver.

### Click and keyboard

Each question stays a `<button>`. A click (or Enter/Space) does two things,
in this order: it sets `active` at once, then — only when the pin is live
(desktop, motion allowed) — it scrolls to that step:

```
setActive(index)
if (pinLive) {
  target = rootTop + (index / 6) × travel + 1
  locked = true; lockTarget = target
  window.scrollTo({ top: target, behavior: "smooth" })
  // release when the position arrives (within 4px), or on wheel/touchmove,
  // or after 1200ms as a backstop
}
```

The `locked` flag mutes the progress driver until the programmatic scroll
lands, so a click does not flash the intermediate answers on the way and the
answer never lags behind the button. `scrollend` cannot do this job: Chrome
fires it before a smooth scroll has moved, which let the driver take back over
mid-flight and walk the answers 1 → 2 → 3. Where the pin is off (mobile, reduced
motion) the click only sets `active` and never scrolls.

`aria-expanded` stays on each button; hidden answers stay `inert` so a closed
answer's `#how` link is never focusable. Tab order is unchanged: six
questions, then the visible answer's link.

### Answer ids

The mobile accordion keeps `${base}-answer-${i}`; the desktop stack uses
`${base}-panel-${i}` so no id repeats. Each button's single `aria-controls`
names the mobile answer id, as it does today, because that is the element the
`aria-expanded` state describes. The desktop panels are not referenced by
`aria-controls` (a scroll-driven stack is not an accordion) and get no
`aria-live`, so scrolling the list does not chatter at a screen reader.

### Entrance reveal

Unchanged from the earlier spec: `start: "top 75%"`, `once: true`,
`autoAlpha` from 0 over heading → subtitle → six questions, triggered on the
tall root. The sticky stage's top edge sits at the root's top edge, so root
and stage measure to the same document position; no re-anchor is needed.

### Mobile (<1024px)

No sticky, no ScrollTrigger, no step state. The accordion from the earlier
spec stays exactly as it is: one answer open at a time, closed answers
`inert`, `grid-template-rows` transition under `motion-safe`. Clicking a
question still sets `active`.

### Reduced motion

No sticky, no ScrollTrigger, section height auto. The block renders in its
finished desktop layout: six questions, the active answer visible, instant
swaps. Clicking still changes the answer; nothing is hidden without JS.

### Decorations

The two tree images live on the section today. A 420svh section would strand
them. They now sit inside the stage, in the same centered content wrapper as
the heading and the list, painted behind the text (`-z-10`).

They render from `1536px` up. Below that the content column leaves under
`200px` of gutter per side, so the leaves crossed the question text; hiding
them there is cheaper than shrinking the FAQ. At `1536px` and up the trees
bleed off the viewport edges by design.

Files touched by the amendment: `web/app/page.tsx` loses the inner wrapper
(the section keeps its padding), and `web/components/landing/faq.tsx` owns
the wrapper plus the two images.

## Files

- `web/components/landing/faq.tsx`: tall root, sticky stage, step
  `ScrollTrigger`, stacked answers, click-to-scroll, tree images move in,
  swap hook removed.
- `web/app/page.tsx`: `#faq` section loses the two `<Image>` elements and
  keeps its padding; no height class.
- `web/DESIGN.md`: the landing exception now names four set-pieces; the FAQ
  sentence describes the hold instead of the one-shot entrance only.
- `docs/superpowers/specs/2026-12-07-faq-motion-design.md`: add a superseded
  note pointing here.

## Verification

- Desktop 1280×900, motion allowed: scroll slowly — the block holds, each
  question turns ink in order, its answer crossfades, the list never moves,
  the last answer is on screen when the section releases.
- Fresh load, then scroll through fast, then stop: the answer matches the
  question that is ink.
- Scroll up from the footer: the order reverses, no flicker or blank panel.
- Click question 5 (mouse and keyboard): the page lands on step 5 and the
  answer is question 5's.
- No height jump: measure the stage height at every step; it must be
  constant.
- `#faq` deep link lands on the block top with the heading visible.
- Reduced motion: no sticky, everything visible, click swaps instantly.
- Mobile 390×844: accordion unchanged, no sticky, one open at a time,
  closed answers not focusable, no horizontal overflow.
- `bun run typecheck && bun run lint && bun run build`.
- Later Lenis task: it must keep `window` as the ScrollTrigger scroller and
  sync `ScrollTrigger.update` plus one `refresh()`; the prompt already
  carries that note.

## Without JavaScript

The tall root and the sticky stage are plain CSS under `motion-safe`, the same
way the banner works. With JS off the desktop FAQ is therefore one 420svh
block showing question 1; the other five answers are stacked but inert. That
is not a regression: today's server HTML already hides five answers at `lg`
(the accordion they live in is `lg:hidden`), and the entrance only ever hides
copy that JS restores. So no `data-js` gate is added.

## Left to the builder

- Exact tall-section height if 420svh reads as too long or too short in
  review; keep one step near 53svh.
- Whether the stage clears the 77px header with padding or with a
  `top-[77px]` on the sticky element; the header must not cover the heading.
- The `1px` nudge in the click target and the smooth-scroll easing: native
  for now, Lenis once it lands.
