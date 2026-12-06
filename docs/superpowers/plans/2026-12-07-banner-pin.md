# Banner Pin Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Hold the `pen.png` banner in place on desktop for 70svh while the image zooms from 1 to 1.12 and the sentence brightens, then release it into the FAQ.

**Architecture:** CSS `sticky` (not ScrollTrigger `pin`) inside a 170svh section gives the 70svh hold; one scrubbed GSAP timeline over the section drives the image scale and the word opacity. The word markup moves from `word-reveal.tsx` into the new `BannerScroll` because the banner now needs one timeline for both. Mobile keeps today's card and word reveal; reduced motion stays fully static.

**Tech Stack:** Next.js 16 server markup, one client component, GSAP + ScrollTrigger (already installed), Tailwind 4 (`motion-safe` variants), bun.

**Spec:** `docs/superpowers/specs/2026-12-07-banner-pin-design.md`

## Global Constraints

- Pin and zoom are gated by `(min-width: 1024px)` **and** `(prefers-reduced-motion: no-preference)` — CSS via `lg:motion-safe:*`, JS via `gsap.matchMedia`.
- Hold = `170svh - 100svh` = `70svh`; timeline range is the same section, `start: "top top"`, `end: "bottom bottom"`.
- Zoom `scale: 1 → 1.12`, `ease: "none"`, scrubbed, no snap.
- Card keeps radius 20px, side padding, `#2a3b2f` base, `#1b2820]/64` overlay, exact copy.
- Stage padding-top 84px clears the sticky header (64px bar + 12px inset + 8px gap).
- Reduced motion and no-JS must show the complete banner: image at scale 1, all words opacity 1, no extra section height.
- No new dependency, no new route, no copy change, no Lenis, no ScrollTrigger `pin`.
- `components/data-table.tsx`, `components/landing/link-form.tsx`, `app/[slug]/route.ts` are untouched.

## Review Focus

- Header overlap: the card's top edge while pinned must stay below the header (header bottom ≈ 76px, card top = 84px).
- Short desktop viewports (e.g. 1024×600): the card shrinks to `100svh - 108px`; the 64px sentence must still fit without clipping.
- Crossing 1024px while pinned: `matchMedia` must revert the tween and the CSS must drop sticky; no leftover transform or extra height.
- Reduced motion: no pin, no zoom, no dimmed words, section height equals content.
- No JS: server HTML already carries the full card, image and words; nothing is hidden by inline styles.
- Word spaces and line breaks: spaces stay real text nodes; only opacity animates.
- Horizontal overflow: the zoom must stay clipped by the card's `overflow-hidden`.
- Anchors: `#faq` still lands with its heading visible after the section grew by 70svh.

---

### Task 1: Pin the banner and zoom the image

**Files:**
- Create: `web/components/landing/scroll/banner-scroll.tsx`
- Modify: `web/app/page.tsx` (replace the `BANNER PEN SECTION` block, drop the `WordReveal` import)
- Delete: `web/components/landing/scroll/word-reveal.tsx`
- Modify: `web/DESIGN.md` (landing-motion paragraph)
- Modify: `docs/superpowers/specs/2026-12-07-banner-pin-design.md` (status)

**Interfaces:**
- Consumes: `DESKTOP_QUERY`, `REDUCED_MOTION_QUERY`, `SCRUB` from `@/lib/motion`.
- Produces: `export function BannerScroll()` — no props; `app/page.tsx` renders `<BannerScroll />` between the how-it-works and FAQ sections.

- [ ] **Step 1: Record the baseline**

At `http://localhost:3000/`, 1280×900, no reduced motion, evaluate:

```js
const s = [...document.querySelectorAll("main > section")][1];
({
  sectionHeight: Math.round(s.getBoundingClientRect().height),
  cardHeight: Math.round(s.firstElementChild.getBoundingClientRect().height),
  sticky: getComputedStyle(s.firstElementChild).position,
  scale: getComputedStyle(s.querySelector("img")).transform,
});
```

