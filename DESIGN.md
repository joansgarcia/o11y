---
name: o11y
description: Self-hosted error tracking UI; a calm instrument for triage with a pinch of structural brutalism.
colors:
  canvas: 'light-dark(oklch(0.982 0.002 248), oklch(0.179 0.004 286))'
  panel: 'light-dark(oklch(0.995 0.001 248), oklch(0.213 0.004 264))'
  sunken: 'light-dark(oklch(0.929 0.007 248), oklch(0.252 0.006 271))'
  line: '#9992'
  ink: 'light-dark(oklch(0.273 0.011 271), oklch(0.949 0.003 265))'
  ink-muted: 'light-dark(oklch(0.5 0.015 234), oklch(0.769 0.01 258))'
  ink-inverse: 'light-dark(oklch(0.995 0.001 248), oklch(0.179 0.004 286))'
  error: 'oklch(0.553 0.176 15)'
  on-error: 'oklch(0.995 0.001 248)'
  error-wash: 'light-dark(oklch(0.955 0.016 8), oklch(0.244 0.05 9))'
  error-text: 'light-dark(oklch(0.484 0.167 16), oklch(0.78 0.128 22))'
  warning: 'light-dark(oklch(0.62 0.159 48), oklch(0.681 0.159 48))'
  warning-wash: 'light-dark(oklch(0.966 0.019 57), oklch(0.259 0.039 50))'
  warning-text: 'light-dark(oklch(0.494 0.137 44), oklch(0.79 0.117 50))'
  success: 'light-dark(oklch(0.6 0.143 158), oklch(0.651 0.143 158))'
  success-wash: 'light-dark(oklch(0.965 0.016 167), oklch(0.264 0.039 164))'
  success-text: 'light-dark(oklch(0.492 0.108 158), oklch(0.787 0.135 161))'
  info: 'oklch(0.584 0.182 260)'
  info-wash: 'light-dark(oklch(0.959 0.015 257), oklch(0.253 0.051 261))'
  info-text: 'light-dark(oklch(0.498 0.178 261), oklch(0.759 0.124 260))'
typography:
  display:
    fontFamily: 'Google Sans'
    fontSize: '2rem'
    fontWeight: 600
    lineHeight: '2rem'
    letterSpacing: '-0.02em'
  headline:
    fontFamily: 'Google Sans'
    fontSize: '1.375rem'
    fontWeight: 600
    lineHeight: '1.75rem'
    letterSpacing: '-0.009em'
  title:
    fontFamily: 'Google Sans'
    fontSize: '1.125rem'
    fontWeight: 600
    lineHeight: '1.5rem'
  subtitle:
    fontFamily: 'Google Sans'
    fontSize: '1rem'
    fontWeight: 600
    lineHeight: '1.375rem'
  body:
    fontFamily: 'Google Sans'
    fontSize: '0.875rem'
    fontWeight: 400
    lineHeight: '1.25rem'
  label:
    fontFamily: 'Google Sans'
    fontSize: '0.875rem'
    fontWeight: 500
    lineHeight: '1.25rem'
  button:
    fontFamily: 'Google Sans'
    fontSize: '0.875rem'
    fontWeight: 600
    lineHeight: '1.25rem'
  data:
    fontFamily: 'Google Sans Code'
    fontSize: '0.875rem'
    fontWeight: 400
    lineHeight: '1.25rem'
    fontFeature: "'zero', 'tnum'"
  data-strong:
    fontFamily: 'Google Sans Code'
    fontSize: '0.875rem'
    fontWeight: 600
    lineHeight: '1.25rem'
    fontFeature: "'zero', 'tnum'"
rounded:
  chip: '2px'
  control: '3px'
  panel: '3px'
  dot: '9999px'
spacing:
  unit-1: '4px'
  unit-2: '8px'
  unit-3: '12px'
  unit-4: '16px'
  unit-5: '20px'
  unit-6: '24px'
  unit-8: '32px'
  control: '40px'
  bar: '60px'
  dot: '8px'
motion:
  state: '100ms ease-out'
  press: 'instant, 2px translate'
