---
name: o11y
description: Self-hosted error tracking UI; a calm instrument for triage.
colors:
  canvas: "light-dark(oklch(0.972 0.004 95), oklch(0.152 0.004 286))"
  panel: "light-dark(oklch(0.991 0.002 95), oklch(0.184 0.005 286))"
  sunken: "light-dark(oklch(0.944 0.005 95), oklch(0.128 0.004 286))"
  hover: "light-dark(oklch(0.93 0.006 95), oklch(0.225 0.006 286))"
  line: "light-dark(oklch(0.888 0.006 95), oklch(0.27 0.006 286))"
  line-strong: "light-dark(oklch(0.8 0.008 95), oklch(0.37 0.008 286))"
  line-control: "light-dark(oklch(0.62 0.01 286), oklch(0.54 0.01 286))"
  ink: "light-dark(oklch(0.218 0.006 286), oklch(0.955 0.003 286))"
  ink-muted: "light-dark(oklch(0.45 0.01 286), oklch(0.72 0.01 286))"
  ink-faint: "light-dark(oklch(0.52 0.01 286), oklch(0.62 0.01 286))"
  ink-inverse: "light-dark(oklch(0.972 0.004 95), oklch(0.152 0.004 286))"
  brand: "light-dark(oklch(0.58 0.15 120), oklch(0.91 0.16 112))"
  highlight: "light-dark(oklch(0.92 0.12 112 / 0.55), oklch(0.91 0.16 112 / 0.16))"
  ring: "light-dark(oklch(0.218 0.006 286), oklch(0.91 0.16 112))"
  fatal: "light-dark(oklch(0.5 0.2 18), oklch(0.72 0.17 15))"
  error: "light-dark(oklch(0.55 0.2 27), oklch(0.7 0.18 27))"
  warning: "light-dark(oklch(0.56 0.13 65), oklch(0.8 0.14 75))"
  success: "light-dark(oklch(0.52 0.12 155), oklch(0.75 0.14 155))"
  info: "light-dark(oklch(0.52 0.13 250), oklch(0.74 0.11 250))"
typography:
  headline:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: "1.75rem"
    letterSpacing: "-0.015em"
    fontFeature: "'cv11', 'ss01'"
  title:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 600
    lineHeight: "1.5rem"
    letterSpacing: "-0.01em"
    fontFeature: "'cv11', 'ss01'"
  body:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: "1.25rem"
    fontFeature: "'cv11', 'ss01'"
  label:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: "1.25rem"
    fontFeature: "'cv11', 'ss01'"
  data:
    fontFamily: "JetBrains Mono Variable, ui-monospace, monospace"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: "1.25rem"
    fontFeature: "'zero', 'tnum'"
  wordmark:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 600
    letterSpacing: "-0.02em"
    fontFeature: "'cv11', 'ss01'"
rounded:
  control: "4px"
  panel: "6px"
  dot: "9999px"
spacing:
  gap-tight: "6px"
  control-x: "10px"
  cell-y: "10px"
  cell-x: "12px"
  stack: "12px"
  gutter: "20px"
  section: "24px"
components:
  button:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "0 12px"
    height: "32px"
  button-hover:
    backgroundColor: "{colors.hover}"
  button-primary:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.ink-inverse}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "0 12px"
    height: "32px"
  input:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    padding: "0 10px"
    height: "32px"
  select:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    padding: "0 32px 0 10px"
    height: "32px"
  nav-link:
    textColor: "{colors.ink-muted}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    padding: "6px 10px"
  nav-link-current:
    backgroundColor: "{colors.hover}"
    textColor: "{colors.ink}"
  tab:
    textColor: "{colors.ink-muted}"
    typography: "{typography.label}"
    padding: "0 10px"
    height: "36px"
  tab-selected:
    textColor: "{colors.ink}"
  count-chip:
    backgroundColor: "{colors.hover}"
    textColor: "{colors.ink-muted}"
    typography: "{typography.data}"
    rounded: "{rounded.control}"
    padding: "0 6px"
  level-fatal:
    textColor: "{colors.fatal}"
    typography: "{typography.data}"
    rounded: "{rounded.control}"
    padding: "0 6px"
  level-error:
    textColor: "{colors.error}"
    typography: "{typography.data}"
  level-warning:
    textColor: "{colors.warning}"
    typography: "{typography.data}"
  mark-new:
    textColor: "{colors.ink-muted}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "0 6px"
  mark-regression:
    textColor: "{colors.error}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "0 6px"
  table-panel:
    backgroundColor: "{colors.panel}"
    rounded: "{rounded.panel}"
  table-cell:
    typography: "{typography.body}"
    padding: "10px 12px"
  alert:
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    padding: "8px 12px"
---

