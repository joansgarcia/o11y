---
name: o11y
description: Self-hosted error tracking UI; a calm instrument for triage with a pinch of structural brutalism.
colors:
  canvas: "light-dark(oklch(0.982 0.002 248), oklch(0.179 0.004 286))"
  panel: "light-dark(oklch(0.995 0.001 248), oklch(0.213 0.004 264))"
  sunken: "light-dark(oklch(0.929 0.007 248), oklch(0.252 0.006 271))"
  line: "light-dark(oklch(0.882 0.011 248), oklch(0.347 0.01 254))"
  ink: "light-dark(oklch(0.273 0.011 271), oklch(0.949 0.003 265))"
  ink-muted: "light-dark(oklch(0.5 0.015 234), oklch(0.769 0.01 258))"
  ink-inverse: "light-dark(oklch(0.995 0.001 248), oklch(0.179 0.004 286))"
  error: "oklch(0.553 0.176 15)"
  on-error: "oklch(0.995 0.001 248)"
  error-wash: "light-dark(oklch(0.955 0.016 8), oklch(0.244 0.05 9))"
  error-text: "light-dark(oklch(0.484 0.167 16), oklch(0.78 0.128 22))"
  warning: "light-dark(oklch(0.62 0.159 48), oklch(0.681 0.159 48))"
  warning-wash: "light-dark(oklch(0.966 0.019 57), oklch(0.259 0.039 50))"
  warning-text: "light-dark(oklch(0.494 0.137 44), oklch(0.79 0.117 50))"
  success: "light-dark(oklch(0.6 0.143 158), oklch(0.651 0.143 158))"
  success-wash: "light-dark(oklch(0.965 0.016 167), oklch(0.264 0.039 164))"
  success-text: "light-dark(oklch(0.492 0.108 158), oklch(0.787 0.135 161))"
  info: "oklch(0.584 0.182 260)"
  info-wash: "light-dark(oklch(0.959 0.015 257), oklch(0.253 0.051 261))"
  info-text: "light-dark(oklch(0.498 0.178 261), oklch(0.759 0.124 260))"
typography:
  display:
    fontFamily: "Google Sans"
    fontSize: "2rem"
    fontWeight: 600
    lineHeight: "2rem"
    letterSpacing: "-0.02em"
  headline:
    fontFamily: "Google Sans"
    fontSize: "1.375rem"
    fontWeight: 600
    lineHeight: "1.75rem"
    letterSpacing: "-0.009em"
  title:
    fontFamily: "Google Sans"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: "1.5rem"
  subtitle:
    fontFamily: "Google Sans"
    fontSize: "1rem"
    fontWeight: 600
    lineHeight: "1.375rem"
  body:
    fontFamily: "Google Sans"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: "1.25rem"
  label:
    fontFamily: "Google Sans"
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: "1.25rem"
  button:
    fontFamily: "Google Sans"
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: "1.25rem"
  data:
    fontFamily: "Google Sans Code"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: "1.25rem"
    fontFeature: "'zero', 'tnum'"
  data-strong:
    fontFamily: "Google Sans Code"
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: "1.25rem"
    fontFeature: "'zero', 'tnum'"
rounded:
  chip: "2px"
  control: "3px"
  panel: "3px"
  dot: "9999px"
spacing:
  unit-1: "4px"
  unit-2: "8px"
  unit-3: "12px"
  unit-4: "16px"
  unit-5: "20px"
  unit-6: "24px"
  unit-8: "32px"
  control: "40px"
  bar: "60px"
  dot: "8px"
motion:
  state: "100ms ease-out"
  press: "instant, 2px translate"
