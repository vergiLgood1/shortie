---
name: Shortie
description: A calm, high-contrast analytics console for short links, with one electric indigo signal.
colors:
  electric-indigo: "oklch(0.5772 0.2129 274)"
  electric-indigo-dark: "oklch(0.5774 0.2091 273.85)"
  indigo-wash: "oklch(0.955 0.018 274)"
  indigo-wash-dark: "oklch(0.31 0.03 274)"
  paper: "oklch(0.994 0 0)"
  card-white: "oklch(1 0 180)"
  ink: "oklch(0 0 0)"
  graphite: "oklch(0.2195 0.0077 285.74)"
  slate-card: "oklch(0.2624 0.0093 285.74)"
  mist: "oklch(0.9612 0 0)"
  chip-surface: "oklch(0.8880 0 172.4050)"
  chip-surface-dark: "oklch(0.3000 0.0080 285.7400)"
  muted-ink: "oklch(0.545 0 180)"
  muted-ink-dark: "oklch(0.6890 0 164.0550)"
  hairline: "oklch(0.9401 0 0)"
  hairline-dark: "oklch(0.3089 0.0038 264.5091)"
  field-border: "oklch(0.66 0 180)"
  field-border-dark: "oklch(0.53 0.01 274)"
  danger: "oklch(0.54 0.21 27)"
  danger-dark: "oklch(0.5880 0.1990 24.3930)"
  data-1: "oklch(0.5772 0.2129 274)"
  data-2: "oklch(0.8726 0.0593 270.4500)"
  data-3: "oklch(0.6792 0.1659 272.9200)"
  data-4: "oklch(0.9310 0.0312 269.6900)"
  data-5: "oklch(0.7896 0.1050 270.5900)"
typography:
  display:
    fontFamily: "Google Sans Flex, ui-sans-serif, sans-serif, system-ui"
    fontSize: "30px"
    fontWeight: 600
    lineHeight: "36px"
    letterSpacing: "normal"
  headline:
    fontFamily: "Google Sans Flex, ui-sans-serif, sans-serif, system-ui"
    fontSize: "20px"
    fontWeight: 600
    lineHeight: "28px"
    letterSpacing: "normal"
  title:
    fontFamily: "Google Sans Flex, ui-sans-serif, sans-serif, system-ui"
    fontSize: "16px"
    fontWeight: 500
    lineHeight: "24px"
    letterSpacing: "normal"
  body:
    fontFamily: "Google Sans Flex, ui-sans-serif, sans-serif, system-ui"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: "20px"
    letterSpacing: "normal"
  label:
    fontFamily: "Google Sans Flex, ui-sans-serif, sans-serif, system-ui"
    fontSize: "12px"
    fontWeight: 500
    lineHeight: "16px"
    letterSpacing: "normal"
  code:
    fontFamily: "Source Code Pro, ui-monospace, monospace"
    fontSize: "12px"
    fontWeight: 400
    lineHeight: "16px"
    letterSpacing: "normal"
rounded:
  sm: "8px"
  md: "10px"
  lg: "12px"
  xl: "16px"
  full: "9999px"
spacing:
  base: "4.4px"
  xs: "8.8px"
  sm: "13.2px"
  md: "17.6px"
  lg: "26.4px"
  xl: "35.2px"
components:
  button-primary:
    backgroundColor: "{colors.electric-indigo}"
    textColor: "{colors.card-white}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "8.8px 17.6px"
    height: "35.2px"
  button-primary-hover:
    backgroundColor: "{colors.electric-indigo}"
    textColor: "{colors.card-white}"
  button-outline:
    backgroundColor: "{colors.card-white}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "8.8px 17.6px"
    height: "35.2px"
  button-ghost:
    backgroundColor: "transparent"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "8.8px 17.6px"
    height: "35.2px"
  card:
    backgroundColor: "{colors.card-white}"
    textColor: "{colors.ink}"
    rounded: "{rounded.xl}"
    padding: "17.6px"
  input:
    backgroundColor: "transparent"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "4.4px 11px"
    height: "35.2px"
  badge:
    backgroundColor: "{colors.chip-surface}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "2.2px 8.8px"
    height: "22px"
  sidebar-item:
    backgroundColor: "transparent"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.sm}"
    padding: "8.8px"
    height: "35.2px"
  sidebar-item-active:
    backgroundColor: "{colors.electric-indigo}"
    textColor: "{colors.card-white}"
---

# Design System: Shortie

## Overview

**Creative North Star: "The Signal Console"**

