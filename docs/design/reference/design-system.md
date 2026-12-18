---
name: "o11y — Functional Minimalism"
description: "Calm, high-density, flat tonal gray error tracking interface seasoned with restrained neo-brutalist structure."
---

## Overview

**o11y** is a self-hosted error tracking platform built for developers working under pressure, often late at night. The interface is governed by **functional minimalism**: flat tonal gray surfaces, hairline-separated bands, dense data tables, and exact data set in monospace.

To give the interface tactile clarity and unmistakable hierarchy without visual noise, the system is seasoned with a **pinch of neo-brutalism** under a strict **Dosage Rule**:
- At most **4 static brutalist traits** per screen.
- Never more than **~10% of the surface area**.
- The screen must still read **calm**. When in doubt, use less.

### Allowed Brutalist Seasoning
1. **Primary & Secondary Buttons (Shared Skeleton):** Both share the exact same box (`box-sizing: border-box`, `height: 40px`, `padding-inline: 16px`, `border-width: 2px`, `border-color: ink`, `radius: 3px`, label `14px/600`). Primary = ink fill + `2px` ink border + white text (`#edeef0` fill + `#111113` text in dark mode). Secondary = surface fill + `2px` ink border + ink text. Same box, same border color; only the fill differs. **No shadow at rest**, so neither button is ever taller or heavier than its sibling. Press = translates `2px`, instant, no transition.
   - **Danger Buttons (Destructive Actions):** Always red (`#c33751`), never ink or gray, using the same `40px` / `2px` border / `3px` radius / no-shadow skeleton and `2px` instant press. **Solid danger** (confirm buttons in dialogs): `#c33751` fill + `2px` `#c33751` border + `#ffffff` label in both light and dark modes. **Outline danger** (row-level triggers in tables and forms): surface fill + `2px` `#c33751` border + `#c33751` label in light mode (`#ff9592` in dark mode).
2. **Active Navigation / Active Tab:** Inverted ink fill for active navigation items, or a `3px solid` ink underline block for active tabs.
3. **Fatal Level Chip (Data Screens):** Solid filled block (`#c33751` error red fill, `#ffffff` text, `2px` radius, uppercase monospace). `error`, `warning`, and `info` chips remain soft-tinted.
4. **Table Header Rule (Data Screens):** Table header row closed at the bottom by a `2px solid` ink rule, with labels in uppercase monospace `14px` and `0.04em` tracking.

### Interaction States (Not Counted Toward Dosage)
- **Row hover:** `3px` ink bar on the left edge + sunken surface fill.
- **Focus:** `2px` ink outline with `2px` offset.

### Forbidden Elements (Mandatory Negative Constraints)
- **Never** use neon, yellow, or pink accents, thick borders everywhere, rotated elements, oversized type, stickers, gradients, blurred shadows, emoji, illustrations, or decorative color.
- **Shadows** are **forbidden everywhere** — never on buttons, cards, panels, tables, or inputs.
- **State colors** are used **only** for state (never decoratively); red (`#c33751`) is reserved strictly for error/fatal state and destructive actions, never for decoration or primary actions.

## Colors

Flat tonal gray hierarchy separates canvas, elevated surfaces, and sunken bands without drop shadows. State colors carry strict semantic meaning and are darkened for text whenever the base hue falls below `4.5:1` contrast against light surfaces.

```yaml
colors:
  error: "#c33751"
  on-error: "#ffffff"
  warning: "#e57534"
  success: "#22a96d"
  info: "#3376e5"
  light:
    canvas: "#f8f9fa"
    on-canvas: "#25272d"
    surface: "#ffffff"
    on-surface: "#25272d"
    sunken: "#e4e8ec"
    on-sunken: "#25272d"
    hairline: "#d3d9df"
    control-border: "#25272d"
    primary: "#25272d"
    on-primary: "#ffffff"
    ink: "#25272d"
    muted: "#687278"
    error-bg: "#fbecee"
    error-text: "#a8243d"
    warning-bg: "#fef1e8"
    warning-text: "#9e410b"
    success-bg: "#eaf7f1"
    success-text: "#157348"
    info-bg: "#ebf2fc"
    info-text: "#1e5bc6"
  dark:
    canvas: "#111113"
    on-canvas: "#edeef0"
    surface: "#18191b"
    on-surface: "#edeef0"
    sunken: "#212225"
    on-sunken: "#edeef0"
    hairline: "#363a3f"
    control-border: "#edeef0"
    primary: "#edeef0"
    on-primary: "#111113"
    ink: "#edeef0"
    muted: "#b0b4ba"
    error-bg: "#34151b"
    error-text: "#ff9592"
    warning-bg: "#331e12"
    warning-text: "#f7a474"
    success-bg: "#112b20"
    success-text: "#5dd49d"
    info-bg: "#14223b"
    info-text: "#82b1ff"
```

## Typography

**Google Sans** handles all UI prose, navigation, headings, and labels. **Google Sans Code** is reserved strictly for exact data: severity levels, culprits, event counts, timestamps, releases/versions, IDs, ingest keys, stack traces, and code snippets. **Minimum font size is `14px` everywhere** to ensure effortless legibility under pressure and WCAG 2.2 AA compliance.

