const days = [
  28, 31, 24, 36, 41, 33, 29, 26, 35, 44, 38, 30, 27, 34, 39, 46, 35, 31, 28, 37, 42, 33, 29, 36,
  47, 40, 34, 31, 43, 52,
]

const total = days.reduce((sum, value) => sum + value, 0)
const max = Math.max(...days)
const center = 190
const innerRadius = 150

// Node and the browser can disagree on the last digits of Math.cos/Math.sin,
// which surfaces as a hydration mismatch. Two decimals is far below one pixel;
// a coordinate landing exactly on a rounding boundary could still differ.
const round = (value: number) => Number(value.toFixed(2))

export const DIAL_TOTAL = total

export function ClickDial() {
  return (
    <div className="relative mx-auto aspect-square w-full max-w-[300px] lg:max-w-[380px]">
      <svg
        viewBox="0 0 380 380"
        aria-hidden="true"
        className="size-full overflow-visible"
      >
        {days.map((value, index) => {
          const angle = (index / days.length) * Math.PI * 2 - Math.PI / 2
          const outer = innerRadius + 12 + (value / max) * 26
          const isLatest = index === days.length - 1
          const x1 = round(center + Math.cos(angle) * innerRadius)
          const y1 = round(center + Math.sin(angle) * innerRadius)
          const x2 = round(center + Math.cos(angle) * outer)
          const y2 = round(center + Math.sin(angle) * outer)
          return (
            <line
              key={index}
              data-dial-line
              x1={x1}
              y1={y1}
              x2={x2}
              y2={y2}
              strokeLinecap="round"
              strokeWidth={isLatest ? 3 : 2.5}
              className={isLatest ? "stroke-primary" : "stroke-[#2b2927]/20"}
            />
          )
        })}
      </svg>

      <div className="absolute inset-0 flex flex-col items-center justify-center">
        <p className="landing-display text-[64px] leading-none tracking-[-0.02em] tabular-nums sm:text-[76px] lg:text-[92px]">
          <span data-dial-total>{total.toLocaleString("en-US")}</span>
        </p>
        <p className="mt-3 text-[10px] font-medium tracking-[0.16em] text-[#6b665f] uppercase">
          Clicks · 30 days
        </p>
      </div>

      <p className="sr-only">
        {total.toLocaleString("en-US")} clicks in the last thirty days, shown as one tick per
        day.
      </p>
    </div>
  )
}