components:
  button:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    typography: "{typography.button}"
    rounded: "{rounded.control}"
    padding: "0 16px"
    height: "40px"
    border: "2px solid {colors.ink}"
  button-primary:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.ink-inverse}"
  button-danger:
    backgroundColor: "{colors.error}"
    textColor: "{colors.on-error}"
    border: "2px solid {colors.error}"
  button-danger-outline:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.error-text}"
    border: "2px solid {colors.error}"
  input:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    padding: "0 12px"
    height: "40px"
    border: "1px solid {colors.ink}"
  select:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    padding: "0 32px 0 12px"
    height: "40px"
    border: "1px solid {colors.ink}"
  nav-link:
    textColor: "{colors.ink-muted}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "0 12px"
    height: "40px"
  nav-link-current:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.ink-inverse}"
  tab:
    textColor: "{colors.ink-muted}"
    typography: "{typography.label}"
    height: "40px"
    border-bottom: "3px solid transparent"
  tab-selected:
    textColor: "{colors.ink}"
    border-bottom: "3px solid {colors.ink}"
  chip-fatal:
    backgroundColor: "{colors.error}"
    textColor: "{colors.on-error}"
    typography: "{typography.data-strong}"
    rounded: "{rounded.chip}"
    padding: "2px 8px"
  chip-error:
    backgroundColor: "{colors.error-wash}"
    textColor: "{colors.error-text}"
    typography: "{typography.data}"
    rounded: "{rounded.chip}"
    padding: "2px 8px"
  table-panel:
    backgroundColor: "{colors.panel}"
    rounded: "{rounded.panel}"
    border: "1px solid {colors.line}"
  table-head:
    textColor: "{colors.ink-muted}"
    typography: "{typography.label}"
    padding: "12px 16px"
    border-bottom: "2px solid {colors.ink}"
  table-cell:
    typography: "{typography.body}"
    padding: "12px 16px"
    border-bottom: "1px solid {colors.line}"
  alert:
    backgroundColor: "{colors.error-wash}"
    textColor: "{colors.error-text}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    padding: "8px 12px"
    border: "1px solid {colors.error}"
---

# Design System: o11y

## Overview

**Creative North Star: "Functional Minimalism"**

o11y is read during incidents, often at night and under pressure. The interface behaves like a well-made instrument: flat tonal gray surfaces, hairline-separated bands, dense tables, and exact data set in a monospace face. Color appears only where it carries a state. Nothing is decorated, and the screen does not move unless something actually changed.

Dark and light come from one set of `light-dark()` tokens, so the theme follows `prefers-color-scheme` by default. Setting `data-theme="light"` or `data-theme="dark"` on `<html>` pins one mode. There is no theme toggle yet. The system rejects the dashboard-card grid and the neon-on-black "observability" look.

A pinch of structural brutalism gives hierarchy without noise, under a **Dosage Rule**: at most four static traits per screen, never more than about 10% of the surface, and the screen must still read calm. When in doubt, use less. The allowed traits are listed under Brutalist Seasoning.

Stack: Tailwind CSS v4 configured CSS-first (`@theme inline` in `ui/src/lib/assets/css/main.css`, no config file, `@tailwindcss/vite`). Every token is a utility (`bg-panel`, `text-ink-muted`, `border-ink`, `rounded-control`, `h-control`). Bits UI is the only headless component library; overlays, menus, tabs and comboboxes are built on it and styled with these tokens. Fonts are self-hosted under `/assets/`; nothing loads from an external service.

**Key Characteristics:**

- Flat tonal grays, no pure black or pure white: canvas, panel and sunken are steps of one scale.
- The accent is ink itself: primary actions invert to ink fill, not a hue.
- Color is only for state. Red also marks every destructive action.
- Controls are ink-bordered: 2px on buttons, 1px on inputs and selects. The soft gray `line` is only for structure.
- 40px controls at 3px radius, 2px chips, no shadows anywhere.
- Google Sans for the interface, Google Sans Code only for exact data. 14px is the floor.

## Colors

Every token is a `light-dark()` pair (light first, dark second) unless it is the same in both modes. Names are semantic; there are no numbered scales. Add new tokens as pairs in `main.css`, mapped through `@theme inline`; the theme resets Tailwind's default palette, so only these colors exist.

### Neutral

