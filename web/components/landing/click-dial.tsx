const days = [
  28, 31, 24, 36, 41, 33, 29, 26, 35, 44, 38, 30, 27, 34, 39, 46, 35, 31, 28, 37, 42, 33, 29, 36,
  47, 40, 34, 31, 43, 52,
]

const total = days.reduce((sum, value) => sum + value, 0)
const max = Math.max(...days)
const center = 190
const outerRadius = 164
const trackRadius = 161
const minThickness = 12
const maxThickness = 26
const gapDegrees = 2.4
const pitch = 360 / days.length

// Node and the browser can disagree on the last digits of Math.cos/Math.sin,
// which surfaces as a hydration mismatch. Two decimals is far below one pixel;
// a coordinate landing exactly on a rounding boundary could still differ.
const round = (value: number) => Number(value.toFixed(2))

// A segment is drawn as its own arc, so the hero timeline can stroke it on with
// strokeDasharray exactly as it drew the old hairlines.
function describeArc(radius: number, startDegrees: number, endDegrees: number) {
  const start = ((startDegrees - 90) * Math.PI) / 180
  const end = ((endDegrees - 90) * Math.PI) / 180
  const x1 = round(center + Math.cos(start) * radius)
  const y1 = round(center + Math.sin(start) * radius)
  const x2 = round(center + Math.cos(end) * radius)
  const y2 = round(center + Math.sin(end) * radius)
  return `M ${x1} ${y1} A ${radius} ${radius} 0 0 1 ${x2} ${y2}`
}

export const DIAL_TOTAL = total

export function ClickDial() {
  return (
    <div className="relative mx-auto aspect-square w-full max-w-[300px] lg:max-w-[380px]">
      <svg viewBox="0 0 380 380" aria-hidden="true" className="size-full overflow-visible">
        <circle
          cx={center}
          cy={center}
          r={trackRadius}
          fill="none"
          stroke="#2b2927"
          strokeOpacity={0.08}
          strokeWidth={6}
        />

        {days.map((value, index) => {
          const share = value / max
          const thickness = minThickness + share * (maxThickness - minThickness)
          const radius = outerRadius - thickness / 2
          const startAngle = index * pitch
          const endAngle = startAngle + pitch - gapDegrees

          return (
            <path
              key={index}
              data-dial-line
              d={describeArc(radius, startAngle, endAngle)}
              fill="none"
              strokeLinecap="butt"
              strokeWidth={round(thickness)}
              strokeOpacity={round(0.45 + share * 0.55)}
              className="stroke-primary"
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
        <p className="mt-1 text-[11px] text-[#6b665f]">busiest day {max}</p>
      </div>

      <p className="sr-only">
        {total.toLocaleString("en-US")} clicks in the last thirty days, one segment per day.
        Thicker and darker means more clicks. The busiest day had {max}.
      </p>
    </div>
  )
}