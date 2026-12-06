# FAQ Motion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give the landing FAQ one quiet entrance and a 150ms answer swap, without adding a fourth scroll set-piece.

**Architecture:** `Faq` becomes the owner of the whole block (heading, subtitle, list, desktop answer panel) so a single `useGSAP` scope can animate it. Entrance is one ScrollTrigger timeline with `once: true`; the desktop answer swap is a dependency-driven tween; the mobile accordion is a CSS grid-rows transition, always mounted and `inert` when closed.

**Tech Stack:** Next.js 16, React 19, GSAP 3.15 + `@gsap/react`, Tailwind 4.

**Spec:** `docs/superpowers/specs/2026-12-07-faq-motion-design.md`

## Global Constraints

- No new dependency; `gsap` and `@gsap/react` are already installed.
- No copy change: all six questions and answers keep their exact strings.
- No pin, no scrub, no new route, no numbering or progress line.
- Reduced motion: no tween is created; nothing is hidden without JS.
- Landing motion only; dashboard rules in `DESIGN.md` are untouched.
- Only opacity and transform animate on desktop; the mobile accordion animates `grid-template-rows` and opacity.
- `components/data-table.tsx`, `components/landing/link-form.tsx`, `app/[slug]/route.ts` must not be touched.

## Review Focus

- **No-JS / pre-hydration:** the heading, questions, and the open answer must be visible in server HTML; no entrance may start from a hidden style that only JS or the ScrollTrigger restores. Task 1 verifies the server HTML.
- **Rapid clicks:** clicking three questions in a row must leave the panel showing the last one, never blank. Task 2 verifies.
- **Keyboard on mobile:** a closed answer's `#how` link must not be tabbable or announced. Task 2 verifies with `inert`.
- **Reduced motion:** every element visible, no transition, swap instant. Both tasks verify.
- **`/#faq` deep link:** the block is already in view on load, so the entrance must not delay or hide it; the timeline starts at whatever progress the scroll position implies. Task 1 verifies.

---

### Task 1: Faq owns its heading and arrives once

**Files:**
- Modify: `web/components/landing/faq.tsx`
- Modify: `web/app/page.tsx:153-160`

**Interfaces:**
- Consumes: `REVEAL`, `REDUCED_MOTION_QUERY` from `@/lib/motion`; `useGSAP` from `@gsap/react`.
- Produces: `Faq()` with no props, rendering heading + subtitle + list + panel, root `ref` used by Task 2.

- [ ] **Step 1: Move the heading and subtitle into `Faq`**

In `web/app/page.tsx`, delete these two elements from inside `#faq` (keep the surrounding `div.relative.z-10` wrapper and `<Faq />`):

```tsx
<h2 className="landing-display text-[40px] leading-[1.05] tracking-[-0.02em] sm:text-[48px] lg:text-[56px] lg:leading-[60px]">
  Frequently asked questions
</h2>
<p className="mt-3 text-[17px] leading-7 text-[#6b665f] lg:text-[19px]">
  What link owners ask us.
</p>
```

In `web/components/landing/faq.tsx`, render them at the top of the component's returned fragment, classes copied verbatim, with refs:

```tsx
const rootRef = useRef<HTMLDivElement>(null)
const headingRef = useRef<HTMLHeadingElement>(null)
const subtitleRef = useRef<HTMLParagraphElement>(null)
```

The component returns one root wrapper so the whole block sits inside the scope; the existing list/panel wrapper keeps its classes:

```tsx
<div ref={rootRef}>
  <h2 ref={headingRef} className="…same classes…">Frequently asked questions</h2>
  <p ref={subtitleRef} className="…same classes…">What link owners ask us.</p>
  <div className="mt-12 lg:mt-[56px] lg:grid …">…existing content…</div>
</div>
```

- [ ] **Step 2: Add the entrance timeline**

At the top of `faq.tsx`, add `"use client"` stays, imports become:

```tsx
import { useGSAP } from "@gsap/react"
import { gsap } from "gsap"
import { ScrollTrigger } from "gsap/ScrollTrigger"
import { REVEAL } from "@/lib/motion"
```

and register once at module scope: `gsap.registerPlugin(ScrollTrigger, useGSAP)`.

Inside `Faq`, after the refs:

```tsx
useGSAP(
  () => {
    const mm = gsap.matchMedia()

    // A conditions object whose only entry is `reduce` never runs in normal
    // mode: gsap.matchMedia fires the callback only when one condition
    // matches. The no-preference string runs in the normal case and reverts
    // when the user asks for reduced motion.
    mm.add("(prefers-reduced-motion: no-preference)", () => {
      const items = gsap.utils.toArray<HTMLElement>(
        "[data-faq-item]",
        rootRef.current
      )

      const timeline = gsap.timeline({
        scrollTrigger: {
          trigger: rootRef.current,
          start: "top 75%",
          once: true,
        },
      })

      timeline.from(headingRef.current, {
        opacity: 0,
        y: 20,
        duration: REVEAL.duration,
        ease: REVEAL.ease,
      })
      timeline.from(
        subtitleRef.current,
        { opacity: 0, y: 20, duration: REVEAL.duration, ease: REVEAL.ease },
        0.08
      )
      timeline.from(
        items,
        {
          opacity: 0,
          y: REVEAL.distance,
          duration: REVEAL.duration,
          ease: REVEAL.ease,
          stagger: REVEAL.stagger,
        },
        0.16
      )
    })

    return () => mm.revert()
  },
  { scope: rootRef }
)
```