- **Canvas** (`canvas`): the page background.
- **Panel** (`panel`): surfaces that hold content and controls: the top bar, tables, inputs, selects, secondary buttons, dialogs.
- **Sunken** (`sunken`): the one interaction and recess fill: row and nav hover, secondary-button hover, `<pre>` blocks, the change flash. In dark mode it is a step lighter than panel, in light mode a step darker.
- **Hairline** (`line`): structure only: band bottoms, row dividers, panel outlines, the empty-state border. Never a control border.
- **Ink** (`ink`): text, the primary fill, control borders, the focus outline, the table-header rule, the active tab underline and the active nav fill.
- **Muted Ink** (`ink-muted`): secondary text, table headers, link underlines, select chevrons. It holds 4.5:1 on canvas, panel and sunken in both modes.
- **Inverse Ink** (`ink-inverse`): text on an ink fill.

### State

Each state has a solid (`error`, `warning`, `success`, `info`), a tinted background (`*-wash`) and an AA text color (`*-text`). Use the solid for dots, borders and filled chips; use `*-text` on `*-wash` or on panel for text.

- **Error** is red and covers error and fatal levels, field errors, the Regression mark, alerts, and every destructive action. `on-error` is the label color on a solid error fill.
- **Warning**: the reconnecting dot and warning levels. **Success**: the live dot. **Info**: info levels.

### Named Rules

**The Meaning-Only Color Rule.** A hue on screen must name a state or a destructive action. Never use color for decoration, categories or emphasis. There is no brand color.

**The Ink Border Rule.** Buttons, inputs and selects are bordered in `ink`. Never `line` on a control.

**The No Pure Extremes Rule.** Surfaces are never `#000` or `#fff`; use `canvas`, `panel` and `sunken`.

**The Destructive Is Red Rule.** Solid red confirms a destructive action in a dialog. Red outline marks a destructive trigger in a row or form. Never ink or gray for these.

## Typography

**Interface:** Google Sans 400/500/600, a variable woff2 (latin and latin-ext), self-hosted.
**Data:** Google Sans Code 400/600, a variable woff2 (latin and latin-ext), self-hosted, with features `zero` and tabular numerals.
Both files live in `ui/src/lib/assets/fonts/` with their SIL OFL 1.1 license next to them, are declared in `fonts.css` with `font-display: swap`, and are emitted under `/assets/` by the build.

### Hierarchy

- **Display** (600, 2rem/2rem, -0.02em, `text-display`): reserved for a hero-size title. The logo is an SVG, never set in this size.
- **Headline** (600, 1.375rem/1.75rem, -0.009em, `text-headline`): page titles (`h1`), balanced wrap. The largest size in the app.
- **Title** (600, 1.125rem/1.5rem, `text-lg`): section titles (`h2`).
- **Subtitle** (600, 1rem/1.375rem, `text-base`): `h3` and dialog titles.
- **Body** (400, 0.875rem/1.25rem, `text-sm`): the base and the minimum size.
- **Label** (500, 0.875rem): field labels, table headers, nav links, tabs, marks.
- **Button** (600, 0.875rem): button labels.
- **Data** (mono 400, 0.875rem, tabular): levels, culprits, event and user counts, timestamps, releases, IDs, Ingest Keys, stack traces and code. **Data strong** is the same at 600 for primary figures.

### Named Rules

**The 14px Floor Rule.** Nothing is smaller than 0.875rem. The theme removes `text-xs` and every size above `text-lg`, `text-headline` and `text-display`.

**The Mono Means Data Rule.** The monospace face is for values read exactly. Labels, headers, navigation, buttons and prose stay in the sans face. The logo is an SVG, not text, so no typeface applies to it. Inputs and selects are sans by default; add mono through `class` only where the value is data (an Ingest Key, a project slug, an environment).

**The Sentence Case Rule.** No uppercase labels, headers or levels. Hierarchy comes from weight, size and color.

## Logo

The logo is an SVG, not text. Never retype "o11y" in a typeface to stand in for it. The files, usage and clear-space rules live in [`docs/brand/`](docs/brand/README.md).