# Design System: o11y

## Overview

**Creative North Star: "The Calm Instrument"**

o11y is read during incidents, often at night and under pressure. The interface behaves like a well-made instrument: zinc neutrals, hairline rules, dense tables, and data set exactly in a monospace face. Color appears only where it carries a state. Nothing is decorated, and the screen does not move unless something actually changed.

Dark mode was designed first; light mode is its warm-paper counterpart. Both come from one set of `light-dark()` tokens, so the theme follows `prefers-color-scheme` by default. Setting `data-theme="light"` or `data-theme="dark"` on `<html>` pins one mode. There is no theme toggle yet. The system rejects the dashboard-card grid and the neon-on-black "observability" look.

Stack: Tailwind CSS v4 configured CSS-first (`@theme inline` in `ui/src/lib/assets/css/main.css`, no config file, `@tailwindcss/vite`). Every token is exposed as a utility (`bg-panel`, `text-ink-muted`, `border-line-control`, `rounded-control`). Bits UI is the only headless component library and is in use (the Issue tabs are Bits UI `Tabs`, wrapped as o11y's `Tabs` in `ui/src/lib/components/ui/`); overlays, menus, popovers and comboboxes are built on it and styled with these tokens. Fonts are self-hosted through `@fontsource-variable` because the product must not depend on external services.

**Key Characteristics:**
- Zinc neutrals with no pure black or pure white: a dark canvas near oklch 0.15 and a warm light canvas near oklch 0.97.
- The accent is ink itself: primary actions use inverted ink, not a hue.
- Lime appears only as a signal (live dot, dark focus ring, selection, change flash).
- Inter for the interface, JetBrains Mono only for data.
- text-sm (0.875rem) is the floor: nothing on screen is smaller.
- 32px controls at 4px radius, 6px panels, 1px lines, no shadows.

## Colors

The palette is a near-monochrome zinc scale with one lime signal and five reserved state hues. Every token is a `light-dark()` pair (light value first, dark value second).

### Primary
- **Ink** (`ink`): the primary text color, and the fill of the primary action (submit buttons invert to ink on `ink-inverse`). The light-mode focus ring uses it too.
- **Signal Lime** (`brand`): the live-connection dot and the text caret. As `ring` in dark mode, it is the focus outline. Its translucent form, `highlight`, is used for text selection and the one-shot change flash.

### Neutral
- **Canvas** (`canvas`): the page background, warm in light mode and zinc in dark mode.
- **Panel** (`panel`): bordered surfaces that hold data (the table panel, inputs, selects, buttons).
- **Sunken** (`sunken`): recessed wells such as `<pre>` blocks.
- **Hover Wash** (`hover`): hover fill, the current nav item, and the count chips.
- **Hairline** (`line`) and **Strong Hairline** (`line-strong`): dividers, table rules, panel borders. The strong variant is for button borders, the New mark, link underlines and the scrollbar thumb.
- **Control Line** (`line-control`): the border of inputs, selects and textareas, tuned to at least 3:1 against `panel` and `canvas` (WCAG 1.4.11). On hover it steps to `ink-muted`.
- **Muted Ink** (`ink-muted`) and **Faint Ink** (`ink-faint`): secondary text (labels, culprits, timestamps, project names, select chevrons) and tertiary metadata (the version string).

### State
- **Fatal**, **Error**, **Warning**, **Success**, **Info**: used only for states. In the build: Issue levels (fatal, error, warning), the Regression mark and field errors (error), alerts (error at 10% fill and 40% border), and the reconnecting dot (warning).

### Named Rules
**The Meaning-Only Color Rule.** A hue on screen must name a state. Red, amber, green and blue are reserved for fatal/error, warning, success and info. Never use them for decoration, categories or emphasis.

**The Lime Is a Signal Rule.** `brand` appears only in the live dot, the caret, the dark focus ring, selection and the change flash. It never fills a button, a heading or a background.

**The No Pure Extremes Rule.** The canvas is never `#000` or `#fff`. Use `canvas`, `panel` and `sunken`.

**The Visible Control Rule.** Form-control borders use `line-control`, never `line` or `line-strong`, so every input and select keeps 3:1 against its surroundings in both schemes.

## Typography

**Body Font:** Inter Variable (with ui-sans-serif, system-ui), with features `cv11` and `ss01`
**Data Font:** JetBrains Mono Variable (with ui-monospace), with features `zero` and tabular numerals

**Character:** a neutral, compact UI sans paired with a mono that marks exact values. The split between the two faces tells the reader what is interface and what is data.

### Hierarchy
- **Headline** (600, 1.125rem, -0.015em): page titles (`h1`), balanced wrap. The largest size in the app.
- **Title** (600, 1rem, -0.01em): section titles (`h2`). `h3` is 600 at body size.
- **Body** (400, 0.875rem/1.25rem): the base and the minimum size; table cells, controls, links, count line, live status, field errors.
- **Label** (500, 0.875rem): field labels and table headers (muted, sentence case), buttons, tabs, marks.
- **Data** (mono, 0.875rem, tabular): Issue levels (lowercase), culprits, event and user counts, tab counts, timestamps (`<time>`), the version string, code.
- **Wordmark** (Inter 600, 1rem, -0.02em; 1.125rem on the auth screen): "o11y", always lowercase. There is no logo.

### Named Rules
**The text-sm Floor Rule.** Never use text-xs or any size below text-sm (0.875rem / 14px). text-sm is the minimum for every element.

**The Mono Means Data Rule.** JetBrains Mono is used only for values read exactly: levels, culprits, counts, timestamps, versions, code. No exceptions: the wordmark, labels, headers and navigation stay in Inter.

**The One Size Rule.** The interface is set at 0.875rem. Hierarchy comes from weight and color (ink, muted, faint), not from smaller sizes or uppercase. Nothing goes above 1.125rem.

## Layout

The app shell has a sticky 48px top bar (`sm` and up) over a centered container (max 1536px, 20px gutters, 24px top padding). The bar holds the wordmark, the primary nav, and right-aligned metadata (version from `lg`), the language select and sign out. Below `sm`, the nav wraps to a full-width, horizontally scrolling second row.

Pages are a single column of bands separated by hairlines rather than cards: the title row with its status, then a tab strip and filters sharing one bottom rule, then a count line, then one bordered panel holding a dense table. The title column takes the remaining width. Below `sm`, the filters take a full-width row of their own.

Below `md`, the Issue table becomes a stacked list inside the same panel: the header row hides, each row wraps with the title (and its marks and culprit) first on a full line, then level, project, the event count (labelled "Events") and last seen. Users and first seen hide. Rows keep the hairline between them.

The spacing rhythm is small and regular: 6px inside clusters, 10–12px for cell and control padding, 12px between stacked bands, 20px between the page title and its content. The auth screens center a single 384px column on the canvas, with the language select pinned top right.

## Elevation & Depth

The system is flat: there are no shadows. Depth comes from tonal steps (`sunken` < `canvas` < `panel`) and 1px hairlines. The one translucent material is the sticky header: canvas at 90% with a small backdrop blur, so rows scrolling underneath stay faintly legible.

### Named Rules
**The Hairline, Not Shadow Rule.** Separate surfaces with a 1px `line` border or a tonal step, never with `box-shadow`. Overlays built on Bits UI use a `line-strong` border on `panel`.

## Shapes

Corners are barely rounded: 4px (`rounded-control`) for buttons, inputs, selects, chips, marks and alerts, and 6px (`rounded-panel`) for panels, `<pre>` and empty states. Status dots are the only full circles (6px). Tabs are square, with a 2px ink underline. Empty states use a dashed hairline border.

## Components

Reusable UI components live in `ui/src/lib/components/ui/`. Each one owns its styling through Tailwind token utilities and takes a `class` prop to add layout, so pages never restyle them inline.

### Buttons
Quiet, outlined, and the same height as inputs.
- **Default:** panel fill, `line-strong` border, ink text, 500 weight, 32px high, 12px horizontal padding. Hover fills with `hover`.
- **Primary:** every `type="submit"` button inverts to ink fill with `ink-inverse` text. Hover drops to 90% opacity. There is one primary per form.
- **Size:** one height only, 32px, chrome actions included (sign out).
- **Disabled:** 50% opacity, not-allowed cursor.
- **Transitions:** colors over 150ms.

### Inputs / Fields
`Input` (`ui/input/`) wraps Bits UI `Input.Root`, carries the whole style and spreads every other attribute. `Field` wraps it with the label, the error message and `aria-describedby`.
- **Style:** 32px high, panel fill, `line-control` border, 4px radius, 10px padding. The label (0.875rem, 500, muted) sits 6px above.
- **Hover:** the border steps to `ink-muted`.
- **Focus:** the global ring (2px outline at 2px offset, ink in light, lime in dark).
- **Error:** `aria-invalid` sets an `error` border, with the message below in error color at 0.875rem.
- **Disabled:** 60% opacity.

### Selects
Native `<select>` with the input metrics, `appearance: none`, 32px right padding, and a 12px stroked chevron drawn as an SVG `--chevron` custom property, sitting 10px from the right edge. The chevron is colored per scheme in `ink-muted` tones (an image cannot use `light-dark()`, so it switches through `prefers-color-scheme` and `data-theme`). Future comboboxes use Bits UI with the same metrics.

### Navigation
- **Top nav links:** no underline, muted ink, 4px radius, 6px by 10px padding. Hover and `aria-current="page"` both get the `hover` wash with ink text.
- **Tabs:** `Tabs` (`ui/tabs/`: `Root`, `List`, `Trigger`, `Content`) wraps Bits UI `Tabs` and sits on the band's bottom rule. Each trigger is 36px, transparent and muted, with 8px padding below `sm` and 10px from `sm` up. The active trigger (`data-state="active"`) gets ink text and a 2px ink bottom border. `Trigger` takes an optional formatted `count`, shown as a mono chip on the `hover` wash. The tab strip scrolls horizontally when it does not fit, and the content panel offsets its focus ring by 4px.

### Data Table (signature)
- One bordered panel (6px, `line`, `panel` fill), horizontally scrollable at `md` and up.
- **Headers:** 0.875rem, 500, muted, sentence case, with a hairline below.
- **Rows:** 10px by 12px cells, baseline-aligned, hairline between rows and none after the last row. Hover is a 60% `hover` wash. Numbers are right-aligned mono with tabular figures.
- **Level cell:** a 6px dot in `currentColor` plus the lowercase mono level. Error and warning are plain colored text at 500. Fatal is the loudest level: a tinted chip with a `fatal` 50% border, `fatal` 15% fill, 600 weight and 6px padding.
- **Title cell:** an ink link at 500 weight with no underline, underlined on hover. Marks follow it inline. The mono culprit sits below in muted ink, truncated.
- **Live change flash:** a row whose data changed flashes `highlight` once and fades out over 1.6s with `cubic-bezier(0.16, 1, 0.3, 1)`. Under reduced motion the flash switches off in one step.

### Marks
Small outlined tags at 0.875rem, 500 weight, 4px radius, 6px padding. **New** is muted with a `line-strong` border. **Regression** uses error text with a border at 40% error.

### Live Status
A static 6px dot next to the page title, with muted 0.875rem text. The dot is lime while connected and `warning` while reconnecting. It does not pulse. It is a `role="status"` live region.

### Alerts
`role="alert"` gets a 4px box with error at 10% fill, error at 40% border, ink text, and 8px by 12px padding.

### Links
Inline links are underlined with a `line-strong` decoration at a 3px offset, and the underline turns ink on hover.

## Do's and Don'ts

### Do:
- **Do** use text-sm (0.875rem / 14px) as the minimum size for every element.
- **Do** take every color from the tokens (`bg-panel`, `text-ink-muted`, `border-line-control`), and add new ones as `light-dark()` pairs in `main.css`, mapped through `@theme inline`.
- **Do** design the dark value first, then tune its warm light counterpart.
- **Do** set counts, timestamps, levels, culprits, IDs and versions in JetBrains Mono with tabular figures.
- **Do** keep every control at 32px with 4px radius, and panels at 6px with a 1px `line` border.
- **Do** border inputs, selects and textareas with `line-control` so they hold 3:1 contrast.
- **Do** build tabs, overlays, menus, popovers and comboboxes on Bits UI, styled with these tokens: `panel` fill, `line-strong` border, no shadow.
- **Do** stack table rows below `md` and hide secondary columns instead of forcing horizontal scroll on a phone.
- **Do** honor `prefers-reduced-motion`: flashes resolve in one step.
- **Do** leave room for longer translations: let labels wrap or the row scroll instead of truncating actions.

### Don't:
- **Don't** use text-xs or any size below text-sm (0.875rem / 14px). text-sm is the minimum for every element.
- **Don't** uppercase labels, headers or levels; hierarchy comes from weight and color.
- **Don't** use JetBrains Mono for anything that is not data, including the wordmark.
- **Don't** make controls shorter than 32px.
- **Don't** animate status indicators; the live dot is static.
- **Don't** use `box-shadow` for elevation; use a hairline or a tonal step.
- **Don't** use red, amber, green or blue for anything that is not a state.
- **Don't** use lime outside the live dot, the caret, the dark focus ring, selection and the change flash.
- **Don't** use pure `#000` or `#fff` surfaces.
- **Don't** put Issues or metrics in a grid of cards; a list of Issues is a table.
- **Don't** load fonts, icons or scripts from external services.
- **Don't** add another CSS framework or component library besides Tailwind and Bits UI.