components:
  button:
    backgroundColor: '{colors.panel}'
    textColor: '{colors.ink}'
    typography: '{typography.button}'
    rounded: '{rounded.control}'
    padding: '0 16px'
    height: '40px'
    border: '2px solid {colors.ink}'
  button-primary:
    backgroundColor: '{colors.ink}'
    textColor: '{colors.ink-inverse}'
  button-danger:
    backgroundColor: '{colors.error}'
    textColor: '{colors.on-error}'
    border: '2px solid {colors.error}'
  button-danger-outline:
    backgroundColor: '{colors.panel}'
    textColor: '{colors.error-text}'
    border: '2px solid {colors.error}'
  input:
    backgroundColor: '{colors.panel}'
    textColor: '{colors.ink}'
    typography: '{typography.body}'
    rounded: '{rounded.control}'
    padding: '0 12px'
    height: '40px'
    border: '1px solid {colors.ink}'
  select:
    backgroundColor: '{colors.panel}'
    textColor: '{colors.ink}'
    typography: '{typography.body}'
    rounded: '{rounded.control}'
    padding: '0 32px 0 12px'
    height: '40px'
    border: '1px solid {colors.ink}'
  nav-link:
    textColor: '{colors.ink-muted}'
    typography: '{typography.label}'
    rounded: '{rounded.control}'
    padding: '0 12px'
    height: '40px'
  nav-link-current:
    backgroundColor: '{colors.ink}'
    textColor: '{colors.ink-inverse}'
  tab:
    textColor: '{colors.ink-muted}'
    typography: '{typography.label}'
    height: '40px'
    border-bottom: '3px solid transparent'
  tab-selected:
    textColor: '{colors.ink}'
    border-bottom: '3px solid {colors.ink}'
  chip-fatal:
    backgroundColor: '{colors.error}'
    textColor: '{colors.on-error}'
    typography: '{typography.data-strong}'
    rounded: '{rounded.chip}'
    padding: '2px 8px'
  chip-error:
    backgroundColor: '{colors.error-wash}'
    textColor: '{colors.error-text}'
    typography: '{typography.data}'
    rounded: '{rounded.chip}'
    padding: '2px 8px'
  table-panel:
    backgroundColor: '{colors.panel}'
    rounded: '{rounded.panel}'
    border: '1px solid {colors.line}'
  table-head:
    textColor: '{colors.ink-muted}'
    typography: '{typography.label}'
    padding: '12px 16px'
    border-bottom: '2px solid {colors.ink}'
  table-cell:
    typography: '{typography.body}'
    padding: '12px 16px'
    border-bottom: '1px solid {colors.line}'
  alert:
    backgroundColor: '{colors.error-wash}'
    textColor: '{colors.error-text}'
    typography: '{typography.body}'
    rounded: '{rounded.control}'
    padding: '8px 12px'
    border: '1px solid {colors.error}'
---

# Design System: o11y

<!-- impeccable:design-map -->

Name: o11y
Colors: primary: ink light-dark(oklch(0.273 0.011 271), oklch(0.949 0.003 265)); neutral: canvas light-dark(oklch(0.982 0.002 248), oklch(0.179 0.004 286)) (+17 more in the sidecar)
Fonts: Google Sans (display, headline, title, subtitle, body, label, button); Google Sans Code (data, data-strong)
Type sizes: display 2rem, headline 1.375rem, title 1.125rem, subtitle 1rem, body 0.875rem, label 0.875rem, button 0.875rem, data 0.875rem, data-strong 0.875rem
Spacing: unit-1 4px, unit-2 8px, unit-3 12px, unit-4 16px, unit-5 20px, unit-6 24px, unit-8 32px, control 40px, bar 60px, dot 8px
Radius: chip 2px, control 3px, panel 3px, dot 9999px
North Star: "Functional Minimalism"
Rules:

- The Meaning-Only Color Rule. A hue on screen must name a state or a destructive action.
- The Ink Border Rule. Buttons, inputs and selects are bordered in `ink`.
- The No Pure Extremes Rule. Surfaces are never `#000` or `#fff`; use `canvas`, `panel` and `sunken`.
- The Destructive Is Red Rule. Solid red confirms a destructive action in a dialog.
- The 14px Floor Rule. Nothing is smaller than 0.875rem.
- The Mono Means Data Rule. The monospace face is for values read exactly.
- The Sentence Case Rule. No uppercase labels, headers or levels.
  Don't:
- Don't use any size below 0.875rem.
- Don't uppercase labels, headers or levels.
- Don't use the monospace face for prose, labels, headers or navigation.
- Don't use `box-shadow`, blur or translucency for elevation.
- Don't use red, amber, green or blue for anything that is not a state or a destructive action.
- Don't use pure `#000` or `#fff` surfaces.
- Don't put Issues or metrics in a grid of cards; a list of Issues is a table.
- Don't animate status indicators.
- Don't load fonts, icons or scripts from external services.
- Don't add another CSS framework or component library besides Tailwind and Bits UI.
  Do:
- Do take every color from the tokens and every size from the scale.
- Do keep every control at 40px with a 3px radius, chips at 2px.
- Do border buttons with a 2px `ink` and inputs and selects with a 1px `ink`.
- Do use `line` only to separate bands, rows and panels.
- Do keep red for errors, fatal levels and destructive actions.
- (+4 more)
  Components (18): Buttons, Selects, Navigation, Data Table (signature), Marks and chips, Live Status, Alerts, Links, Button, Primary Button, Input, Field, Select, Top Navigation, Tabs with Counts, Marks, Issue Table, Alert
  Map: ui/src/lib/assets/css/main.css
  Map: ui/src/lib/assets/fonts/
  Map: docs/brand/
  Map: docs/brand/README.md
  Map: ui/src/lib/components/Logo.svelte
  Map: docs/brand/o11y-wordmark.svg
  Map: docs/brand/o11y-mark.svg
  Map: ui/static/assets/favicon.svg
  Full: .impeccable/design-full.md (read a section when you need its detail)
