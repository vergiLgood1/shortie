# Dial gauge for the landing sample card

Date: 2026-12-06
Status: implemented

## Intent

The sample card's dial is 30 hairlines (2.5px at a 380 viewBox). At the size it
renders it reads as noise, not as an instrument. This replaces the hairlines
with a thick segmented ring — the structure of the reference gauge the user
picked — while keeping the data honest.

## What the reference gives us, and what it does not

The reference (`score.vestris.ai`) is a **risk score** gauge: a thick donut band
whose colour runs red → amber → green to mean bad → good, with `OF 100` as a
ceiling. We have clicks per day. There is no score, no good/bad axis, and no
natural maximum. Copying the gradient would encode nothing and would break the
one-accent rule in `DESIGN.md`.

What transfers is the shape: a thick band split into segments, a large number in
the hole, one short caption.

## Goals

- The dial carries weight at its rendered size (300px mobile, 380px desktop).
- Every mark means something: 30 segments, one per day, opacity read from that
  day's clicks.
- The empty state reads as an instrument that has not started counting, not as a
  broken ring.
- The centre still counts to 1,059 during the hero handoff.
- No new dependency, no new route, no layout change outside the SVG.

## Non-goals

- No red/amber/green ramp, no score bands, no `of 100` ceiling.
- No needle, no ticks, no glow, no second accent.
- No per-day hover tooltip (the card is a sample, not a chart).
- No change to `LINK_FORM`, the card chrome, or the surrounding copy except the
  one micro-line named below.

## Constraints

- One accent: fills use `stroke-primary` with an opacity ramp; the track uses
  `#2b2927` at low alpha. No second hue.
- Hydration: every coordinate is rounded to 2dp before render, same helper and
  rule as today (`click-dial.tsx`).
- Reduced motion: the finished ring, the final number, no timeline. The ring is
  server-rendered at full value, so this is the default state.
- The `[data-dial-line]` hook stays on each fill segment and `[data-dial-total]`
  stays on the number, so Act 1 still drives the reveal.
- `tabular-nums` stays on the number.

## The design

Geometry, in the existing `viewBox="0 0 380 380"`, centre 190:

| quantity | value |
|---|---|
| segment pitch | 12° (30 days) |
| gap between segments | 0.9° (≈2.1px at the band radius) |
| drawn arc per segment | 11.1° |
| outer radius (constant) | 164 |
| band thickness (constant) | 22px |
| band centre radius | 153 |
| track | the same 30 arcs, `#2b2927` at 12% |
| start angle | −90° (top), clockwise |

Each day is one arc drawn as a `<path>` with `stroke-linecap: butt`. The band is
one constant thickness, so the ring is even all the way round; the value lives
in `stroke-opacity` alone. Each segment carries a faint copy of itself as a
track, so the empty state is the full instrument ring, not a lone circle.

The hero timeline fades segments in (`opacity: 0 → 1` per segment, staggered)
instead of stroking them on. The old dash-draw left a sub-pixel sliver on every
segment at offset zero — the raw "crumbs" that made the empty ring look broken.

Fill opacity tracks the value: `0.45 + (clicks / 52) * 0.55`, so the busiest day
is solid olive and the quietest is a lighter olive. One redundant channel would
be thicker *and* darker, but a variable thickness breaks the symmetry of the
ring, so opacity carries the value on its own.

The segmented track is what makes the empty state look like an instrument rather
than a blank card: at scroll 0 the ring is a full, even, faint band behind the
`0`.

Marking the latest day is not needed — the caption already says "30 days" and
the newest day is the last segment drawn. A second colour or a dot would be
decoration.

## Copy

One line added under the existing caption, inside the hole:

```
1,059
CLICKS · 30 DAYS
busiest day 52
```

`52` comes from `Math.max(days)` and is not a new constant. It gives the ring a
scale without inventing a ceiling.

## Accessibility

The `sr-only` paragraph changes to describe the encoding, not just the total:

> 1,059 clicks in the last thirty days, one segment per day. Darker means more
> clicks. The busiest day had 52.

The SVG stays `aria-hidden="true"`.

## Approaches considered

- **A. Thick segmented ring, opacity by value** (chosen). Reads as a gauge, every
  mark is data, keeps the single accent, and reuses the existing timeline.
- B. Continuous arc that fills as you scroll. Reads as "instrument powering up"
  but the arc length would encode scroll progress, not clicks — it would lie.
- C. Radial bar chart (30 tapering wedges). The most literal, but it looks like
  a chart and loses the calm of the gauge.
- D. 30-column bar chart in the card. Honest, but duplicates the dashboard's
  analytics and drops the instrument metaphor.

## Files

- edit `web/components/landing/click-dial.tsx` (segments, track, micro-line,
  `sr-only` text)
- edit `web/components/landing/act-one.tsx` (fade the fills in, drop the
  record-row reveal, type the segments as paths)
- no CSS change, no new asset

## Revision: empty state

After the first pass the empty ring still looked broken: the dash-draw left a
sub-pixel sliver on each segment, and the band's variable thickness made the
ring lopsided. The gauge now draws a full segmented track and fades the fills
in, and every segment has the same 22px thickness. The right-column record rows
no longer animate at all — they were never part of the handoff.

## Left to the builder

Exact path rounding and the `describeArc` helper's shape; whether the gap is
painted as a background-coloured dash or as true arc ends (true arc ends
chosen — no paint assumptions on a card that may sit over an image).