Expected now: section ≈ 1072, card 912, `static`, `none` — the state this task replaces.

- [ ] **Step 2: Create `banner-scroll.tsx`**

```tsx
"use client"

import Image from "next/image"
import { Fragment, useEffect, useRef } from "react"
import { gsap } from "gsap"
import { ScrollTrigger } from "gsap/ScrollTrigger"

import { DESKTOP_QUERY, REDUCED_MOTION_QUERY, SCRUB } from "@/lib/motion"

gsap.registerPlugin(ScrollTrigger)

const TEXT =
  "We read the click while the redirect is already moving, and tie every one to the link it came from. Nothing is added to the page you send people to."

const words = TEXT.split(" ")

export function BannerScroll() {
  const sectionRef = useRef<HTMLElement>(null)
  const imageRef = useRef<HTMLDivElement>(null)
  const textRef = useRef<HTMLParagraphElement>(null)

  useEffect(() => {
    const mm = gsap.matchMedia()

    mm.add(
      { desktop: DESKTOP_QUERY, reduce: REDUCED_MOTION_QUERY },
      (ctx) => {
        const { desktop, reduce } = ctx.conditions as {
          desktop: boolean
          reduce: boolean
        }
        if (reduce) return

        const nodes = gsap.utils.toArray<HTMLElement>("[data-word]", textRef.current)

        // Set every word dim up front. A staggered fromTo only writes start
        // values as the playhead reaches each word, so words ahead of it stay
        // fully lit on the first pass.
        gsap.set(nodes, { opacity: 0.18 })

        if (desktop) {
          gsap
            .timeline({
              scrollTrigger: {
                trigger: sectionRef.current,
                start: "top top",
                end: "bottom bottom",
                scrub: SCRUB,
                invalidateOnRefresh: true,
              },
            })
            .fromTo(
              imageRef.current,
              { scale: 1 },
              { scale: 1.12, ease: "none", duration: 1 },
              0
            )
            .to(
              nodes,
              { opacity: 1, ease: "none", duration: 1, stagger: 0.02 },
              0
            )
        } else {
          gsap.to(nodes, {
            opacity: 1,
            ease: "none",
            stagger: 0.05,
            scrollTrigger: {
              trigger: textRef.current,
              start: "top 78%",
              end: "bottom 45%",
              scrub: SCRUB,
            },
          })
        }
      }
    )

    return () => mm.revert()
  }, [])

  return (
    <section
      ref={sectionRef}
      className="relative z-10 px-4 pt-16 sm:px-8 sm:pt-24 lg:mt-40 lg:pt-0 lg:motion-safe:h-[170svh]"
    >
      <div className="lg:motion-safe:sticky lg:motion-safe:top-0 lg:motion-safe:flex lg:motion-safe:h-svh lg:motion-safe:items-center lg:motion-safe:pt-[84px] lg:motion-safe:pb-6">
        <div className="relative mx-auto h-[480px] w-full max-w-7xl overflow-hidden rounded-[20px] bg-[#2a3b2f] sm:h-[680px] lg:h-[912px] lg:motion-safe:h-full lg:motion-safe:max-h-[912px]">
          <div ref={imageRef} className="absolute inset-0">
            <Image
              src="/pen.png"
              alt=""
              fill
              sizes="(min-width: 1233px) 1201px, 100vw"
              className="object-cover"
            />
          </div>
          <div aria-hidden="true" className="absolute inset-0 bg-[#1b2820]/64" />
          <div className="relative flex size-full items-center justify-center px-6 sm:px-10">
            <p
              ref={textRef}
              className="landing-display max-w-[920px] text-center text-[26px] leading-[1.22] tracking-[-0.02em] text-balance text-[#d8d4c6] sm:text-[36px] lg:text-[64px] lg:leading-[78px]"
            >
              {words.map((word, index) => (
                <Fragment key={`${word}-${index}`}>
                  <span data-word>{word}</span>
                  {index < words.length - 1 ? " " : null}
                </Fragment>
              ))}
            </p>
          </div>
        </div>
      </div>
    </section>
  )
}
```

