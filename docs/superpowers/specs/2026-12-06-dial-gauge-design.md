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
- Every mark means something: 30 segments, one per day, thickness and opacity
  both read from that day's clicks.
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
- The `[data-dial-line]` hook stays on each drawn segment and `[data-dial-total]`
  stays on the number, so the existing Act 1 timeline keeps working unchanged.
- `tabular-nums` stays on the number.

## The design

Geometry, in the existing `viewBox="0 0 380 380"`, centre 190:

| quantity | value |
|---|---|
| segment pitch | 12° (30 days) |
| gap between segments | 2.4° |
| drawn arc per segment | 9.6° |
| outer radius (constant) | 164 |
| band thickness | `12 + (clicks / 52) * 14` → 18.5px … 26px |
| band centre radius | `164 - thickness / 2` |
| track | full circle, radius 161, 6px, `#2b2927` at 8% |
| start angle | −90° (top), clockwise |

Each day is one arc drawn as a `<path>` with `stroke-linecap: butt`, so the
existing `strokeDasharray` / `strokeDashoffset` draw animation applies to it
exactly as it applied to the hairlines. Thickness is the `strokeWidth`
attribute, set once — the timeline never animates it, so the ring never
"grows" in a way that would misreport the month.

Fill opacity tracks the same value: `0.45 + (clicks / 52) * 0.55`, so the
busiest day is solid olive and the quietest is a lighter olive. Thickness and
opacity are redundant encodings of one number, which is what keeps it readable
for someone who cannot separate the two olive tones.

The track circle is what makes the empty state look like an instrument rather
than a blank card: at scroll 0 the ring is a faint 6px circle behind the `0`.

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

> 1,059 clicks in the last thirty days, one segment per day. Thicker and darker
> means more clicks. The busiest day had 52.

The SVG stays `aria-hidden="true"`.

## Approaches considered

- **A. Thick segmented ring, thickness + opacity by value** (chosen). Reads as a
  gauge, every mark is data, keeps the single accent, and reuses the existing
  draw timeline.
- B. Continuous arc that fills as you scroll. Reads as "instrument powering up"
  but the arc length would encode scroll progress, not clicks — it would lie.
- C. Radial bar chart (30 tapering wedges). The most literal, but it looks like
  a chart and loses the calm of the gauge.
- D. 30-column bar chart in the card. Honest, but duplicates the dashboard's
  analytics and drops the instrument metaphor.

## Files

- edit `web/components/landing/click-dial.tsx` (segments, track, micro-line,
  `sr-only` text)
- everything else stays as it is: `act-one.tsx` reads the same hooks, no CSS
  change, no new asset

## Left to the builder

Exact path rounding and the `describeArc` helper's shape; whether the gap is
painted as a background-coloured dash or as true arc ends (true arc ends
chosen — no paint assumptions on a card that may sit over an image).