- **Wordmark** (viewBox 39x21): the default logo. The app implements it as an inline SVG in `ui/src/lib/components/ui/logo/Logo.svelte`, a copy so Svelte processes it; `docs/brand/o11y-wordmark.svg` is only the reference. It uses `currentColor`, so in the app it takes `ink` and flips with the scheme. 21px high in the top bar, 42px high on the auth screens, never below 21px; minimum clear space 8px on every side.
- **Compact mark** (viewBox 32x32; reference `docs/brand/o11y-mark.svg`, the app's copy is `ui/static/assets/favicon.svg`): only where the wordmark does not fit: the favicon and app icons.
- **Color:** `ink` on light surfaces, `ink` on dark surfaces (`#25272d` and `#edeef0` outside the app). Never a state color, a gradient or a shadow. Never stretched, rotated or recolored per screen.

## Layout & Spacing

The shell is a sticky top bar (minimum 60px) over fluid bands up to 1440px (`max-w-page`) with 24px gutters. The bar holds the wordmark logo, the primary nav and the right-aligned controls. Pages are a column of bands separated by hairlines: the title row, then a tab strip and filters, then a count line, then one bordered panel holding a dense table. The auth screens center a single 384px column (`max-w-auth`).

The scale is the 4px base: 4, 8, 12, 16, 20, 24, 32 (`1`, `2`, `3`, `4`, `5`, `6`, `8`). Controls are 40px (`h-control`): 16px horizontal padding on buttons, 12px on inputs, selects and nav links. Table cells are 12px by 16px. Copy and columns must take up to 30% more text (Spanish) without clipping: let labels wrap or the row scroll.

Below `md`, a table becomes a stacked list inside the same panel: the header row hides, each row wraps with the title first, and secondary columns hide.

## Elevation & Depth

The system is flat. Depth comes from tonal steps (`canvas`, `panel`, `sunken`) and hairlines. Shadows are forbidden everywhere: the theme removes every `shadow-*` and `drop-shadow-*` utility. The top bar is an opaque `panel` with a `line` bottom border, with no blur or translucency. Overlays use a `panel` fill with an `ink` border.

## Shapes

Corners are crisp: 3px (`rounded-control`, `rounded-panel`) for buttons, inputs, selects, tables, panels and alerts; 2px (`rounded-chip`) for chips and marks. The status dot is the only circle, 8px (`size-dot`, `rounded-full`). The theme removes Tailwind's other radii.

## Motion

Motion is mechanical. State changes take 100ms ease-out (the Tailwind default transition is set to this). Pressing a button translates it 2px right and down, instantly, with no transition and no shadow; under `prefers-reduced-motion` the translate is off. The live change flash fades `sunken` over 1.6s and resolves in one step under reduced motion. The status dot pulses (`animate-pulse`) and holds still under reduced motion; no other indicator animates.

## Components

Reusable UI components live in `ui/src/lib/components/ui/`. Each owns its styling through token utilities and takes a `class` prop for layout, so pages never restyle them inline. Until a component exists, the base layer in `main.css` styles the bare element (`button`, `select`, `table`, `th`, `td`, `label`, `[role='alert']`). New work moves these behaviors into components; track progress in the design system issue.

### Buttons

All variants share one box: 40px high, 16px padding, 2px border, 3px radius, label 600, no shadow, so a button is never taller or heavier than its sibling. Only the fill and the colors differ.

- **Primary** (`type="submit"`): `ink` fill, `ink-inverse` label. Hover drops to 90% opacity. One per form.
- **Secondary**: `panel` fill, `ink` border and label. Hover fills with `sunken`.
- **Danger**: solid, `error` fill and border, `on-error` label. For confirm buttons in dialogs.
- **Danger outline**: `panel` fill, `error` border, `error-text` label. For row-level triggers; hover fills with `error-wash`.
- **Pressed:** translate 2px, instant. **Focus:** the global outline. **Disabled:** 50% opacity, not-allowed cursor, no hover or press.

### Inputs / Fields

`Input` (`ui/input/`) wraps Bits UI `Input.Root`, carries the whole style and spreads every other attribute. `Field` wraps it with the label, the error message and `aria-describedby`.

- **Style:** 40px high, `panel` fill, 1px `ink` border, 3px radius, 12px padding, body text. The label (0.875rem, 500, ink) sits 8px above.
- **Focus:** the global outline.
- **Error:** `aria-invalid` makes the border 2px `error`, with the message below in `error-text`.
- **Disabled:** 50% opacity.

### Selects

A native `<select>` with the input metrics, `appearance: none`, 32px right padding, and a 12px stroked chevron set in `ink-muted` tones through the `--chevron` custom property. An image cannot use `light-dark()`, so it switches through `prefers-color-scheme` and `data-theme`. Comboboxes use Bits UI with the same metrics.

### Navigation

- **Nav links:** 40px, 12px padding, 3px radius, label weight, no underline, muted ink. Hover fills with `sunken`. The current page (`aria-current="page"`) inverts: `ink` fill, `ink-inverse` text.
- **Tabs:** `Tabs` (`ui/tabs/`: `Root`, `List`, `Trigger`, `Content`) wraps Bits UI `Tabs` and sits on the band's bottom rule. A trigger is 40px, transparent and muted, with 24px between triggers. The active trigger gets ink text and a 3px ink underline. `Trigger` takes an optional formatted `count`, shown as plain muted mono next to the label. The strip scrolls horizontally when it does not fit.

### Data Table (signature)

- One panel (`panel` fill, 3px radius, 1px `line`), horizontally scrollable from `md`.
- **Header:** label style (500, muted, sentence case), 12px by 16px, closed by a 2px `ink` rule.
- **Rows:** 12px by 16px cells, baseline-aligned, 1px `line` between rows and none after the last. Hover is a `sunken` fill. Numbers are right-aligned mono with tabular figures.
- **Level cell:** a lowercase mono level. Fatal is a solid chip: `error` fill, `on-error` text, 600, 2px radius. Error, warning and info are soft chips: their `*-wash` fill with `*-text`.
- **Title cell:** an ink link at 500 weight, underlined on hover. Marks follow it inline, and the mono culprit sits below in muted ink.
- **Live change flash:** a changed row flashes `sunken` once and fades out.

### Marks and chips

Small tags at 0.875rem, 500 weight, 2px radius, 8px padding. **Regression** uses `error-wash`, `error-text` and an `error` border. **New** is muted with a `line` border.

### Live Status

A pulsing 8px dot next to the page title with muted 0.875rem text: `success` while connected, `warning` while reconnecting. A `role="status"` live region.

### Alerts

`role="alert"` gets a 3px box with `error-wash` fill, `error` border, `error-text` text and 8px by 12px padding.

### Links

Inline links are underlined in `ink-muted` at a 3px offset, and the underline turns ink on hover.

## Screens

Screen compositions (Issues list, Issue detail, Projects, Admins, auth, feedback states) live in `docs/design/screens.md`.

## Brutalist Seasoning

The only allowed static traits, counted toward the Dosage Rule:

1. **Inverted active nav**, or the 3px ink underline on the active tab.
2. **Solid fatal chip.**
3. **2px ink rule under the table header.**
4. **2px focus outline** with a 2px offset, in `ink`.

Buttons share one 2px ink skeleton and are not counted. Never use thick borders everywhere, rotated elements, oversized type, stickers, gradients, blurred shadows or decorative color.

## Do's and Don'ts

### Do:

- **Do** take every color from the tokens and every size from the scale.
- **Do** keep every control at 40px with a 3px radius, chips at 2px.
- **Do** border buttons with a 2px `ink` and inputs and selects with a 1px `ink`.
- **Do** use `line` only to separate bands, rows and panels.
- **Do** keep red for errors, fatal levels and destructive actions.
- **Do** set counts, timestamps, levels, culprits, IDs, releases and keys in the monospace face.
- **Do** build tabs, overlays, menus, popovers and comboboxes on Bits UI.
- **Do** stack table rows below `md` and hide secondary columns instead of forcing horizontal scroll on a phone.
- **Do** honor `prefers-reduced-motion`.

### Don't:

- **Don't** use any size below 0.875rem.
- **Don't** uppercase labels, headers or levels.
- **Don't** use the monospace face for prose, labels, headers or navigation.
- **Don't** use `box-shadow`, blur or translucency for elevation.
- **Don't** use red, amber, green or blue for anything that is not a state or a destructive action.
- **Don't** use pure `#000` or `#fff` surfaces.
- **Don't** put Issues or metrics in a grid of cards; a list of Issues is a table.
- **Don't** animate status indicators.
- **Don't** load fonts, icons or scripts from external services.
- **Don't** add another CSS framework or component library besides Tailwind and Bits UI.
