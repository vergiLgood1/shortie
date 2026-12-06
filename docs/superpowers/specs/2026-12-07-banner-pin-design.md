# Banner pin and image zoom

Date: 2026-12-07
Status: implemented

Addendum 2026-12-07: `@gsap/react` is now a dependency. Every landing motion
island uses `useGSAP` with a `scope` ref instead of `useEffect` plus manual
`matchMedia().revert()`; behaviour is unchanged. Words are dimmed with
`gsap.set` before the scrub: a staggered `fromTo` only writes its start value as
the playhead reaches each word, which left unreached words at full opacity on
the first pass.

## Intent

Act two (the `pen.png` banner) is the one full-bleed image on the landing page,
but it scrolls past like any other section. This turns it into a held moment:
the card sticks below the header while the image zooms slowly and the sentence
brightens word by word, then it releases into the FAQ.

The user picked approach A (card holds in place) over B (full-bleed takeover).

## Goals

- One held moment on desktop: the card stays put for ~70svh of scroll.
- The image scale moves from `1` to `1.12` across that hold, scrubbed, never
  snapping.
- The existing word reveal now runs for the length of the hold instead of
  starting below the fold.
- The release into the FAQ is clean: no gap, no overlap, no layout jump when the
  pin ends.

## Non-goals

- No full-bleed expansion, no border-radius animation, no overlay change.
- No copy change, no new route, no new dependency.
- No pin or zoom below 1024px.
- No new scroll library (no Lenis), no ScrollTrigger `pin` (CSS sticky only, the
  same decision as Act 1, so anchors are untouched).

## Constraints

- The pin and the zoom are gated by `(min-width: 1024px)` and
  `(prefers-reduced-motion: no-preference)`; both are expressed in CSS
  (`lg:motion-safe:*`) and in `gsap.matchMedia`, so they can never disagree.
- Reduced motion: static card, image at `1`, all words at full opacity, no extra
  scroll height.
- The header is sticky with a 64px bar and 12px inset when scrolled; the pinned
  card must clear it. Stage top padding is 84px.
- The image is decorative (`alt=""`); the zoom adds no information, so nothing
  is lost when it is off.
- The section keeps its 20px radius, side padding, `#2a3b2f` base, and the
  `#1b2820]/64` overlay.

## The design

Desktop, motion allowed:

```
section   margin-top 176px, height 170svh, no top padding
  stage   position sticky, top 0, height 100svh,
          padding 84px 0 24px, flex, items-center
    card  h-full, max-height 912px (radius, overlay, text unchanged)
```

The hold is the difference between the section and the stage: `170svh - 100svh
= 70svh` of scroll (630px on a 900px viewport). The card is `790px` tall at that
viewport instead of today's `912px`, because it now has to fit under the header;
on tall screens it stops at `912px`.

One scrubbed timeline, trigger = section, `start: "top top"`, `end: "bottom
bottom"`, `scrub: 1`:

| target | from | to |
|---|---|---|
| image wrapper | `scale: 1` | `scale: 1.12`, ease none |
| word spans | `opacity: 0.18` (set on every word before the scrub) | `opacity: 1`, ease none, one `0.035` step per word, each word `0.035` long |

The timeline range equals the hold exactly, so the zoom reaches `1.12` at the
moment the card releases and stays there as it scrolls away. Scrolling back up
reverses it.

Below 1024px the section stays as it is today (`pt-16`/`pt-24`, card
`480/680px`) and the words keep their current reveal (`top 78%` → `bottom 45%`).
The image never zooms.

`WordReveal` currently exists only to serve this banner, and the banner now needs
one timeline for both the image and the words. The word markup moves into the new
`BannerScroll` component and `word-reveal.tsx` is deleted; the mobile range is
carried over verbatim.

Reduced motion needs no CSS block: without `motion-safe` the sticky/height
utilities do not apply, and `gsap.matchMedia` returns before creating anything.

## Approaches considered

- **A. Card holds in place** (chosen). One movement (zoom) plus one hold,
  consistent with the page's restraint, and the card's size does not animate, so
  resize and reflow are cheap.
- B. Full-bleed takeover (expand to the viewport, drop the radius, zoom, shrink
  back). More cinematic, but animates layout and radius, which risks jank and
  changes the page height while resizing.
- No pin, zoom only while the card crosses the viewport. Cheaper, but the effect
  would be over before the words finish and would not feel held.

## Files

- new `web/components/landing/scroll/banner-scroll.tsx`
- edit `web/app/page.tsx` (render `BannerScroll`, drop the inline banner and the
  `WordReveal` import)
- delete `web/components/landing/scroll/word-reveal.tsx`
- edit `web/DESIGN.md` (one line: act two holds on desktop)
- no CSS change, no new asset

## Left to the builder

Whether the zoom uses the image element or the fill wrapper; the exact stage
padding; whether to call `ScrollTrigger.refresh()` after `document.fonts.ready`
(the banner uses the default font metrics, so this is likely unnecessary).