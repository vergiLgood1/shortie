# FAQ motion

Date: 2026-12-07
Status: implemented, superseded in part

> Superseded in part by `2026-12-07-faq-pin-design.md`: the FAQ is now a pinned
> set-piece, not only a one-shot entrance. The entrance, the stacked answers and
> the reduced-motion rules carry over.

## Intent

The FAQ is the last thing before the footer and today it is completely static:
the heading appears with the page, the six questions are already there, and
clicking one swaps the answer with a snap. It reads as unfinished next to the
hero handoff, the banner hold, and the footer parallax.

The user picked option B: a one-shot entrance plus a short answer swap. The
banner stays the page's only pinned, scroll-scrubbed moment; the FAQ closes the
page quietly.

## Goals

- The block arrives once, when it enters the viewport: heading, subtitle, then
  the six questions in a short stagger.
- Selecting a desktop question fades its answer in with a small rise instead of
  snapping.
- The mobile accordion opens and closes with a height transition instead of
  mounting instantly.
- Reduced motion shows the finished, static FAQ with instant swaps.

## Non-goals

- No pinning, no scrubbing, no fourth scroll set-piece.
- No copy change, no new route, no new dependency.
- No numbering, rules, or progress line beside the list.
- No change to the answer copy, the `#how` link, or the accordion semantics.

## Approaches considered

- **A. Entrance only.** Cheapest, but the answer swap still snaps, so the block
  still feels half-finished.
- **B. Entrance + swap (chosen).** One reveal plus state feedback; matches
  `DESIGN.md` (motion is state feedback outside the three landed set-pieces).
- **C. Scrub the question list.** Duplicates the banner's trick, fights the
  reader, and conflicts with click-to-open. Rejected.

## Behaviour

### Entrance (both breakpoints, once)

Trigger: the `#faq` block, `start: "top 75%"`, `once: true`.

| order | element | from | to |
|---|---|---|---|
| 1 | heading | `opacity 0`, `y 20` | `opacity 1`, `y 0`, `REVEAL.duration`, `REVEAL.ease` |
| 2 | subtitle | same, offset `0.08` | same |
| 3 | six questions | same, `stagger: REVEAL.stagger`, offset `0.16` | same |
| 4 | answer panel (desktop) | `opacity 0`, `y 12` | `opacity 1`, `y 0`, offset `0.35` |

`REVEAL` is the existing token in `lib/motion.ts` (0.6s, `power2.out`, 0.06
stagger, 24px). One `useGSAP` scoped to the FAQ root wraps a
`gsap.matchMedia` whose `reduce` branch returns before anything is created.

### Answer swap (desktop)

`active` changes → the right-hand panel plays
`fromTo({ opacity: 0, y: 8 }, { opacity: 1, y: 0, duration: 0.15, ease: "power2.out" })`.
The question's colour still changes instantly through the existing
`transition-colors`; the swap tween skips its first run so it does not double up
with the entrance.

Only opacity and transform animate, so the panel's height change never animates
and the page does not jump.

### Accordion (mobile)

The closed answer stays mounted inside a `grid` wrapper:

```
grid grid-rows-[0fr] transition-[grid-template-rows,opacity] duration-150
```

Open state swaps in `grid-rows-[1fr]` and `opacity-100`; the inner element gets
`min-h-0 overflow-hidden`. Closed content is `inert` and `aria-hidden` so its
`#how` link cannot be focused or announced. Transitions are `motion-safe:` only.

### Reduced motion

The entrance is registered under `(prefers-reduced-motion: no-preference)`, so
`gsap.matchMedia` reverts it when the user asks for less motion; the accordion's
CSS transition is gated behind `motion-safe`. Nothing is hidden without JS.

## Files

- `web/components/landing/faq.tsx`: entrance timeline, swap tween, accordion
  wrapper, heading + subtitle move here so one scope owns the whole block.
- `web/app/page.tsx`: drop the two heading elements from the `#faq` section.
- `web/DESIGN.md`: one sentence in the landing exception — one-shot entrance
  reveals are allowed; they are not scroll-scrubbed set-pieces.

## Verification

- Desktop 1280×900: fresh load, scroll to FAQ — heading, subtitle, six questions
  and panel arrive in order once; scrolling away and back does not replay.
- Click question 4: panel fades in, no height jump in the left column, question
  colours swap instantly.
- Mobile 390×844: accordion opens/closes smoothly, closed answers are not
  focusable, only one answer open at a time.
- Reduced motion: everything visible immediately, answer swap instant.
- `bun run typecheck && bun run lint && bun run build`.