Shortie looks like an instrument panel built by someone who respects your attention. The chrome is quiet: near-black graphite in dark mode, warm paper white in light mode, thin hairlines instead of boxes, and almost no shadow. Against that quiet, a single electric indigo carries every action, every active state, and the first data series. The indigo is the signal. Everything else is the surface it lands on.

Density is dashboard-dense but never cramped. Rows are 54px, controls are 35px tall, and gaps are one step wider than the Tailwind default so a 4-up KPI row still breathes on a 1280px screen. Type stays small and precise: 14px body, 12px labels, tabular numerals for every number that can change. Weight, not size, does most of the hierarchy work.

The mood is calm and technical, closer to a network monitor than a marketing site. Exactly one gradient exists: the KPI row carries a 5% indigo tint that rises from the bottom edge of each card into the card surface, so the numbers sit on the one place the accent is allowed to pool. Every other surface is flat. No decorative illustrations, no glow. Motion is limited to state feedback: 150ms colour and opacity transitions, 100ms popover entrances. If a screen looks busy, the fix is to remove a border or a badge, not to add a colour.

**Key Characteristics:**
- One accent (electric indigo) doing all signalling work, under 10% of any screen.
- Tonal layering instead of drop shadows: background, sidebar, card, popover.
- 12px controls, 16px cards, pill badges. Radius increases with surface size.
- Hairline borders at 1px, never 2px. Borders separate, they do not decorate.
- Tabular numerals for metrics; 14px body, 12px labels, no display type in product UI.

## Colors

A two-tone system: neutral graphite or paper for 90% of the surface, electric indigo for the 10% that needs a decision.

### Primary
`--primary` and `--sidebar-primary` carry the signal. `--accent` and
`--sidebar-accent` carry the wash: the token names are inherited from the
shadcn preset and do not match the roles, so never put a solid indigo in an
`accent` slot or a wash in a `primary` slot.

- **Electric Indigo** (`oklch(0.5772 0.2129 274)` light, `oklch(0.5774 0.2091 273.85)` dark): primary buttons, active sidebar item, focus ring, the first chart series, and the single highlighted metric. White text on it clears 4.5:1, so it is safe for filled controls.
- **Indigo Wash** (`oklch(0.955 0.018 274)` light, `oklch(0.31 0.03 274)` dark): selected rows, active filter chips, and quiet emphasis blocks. It is a surface, never a text colour.

### Tertiary
- **Data Indigo** ramp (`oklch(0.5772 0.2129 274)`, `oklch(0.8726 0.0593 270.45)`, `oklch(0.6792 0.1659 272.92)`, `oklch(0.9310 0.0312 269.69)`, `oklch(0.7896 0.1050 270.59)`): five series in the 270 to 274 hue band, ordered dark, lightest, mid, near-white, light. Only lightness separates them, so the ramp reads as one family and any two adjacent series stay distinguishable at 12px labels. The same five tokens serve light and dark mode.

### Neutral
- **Paper** (`oklch(0.994 0 0)`) and **Graphite** (`oklch(0.2195 0.0077 285.74)`): the page background in light and dark.
- **Card White** (`oklch(1 0 180)`) and **Slate Card** (`oklch(0.2624 0.0093 285.74)`): every raised surface. One step lighter than the page in dark mode, one step lighter than the page in light mode.
- **Ink** (`oklch(0 0 0)` light, `oklch(0.9881 0 0)` dark): primary text. Pure extremes, no softened near-black.
- **Muted Ink** (`oklch(0.545 0 180)` light, `oklch(0.6890 0 164.0550)` dark): secondary text, descriptions, axis labels. Measures 4.95:1 on card white and 5.5:1 on the dark card; 0.6050 was tried and measured 3.84:1, so it is out.
- **Chip Surface** (`oklch(0.8880 0 172.405)` light, `oklch(0.3000 0.0080 285.74)` dark): the fill behind status badges and count chips. One step darker than the card in light mode, one step lighter in dark, so a chip reads as inset without needing a border.
- **Hairline** (`oklch(0.9401 0 0)` light, `oklch(0.3089 0.0038 264.5091)` dark): card rings, table rules, sidebar edge.
- **Field Border** (`oklch(0.66 0 180)` light, `oklch(0.53 0.01 274)` dark): input and select strokes only, tuned to clear 3:1 against the page.
- **Danger** (`oklch(0.54 0.21 27)` light, `oklch(0.5880 0.1990 24.393)` dark): destructive actions and invalid fields. White label text measures 5.62:1 on the light fill and 4.57:1 on the dark one, so both pass for 14px labels. Never used for emphasis.

### Named Rules
**The One Signal Rule.** Electric indigo appears on at most three elements per screen: the primary action, the active navigation item, and one data series or highlighted metric. If a fourth indigo element appears, one of them is wrong.

