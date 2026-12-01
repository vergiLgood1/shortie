// The API classifies a click as mobile, desktop, tablet, or unknown. Keep one
// map so the pie chart and the per-link report never drift apart.
export const deviceLabels: Record<string, string> = {
  desktop: "Desktop",
  mobile: "Mobile",
  tablet: "Tablet",
  unknown: "Unknown",
}