Tag each `<li>` in the question list with `data-faq-item`.

- [ ] **Step 3: Gate the build**

Run: `cd web && bun run typecheck && bun run lint && bun run build`
Expected: exit 0, no new warning.

- [ ] **Step 4: Verify the entrance**

1280×900, no reduced motion, hard reload at `/`. In DevTools, evaluate on load:

```js
[...document.querySelectorAll("#faq h2, #faq p, #faq [data-faq-item]")].map(
  (el) => getComputedStyle(el).opacity
)
```

Expected: the raw HTML already contains the heading and all six questions (check with `curl -s localhost:3000/ | grep -c data-faq-item` → `6`). At load the heading carries an inline `opacity: 0` from the pending `from` tween; that is the entrance's start state, not a hidden server copy. Scroll to the FAQ: heading, then subtitle, then questions rise in order, once; after that the heading keeps `opacity: 1`. Scroll away and back: no replay. Click a question: panel is present.

- [ ] **Step 5: Verify reduced motion and deep link**

Reduced motion on: reload, scroll to the FAQ — no movement, everything visible. Load `/#faq` directly at 1280×900: heading is below the header, all content visible immediately.

- [ ] **Step 6: Commit**

```bash
git add web/app/page.tsx web/components/landing/faq.tsx
git commit -m "feat(web): reveal the landing FAQ once as it enters"
```

---

### Task 2: Answer swap, accordion transition, and the design note

**Files:**
- Modify: `web/components/landing/faq.tsx`
- Modify: `web/DESIGN.md:147`

**Interfaces:**
- Consumes: `rootRef`, `active`, `setActive` from Task 1; `DESKTOP_QUERY` from `@/lib/motion`.
- Produces: nothing imported elsewhere.

- [ ] **Step 1: Add the desktop swap tween**

Inside `Faq`, add `const panelRef = useRef<HTMLDivElement>(null)` and attach it to the existing desktop panel `<div id={`${base}-panel`} className="hidden lg:block">`.

After the entrance hook:

```tsx
const mounted = useRef(false)

useGSAP(
  () => {
    if (!mounted.current) {
      mounted.current = true
      return
    }
    if (
      !panelRef.current ||
      !window.matchMedia(DESKTOP_QUERY).matches ||
      window.matchMedia(REDUCED_MOTION_QUERY).matches
    ) {
      return
    }
    gsap.fromTo(
      panelRef.current,
      { opacity: 0, y: 8 },
      { opacity: 1, y: 0, duration: 0.15, ease: "power2.out" }
    )
  },
  { dependencies: [active], scope: rootRef }
)
```

- [ ] **Step 2: Make the mobile accordion transition instead of mount**

Replace the conditional `{open && (…)}` block. The answer always renders:

```tsx
<div
  className={cn(
    "grid overflow-hidden lg:hidden motion-safe:transition-[grid-template-rows,opacity] motion-safe:duration-150",
    open ? "grid-rows-[1fr] opacity-100" : "grid-rows-[0fr] opacity-0"
  )}
>
  <div className="min-h-0">
    <div
      id={`${base}-answer-${index}`}
      aria-hidden={!open}
      inert={!open}
      className="pt-2 pb-4"
    >
      <Answer index={index} />
    </div>
  </div>
</div>
```

Keep `aria-expanded` on the button and the existing `aria-controls` value unchanged.

- [ ] **Step 3: Note the allowance in `DESIGN.md`**

In the landing exception paragraph (around line 147), append one sentence and keep the paragraph under its current voice:

> The FAQ may also play a one-shot entrance reveal when it scrolls into view; like the preloader it ends in the final state, is skipped under reduced motion, and is not a scroll-scrubbed set-piece.

- [ ] **Step 4: Gate the build**

Run: `cd web && bun run typecheck && bun run lint && bun run build`
Expected: exit 0, no new warning.

- [ ] **Step 5: Verify swap, accordion, keyboard, rapid clicks**

1280×900: click questions 2, 4, 6 in a row — the panel always ends on the last one, fades in, left column never jumps, question colours swap instantly. Scroll away and back: no replay.

390×844: tap question 3 — the answer opens smoothly and closes the previous one. With an answer closed, press Tab through the list: its `#how` link is never focused. Check `document.querySelectorAll("#faq [inert]").length` equals the number of closed answers (5).

Reduced motion: the swap and accordion are instant.

- [ ] **Step 6: Commit**

```bash
git add web/components/landing/faq.tsx web/DESIGN.md
git commit -m "feat(web): swap FAQ answers without a snap"
```