```yaml
typography:
  headline-lg:
    fontFamily: "Google Sans"
    fontSize: 22px
    fontWeight: 600
    lineHeight: 28px
    letterSpacing: -0.2px
  title-lg:
    fontFamily: "Google Sans"
    fontSize: 18px
    fontWeight: 600
    lineHeight: 24px
  title-md:
    fontFamily: "Google Sans"
    fontSize: 16px
    fontWeight: 600
    lineHeight: 22px
  body-md:
    fontFamily: "Google Sans"
    fontSize: 14px
    fontWeight: 400
    lineHeight: 20px
  label-md:
    fontFamily: "Google Sans"
    fontSize: 14px
    fontWeight: 500
    lineHeight: 20px
  mono-md:
    fontFamily: "Google Sans Code"
    fontSize: 14px
    fontWeight: 400
    lineHeight: 20px
  mono-strong:
    fontFamily: "Google Sans Code"
    fontSize: 14px
    fontWeight: 600
    lineHeight: 20px
  mono-label:
    fontFamily: "Google Sans Code"
    fontSize: 14px
    fontWeight: 600
    lineHeight: 18px
    letterSpacing: 0.56px
```

## Layout & Spacing

A fluid full-width application shell with a `1px` hairline-separated top bar, horizontal filter/summary bands, and a primary bordered data table. Interactive controls (buttons, inputs, selects, tabs) are `40px` high (`h-10`) for reliable hit targets. Copy and column widths must accommodate up to 30% text expansion (e.g., Spanish localization) without clipping or layout breakage.

```yaml
spacing:
  unit-1: 4px
  unit-2: 8px
  unit-3: 12px
  unit-4: 16px
  unit-5: 20px
  unit-6: 24px
  unit-8: 32px
  control-h: 40px
```

## Elevation & Depth

Flat tonal gray layers (`canvas` → `surface` → `sunken`) paired with `1px` hairline dividers (`#d3d9df` light / `#363a3f` dark) define all structural bands and table dividers. Interactive controls use ink borders (`#25272d` light / `#edeef0` dark): `1px` on inputs and selects, `2px` on primary and secondary buttons. Shadows are strictly forbidden everywhere.

## Shapes

Crisp, technical corners with a `3px` radius across buttons, inputs, cards, and table containers. The `fatal` level chip uses `2px` radius. Circular geometry (`9999px`) is used solely for the `8px` realtime stream status indicator dot.

```yaml
rounded:
  chip: 2px
  DEFAULT: 3px
  sm: 3px
  md: 3px
  full: 9999px
```

## Motion & Micro-interaction

Motion is instantaneous and mechanical. The primary button depresses `2px` on active press with zero blur and zero bounce. Row hover and focus outlines appear immediately so the UI feels responsive during incident triage.

```yaml
motion:
  press:
    duration: 50ms
    delay: 0ms
    timingFunction: linear
  state-change:
    duration: 100ms
    delay: 0ms
    timingFunction: ease-out
```

## Voice & Content Strategy

- **Tone:** Direct, calm, factual, and free of marketing fluff or urgency theatre.
- **Logo & Wordmark:** Two single-color SVG assets that always take the theme's ink (`#25272d` light / `#edeef0` dark)—never colored, never with shadows, gradients, or outlines, and never stretched or rotated. **Primary wordmark** (`o11y`, `viewBox="0 0 39 21"`): replaces plain text `"o11y"` in logo positions (`21px` high / `39×21` at 1:1 in the top bar; `42px` high / `78×42` at 2:1 on Sign in; `21px` minimum height; at least `8px` clear space). **Compact mark** (`o11`, `viewBox="0 0 32 32"`): only where the wordmark does not fit (favicon, app icon, collapsed mobile bar).
- **Vocabulary (Strict):** Use **Event**, **Issue**, **Breadcrumb**, **Release**, **Environment**, **Project**, **Ingest Key**, **Admin**, **Regression**, **Realtime stream**. Never use *ticket*, *incident*, *fingerprint*, or *API key*. Never include competitor names or fake customer brands.
- **Localization Resilience:** Keep button labels and table headers concise and allow flex/grid containers to wrap or breathe so 30% longer Spanish copy fits cleanly.

## Components

Component implementations live as individual HTML sticker sheet files in
`components/`. Each file contains the canonical, styled HTML components with
`<!-- COMPONENT: name -->` comment markers. Read each file before use.

- **Button** → `@components/button.html` — `button-primary`, `button-icon`, `button-with-icon`
- **Chip** → `@components/chip.html` — `chip-action`, `chip-input`, `chip-with-icon`
- **Table** → `@components/table.html` — `table-standard`, `table-interactive`, `table-selectable`
- **Tabs** → `@components/tabs.html` — `tabs-horizontal`, `tabs-with-icon`
- **Typography** → `@components/typography.html` — `typography-display`, `typography-body`, `typography-label`
