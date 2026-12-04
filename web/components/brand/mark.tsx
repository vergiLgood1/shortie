import { cn } from "@/lib/utils"

const MARK_PATH = `M 804 202
       L 760 280
       C 748 286, 716 234, 678 194
       C 644 166, 588 164, 540 184
       C 492 204, 484 260, 512 308
       C 538 352, 594 390, 646 436
       C 706 490, 738 558, 722 648
       C 704 748, 616 824, 482 832
       C 354 840, 248 776, 222 686
       C 204 622, 248 580, 298 594
       C 332 604, 346 640, 334 674
       C 322 708, 282 718, 246 698
       C 282 764, 368 808, 462 806
       C 556 804, 614 748, 618 674
       C 622 604, 578 554, 508 496
       C 428 430, 368 378, 368 296
       C 368 214, 444 164, 578 164
       C 656 164, 730 182, 804 202
       Z`

/**
 * The brand tile. Colours are fixed rather than themed so the mark looks the
 * same in the sidebar, the landing header, and the browser tab.
 */
export function BrandMark({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 1000 1000"
      aria-hidden="true"
      focusable="false"
      className={cn("shrink-0", className)}
    >
      <rect width="1000" height="1000" rx="180" fill="#62644E" />
      <path fill="#FCFBF4" d={MARK_PATH} />
    </svg>
  )
}