**The Tinted Wash Rule.** Selection and hover on a neutral surface use Indigo Wash, never a raw gray. The wash is the only place the accent is allowed to be quiet.

**The Contrast Floor Rule.** Muted text clears 4.5:1 and field borders clear 3:1 against their own surface. If a new neutral fails, fix the neutral, not the rule.

## Typography

**Display Font:** Google Sans Flex (with ui-sans-serif, system-ui fallbacks)
**Body Font:** Google Sans Flex (same family, variable weight axis)
**Label/Mono Font:** Source Code Pro (with ui-monospace fallback)

**Character:** One humanist-geometric sans does every heading and every paragraph, so hierarchy comes from weight and size rather than a second family. Source Code Pro is reserved for short codes, slugs, IDs, and timestamps, where character disambiguation matters more than warmth.

### Hierarchy
- **Display** (600, 30px/36px): the single largest number on a KPI card. Never used for page titles.
- **Headline** (600, 20px/28px): section headings inside a page, and the page title on narrow screens.
- **Title** (500, 16px/24px): card titles, sheet and drawer headers, and the site header breadcrumb.
- **Body** (400, 14px/20px): table cells, descriptions, form text. Cap prose at 70ch.
- **Label** (500, 12px/16px): badges, axis labels, field hints, and table column headers.
- **Code** (400, 12px/16px): slugs, short codes, IDs, and relative timestamps.

### Named Rules
**The Tabular Number Rule.** Every metric, count, and timestamp uses `font-variant-numeric: tabular-nums`. Numbers that shift width while updating are a defect.

**The One Family Rule.** Do not add a serif or a second display face. If a screen needs more contrast, increase weight to 600 or size by one step.

## Layout

The shell is a fixed inset sidebar plus a scrolling content column. Expanded sidebar is 16rem (256px) at desktop, collapsing to a 3rem icon rail, then to an off-canvas sheet below 768px. The content column is fluid with a 17.6px gutter on mobile and 26.4px on desktop, capped near 1400px so tables do not stretch into unreadable lines.

The spacing base is 4.4px (`--spacing: 0.275rem`), one step wider than the Tailwind default. Every utility step multiplies it: `gap-2` is 8.8px, `p-4` is 17.6px, `p-6` is 26.4px. Header height is 52.8px. Table rows are 53.8px, table headers 44px. Controls are 35.2px tall. Keep those three numbers stable; they set the rhythm of every screen.

KPI grids run one column below 640px, two at 640px, and four at 1280px. Charts sit in a full-width card below the KPIs, with the range selector in the card header. Tables take the full content width and keep the toolbar above, never inside the header row.

### Named Rules
**The Three Heights Rule.** Header 52.8px, controls 35.2px, table rows 53.8px. New components snap to one of these or they are wrong.

**The Gutter Rule.** Page gutters are the only place 26.4px is used. Inside cards, stay at 17.6px or less.

## Elevation & Depth

The system is flat by default and uses tonal layering, not shadows. Depth comes from four surface steps: page background, sidebar, card, popover. Each step is one lightness notch away from the one below it. Cards carry a 1px inset ring in the foreground colour at 10% opacity. The `shadow-xs` token is 0% opacity, so the KPI cards that ask for it still sit flat; their gradient, not a shadow, is what separates them from the rest of the page.

Popovers, selects, and sheets are the only surfaces allowed a real shadow, because they float above the page. Use `shadow-md` there and nothing stronger.

### Shadow Vocabulary
- **Ring** (`box-shadow: 0 0 0 1px currentColor / 10%`): the only edge a card has.
- **none** (`--shadow-xs`, `0 8px 12px 2px hsl(0 0 0 / 0)`): the utility the KPI cards name. It resolves to zero alpha, so it is a no-op that keeps the template's class list intact.
- **Float** (`box-shadow: 0 4px 6px 1px hsl(0 0 0 / 0.01)`): popovers, dropdowns, sheet panels only.

### Named Rules
**The Flat-By-Default Rule.** A card at rest has no visible shadow, only a ring. If a card looks lifted, the ring is too strong.

**The Float Exception Rule.** Only overlays that leave the document flow may use a shadow with visible offset. Inline surfaces never do.

## Shapes

Radius grows with surface size. Sidebar menu items use 8px, controls and inputs 12px, cards 16px, badges and avatars are full pills. Nothing is square except table cells and full-bleed chart plots. Borders are always 1px; a 2px border means the element is in a focus or invalid state, and that state uses the ring, not the border.

