// One label map for every range control and every card that names its window,
// so the selector, the KPI captions, and the chart title cannot drift apart.
export const rangeLabel: Record<"7d" | "30d" | "90d", string> = {
  "7d": "Last 7 days",
  "30d": "Last 30 days",
  "90d": "Last 3 months",
}
