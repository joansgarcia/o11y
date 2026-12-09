---
version: 1
slug: "src-routes-app-issues-page-svelte"
primary_target: "src/routes/(app)/issues/+page.svelte"
related_targets: ["src/routes/(app)/+layout.svelte","src/lib/components/IssueRow.svelte"]
---

---

version: 1
slug: "src-routes-app-issues-page-svelte"
primary_target: "src/routes/(app)/issues/+page.svelte"
related_targets: ["src/routes/(app)/+layout.svelte","src/lib/components/IssueRow.svelte"]
---

# Surface: Issues list (and the app shell it lives in)

Mode: Operate. Users: developers on call or triaging; job: spot the Issue that appeared or regressed, open it. Constraints: multilingual copy, WCAG 2.2 AA, live updates, light + dark following the system.

## Direction contract

THESIS: The Issue list is a calm instrument for triage: data read exactly, color only where it means a state. Refuses the dashboard-card grid and the neon-on-black "observability" costume.

OWN-WORLD: Zinc neutrals; dark canvas oklch(0.152 0.004 286) (never #000), warm light canvas oklch(0.972 0.004 95) (never #fff). Ink-on-canvas monochrome accent: primary actions are inverted ink. Lime brand only for the live dot, focus ring in dark, selection and the change flash. Red/amber/green/blue reserved for fatal/error/warning/success/info. System sans for UI, system monospace for data only (levels, culprits, counts, timestamps, versions). 4px controls, 6px panels, 1px lines, no shadows.

STORY: The visitor sees at once which Issues are open, how loud each is, where it happens and when; new and regressed Issues are marked; live changes flash once; one click opens the Issue.

FIRST VIEWPORT: 48px sticky top bar (lowercase Inter semibold wordmark, nav with current page, version, language, sign out). Below: "Issues" + live dot; underline tabs with mono counts at left, Project/Sort selects at right on one rule; count line; one bordered panel holding a dense table whose title column takes the width. Primary action: the Issue title link.

FORM: pinned by the user's brief, no roll. seed: none (pinned) — "neutros zinc (oscuro inspirado en Extracta, claro cálido inspirado en Zenith), acento casi monocromo, rojo/ámbar/verde reservados para estados semánticos, sans del sistema para la UI + monospace del sistema solo para datos, radio 4–6px, claro+oscuro según prefers-color-scheme, oscuro diseñado primero, sin negro/blanco puros".

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