Note: at `lg` the section swaps top padding for `mt-40` (same 176px gap) and adds `170svh` only when motion is allowed; the reduced-motion desktop keeps `lg:h-[912px]` on the card and no extra height.

- [ ] **Step 3: Rewire the page and delete the old component**

In `web/app/page.tsx`:
- replace the `WordReveal` import with `import { BannerScroll } from "@/components/landing/scroll/banner-scroll"`;
- replace the whole `{/* BANNER PEN SECTION */}` `<section>…</section>` with `<BannerScroll />`;
- keep the `Image` import (the how-it-works and FAQ sections use it).

```bash
rm web/components/landing/scroll/word-reveal.tsx
```

- [ ] **Step 4: Gate the build**

Run: `cd web && bun run typecheck && bun run lint && bun run build`
Expected: exit 0, no new warning.

- [ ] **Step 5: Verify the pin, the zoom and the words**

1280×900, no reduced motion, hard reload. Walk the section and evaluate at three scroll positions (start of pin, mid, end of pin):

```js
const s = [...document.querySelectorAll("main > section")][1];
const top = s.getBoundingClientRect().top + window.scrollY;
const hold = s.getBoundingClientRect().height - window.innerHeight;
const read = () => ({
  y: Math.round(window.scrollY),
  cardTop: Math.round(s.querySelector("div").getBoundingClientRect().top),
  cardHeight: Math.round(s.querySelector("div").getBoundingClientRect().height),
  stage: getComputedStyle(s.firstElementChild).position,
  scale: new DOMMatrix(getComputedStyle(s.querySelector("img")).transform).a.toFixed(3),
  words: [...new Set([...s.querySelectorAll("[data-word]")].map((w) => Number(getComputedStyle(w).opacity).toFixed(2)))].slice(0, 3),
  overflowX: document.documentElement.scrollWidth - window.innerWidth,
});
```

Scroll to `top`, `top + hold / 2`, `top + hold` with `behavior: "instant"`, waiting ~1.6s after each (scrub lag). Expected: `stage` `sticky`; `cardTop` 84 at all three; `cardHeight` 790; `scale` 1.000 → ≈1.060 → 1.120; word opacities rise from 0.18 toward 1; `overflowX` 0.

- [ ] **Step 6: Verify release, reverse, and the FAQ anchor**

- At `top + hold + 50`, the card moves up with the page (no stuck card) and the FAQ heading is below.
- Scroll back to `top + hold / 2`: scale returns to ≈1.060, words dim again.
- Load `/#faq` directly: the FAQ heading sits below the header, not under it.

- [ ] **Step 7: Verify reduced motion and mobile**

Reduced motion, 1280×900: reload, then check the section height equals its content, `stage` is `static`, image transform `none`, every `[data-word]` opacity `1`, and the card is 912 tall.

390×844, no reduced motion: card is 480 tall, `stage` `static`, image transform `none`, no horizontal overflow, and the words still reveal (`0.18 → 1`) while the banner is on screen.

Then resize 1280 → 1023 and back with no reload: nothing stuck, no extra height at 1023, pin and zoom restored at 1280.

- [ ] **Step 8: Document and commit**

Add one sentence to the landing-motion paragraph in `web/DESIGN.md`:

> Act two holds the banner in place below the header on desktop while its image
> scales up and the sentence finishes; the hold is scroll-driven and skipped
> under reduced motion.

Set the spec status to `implemented`. Then:

```bash
git add web/components/landing/scroll/banner-scroll.tsx web/app/page.tsx web/DESIGN.md docs/superpowers/specs/2026-12-07-banner-pin-design.md
git rm web/components/landing/scroll/word-reveal.tsx
git commit -m "feat(web): hold the banner and zoom its image"
```