# Dial Gauge Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the 30 hairlines in the landing sample card with a thick segmented ring whose thickness and opacity both encode that day's clicks.

**Architecture:** One component keeps its DOM contract — `[data-dial-line]` still marks every day and `[data-dial-total]` still marks the number — but each day becomes an arc `<path>` with `stroke-linecap: butt`, so Act 1's existing `strokeDasharray` draw applies unchanged. Thickness is the `strokeWidth` attribute, computed once; nothing animates it.

**Tech Stack:** Next.js 16 server component markup, inline SVG, GSAP (already installed), bun.

**Spec:** `docs/superpowers/specs/2026-12-06-dial-gauge-design.md`

## Global Constraints

- One accent: fills are `stroke-primary` with an opacity ramp; the track is `#2b2927` at 8%.
- Every coordinate rounded to 2dp (the existing `round` helper) so server and client render identical markup.
- `[data-dial-line]` on every segment, `[data-dial-total]` on the number span; Act 1 is not edited.
- Thickness is never animated: `strokeWidth` is a render-time attribute.
- `tabular-nums` stays on the number.
- No new dependency, no CSS change, no new asset.
- Reduced motion shows the finished ring because the markup is already complete.

## Review Focus

- A day with zero clicks must still appear as a segment without implying clicks: thickness floor `12`, opacity floor `0.45`, never a negative or `NaN` attribute.
- Arc geometry: a wrong sweep or large-arc flag turns a 9.6° arc into a chord or a near-full circle. Each path's bounding box must stay inside the outer radius.
- Hydration: any unrounded trig value re-renders different bytes on the client.
- The empty state (scroll 0): the track must be visible behind the `0`, otherwise the card looks broken before the scrub starts.
- Two of the six `recordRows` claim device and country detail; the ring must not read as if it shows anything but daily clicks.

---

### Task 1: Segment the dial

**Files:**
- Modify: `web/components/landing/click-dial.tsx`

**Interfaces:**
- Consumes: `days: number[]`, `total = 1059`, `max = 52`, `center = 190`, `round(value): number`, all already in the file.
- Produces: `DIAL_TOTAL: number` unchanged; DOM contract unchanged.

- [ ] **Step 1: Record the failing state**

In the browser at `http://localhost:3000/`, on a 1280×900 viewport, evaluate:

```js
document.querySelectorAll("[data-dial-line]").length
getComputedStyle(document.querySelector("[data-dial-line]")).strokeWidth
```

Expected: `30` and `2.5px` — the thin state this task replaces.

- [ ] **Step 2: Replace the hairlines with arcs**

In `click-dial.tsx`, replace the `<line>` block with:

```tsx
const OUTER_RADIUS = 164
const MIN_THICKNESS = 12
const MAX_THICKNESS = 26
const GAP_DEGREES = 2.4

function describeArc(radius: number, startDegrees: number, endDegrees: number) {
  const start = ((startDegrees - 90) * Math.PI) / 180
  const end = ((endDegrees - 90) * Math.PI) / 180
  const x1 = round(center + Math.cos(start) * radius)
  const y1 = round(center + Math.sin(start) * radius)
  const x2 = round(center + Math.cos(end) * radius)
  const y2 = round(center + Math.sin(end) * radius)
  return `M ${x1} ${y1} A ${radius} ${radius} 0 0 1 ${x2} ${y2}`
}
```

Per segment, index `i` of 30: `pitch = 360 / days.length`,
`startAngle = i * pitch`, `endAngle = startAngle + pitch - GAP_DEGREES`,
`thickness = MIN_THICKNESS + (value / max) * (MAX_THICKNESS - MIN_THICKNESS)`,
`radius = OUTER_RADIUS - thickness / 2`, `opacity = 0.45 + (value / max) * 0.55`.

Render a `<path data-dial-line d={describeArc(radius, startAngle, endAngle)} strokeWidth={round(thickness)} strokeOpacity={round(opacity)} strokeLinecap="butt" className="stroke-primary" />`.

Before the map, render the track: `<circle cx={center} cy={center} r={161} fill="none" strokeWidth={6} className="stroke-[#2b2927]/[0.08]" />`.

Keep the centre block and the `sr-only` paragraph in place for now.

- [ ] **Step 3: Gate the build**

Run: `cd web && bun run typecheck && bun run lint && bun run build`
Expected: exit 0, no new warning.

- [ ] **Step 4: Verify the geometry and the encoding**

In the browser, after a hard reload:

```js
const segs = [...document.querySelectorAll("[data-dial-line]")];
({
  count: segs.length,
  widths: [...new Set(segs.map((s) => s.getAttribute("stroke-width"))],
  opacities: [...new Set(segs.map((s) => s.getAttribute("stroke-opacity"))],
  lengths: segs.slice(0, 3).map((s) => Math.round(s.getTotalLength() * 10) / 10),
  withinRing: segs.every((s) => {
    const b = s.getBBox();
    return b.x > 20 && b.y > 20 && b.x + b.width < 360 && b.y + b.height < 360;
  }),
  track: !!document.querySelector("circle"),
  total: document.querySelector("[data-dial-total]").textContent,
});
```

Expected: `count` 30; `withinRing` true; `track` true; total `1,059`; `widths` between `18.46` (the quietest day, 24 clicks) and `26` (the busiest, 52) with no `NaN`; `opacities` between `0.70` (24 clicks) and `1` (52); the first three lengths within 24–26, which is a 9.6° arc at r 151–153. Console free of hydration errors.

- [ ] **Step 5: Add the scale line and rewrite the description**

Under the caption paragraph inside the hole, add:

```tsx
<p className="mt-1 text-[11px] text-[#6b665f]">busiest day {max}</p>
```

Replace the `sr-only` paragraph with:

> `{total.toLocaleString("en-US")} clicks in the last thirty days, one segment per day. Thicker and darker means more clicks. The busiest day had {max}.`

- [ ] **Step 6: Re-verify, then commit**

Reload; confirm the ring draws in during the hero handoff (segment strokes advance, number climbs to `1,059`), the card at scroll 0 shows the faint track, and with `prefers-reduced-motion: reduce` the full ring is visible with no GSAP styles. Then:

```bash
git add web/components/landing/click-dial.tsx docs/superpowers/specs/2026-12-06-dial-gauge-design.md
git commit -m "feat(web): draw the sample dial as a segmented ring"
```

Record the spec status as `implemented` in the same commit.