The recurring silhouette is the soft rectangle: generous corner, hairline edge, no inner divider lines except between table rows. Icons are 16px line icons at 1.5px stroke, never filled, never multicolour.

### Named Rules
**The Radius Ladder Rule.** 8px for inline navigation, 12px for controls, 16px for cards, pill for status. Do not invent a fifth radius.

**The Hairline Rule.** Separators are 1px and use the hairline token. Never use a background fill as a divider.

## Components

### Buttons
- **Shape:** 12px radius, 35.2px tall, 8.8px by 17.6px padding, 14px medium label.
- **Primary:** electric indigo fill, white text. One per view, reserved for the main action (Create link, Save changes).
- **Hover / Focus:** hover darkens the fill by roughly 4% lightness. Focus adds a 3px indigo ring at 50% opacity and shifts the border to the ring colour. Active nudges down 1px.
- **Outline:** card-white fill, hairline border, ink text. The default for secondary actions.
- **Ghost:** transparent until hover, then Indigo Wash. Used in toolbars and table row actions.
- **Destructive:** danger fill with white text in both modes (5.62:1 light, 4.57:1 dark). Confirmation required.

### Chips and Badges
- **Style:** pill radius, 20px tall, 12px medium label, Chip Surface background with ink text at rest.
- **State:** active filter chips swap to Indigo Wash with indigo text. Status badges keep neutral chrome and put meaning in the label, not the colour, except danger for failed states.

### Cards / Containers
- **Corner Style:** 16px radius.
- **Background:** Card White in light, Slate Card in dark.
- **Shadow Strategy:** ring only. See Elevation & Depth.
- **KPI variant:** the metric cards add `bg-linear-to-t from-primary/5 to-card`, a 5% indigo tint at the bottom edge. No other card gets a gradient.
- **Border:** none; the ring is the edge.
- **Internal Padding:** 17.6px, tightening to 13.2px on small cards.

### Inputs / Fields
- **Style:** transparent fill, 1px field-border stroke, 12px radius, 35.2px tall, 14px text. In dark mode a 30% field-border tint fills the field.
- **Focus:** border shifts to electric indigo and a 3px indigo ring at 50% opacity appears. No glow.
- **Error / Disabled:** invalid fields use the danger border and a 3px danger ring at 20%. Disabled fields drop to 50% opacity and keep their shape.

### Navigation
- **Style:** inset sidebar, 16rem expanded, hairline right edge, 14px labels, 16px line icons. Group labels are 12px medium, muted.
- **Default / Hover / Active:** default is transparent with ink text. Hover is Indigo Wash. Active is solid electric indigo with white text and medium weight, and it is the only solid indigo block in the sidebar.
- **Mobile:** off-canvas sheet triggered from the header, same item styling, 17.6px inner padding.

### Data Table
- **Density:** 44px header row, 53.8px body rows, 8.8px cell padding, hairline row rules only.
- **Header:** 12px medium label, muted, no fill. Sort indicators are 16px line icons.
- **Toolbar:** sits above the table, never inside the header row. Search, filter, column, and create actions use outline and ghost buttons only.
- **Empty state:** one line of body text plus one primary action. No illustration.

### Charts
- **Series:** data-1 through data-5 in order. Series 1 is electric indigo, series 2 is the lighter indigo, and later series step in lightness, never in hue.
- **Area fill:** vertical gradient from 60% opacity at the top to 10% at the baseline.
- **Axes:** no axis lines, no tick marks. 12px muted labels, horizontal grid lines only at the hairline token.

## Do's and Don'ts

### Do:
- **Do** use electric indigo for exactly one primary action per view.
- **Do** use the `font-heading` utility for card titles, sheet headers, and drawer titles so weight stays consistent.
- **Do** use `tabular-nums` on every metric, count, and timestamp.
- **Do** keep card padding at 17.6px and page gutters at 26.4px on desktop.
- **Do** use Indigo Wash for hover and selection on neutral surfaces.
- **Do** give every icon-only button an accessible label and a 35.2px hit area.
- **Do** keep prose at 14px and 70ch or less.

### Don't:
- **Don't** add a second accent hue. Charts step in lightness, not hue.
- **Don't** use drop shadows on cards or inline surfaces. Use the ring.
- **Don't** use 2px borders, decorative dividers, or background fills as separators.
- **Don't** set display type above 30px in product UI. 30px is the KPI ceiling.
- **Don't** put indigo on body text, table headers, or long-form links.
- **Don't** use the danger colour for emphasis. It means error or destruction only.
- **Don't** invent a fifth radius or a second font family.
- **Don't** ship placeholder metrics, fake testimonials, or navigation links without a real destination.
