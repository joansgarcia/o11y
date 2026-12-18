# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Developers and small teams who run o11y on their own server. They open the UI when something breaks in production, sometimes while on call: they look for the Issue that appeared or regressed, read its stack trace and breadcrumbs, and decide whether to resolve or ignore it. Admins also manage projects, keys and other admins.

## Product Purpose

o11y captures, groups and diagnoses application errors in real time. SDKs send Events; o11y groups equivalent Events into Issues so a team sees one problem with a count and a lifecycle, not a flood of occurrences. Success is the shortest path from "something broke" to "I know what, where and since when".

## Positioning

Self-hosted in a single binary with embedded SQLite: no database server, no configuration file, platform-agnostic. The team keeps its error data on its own infrastructure.

## Operating Context

- Used during incidents and triage, often under time pressure and at any hour.
- Long reading sessions over stack traces, breadcrumbs and Event context next to the team's own editor and terminal.
- New Events arrive live; the Issue list updates while it is open.
- Domain vocabulary is defined in the repository `GLOSSARY.md` (Event, Issue, Group Key, Breadcrumb, Release, Environment, Regression…) and the UI uses those terms.

## Capabilities and Constraints

- Svelte 5 + SvelteKit single-page app served by the Go binary; every build asset lives under `/assets/`.
- Styling: Tailwind CSS v4 and Bits UI headless primitives, with an o11y-owned design system. No other CSS or component library.
- The interface is multilingual: it ships in English and Spanish today and more languages may come, so copy must survive longer translations.

## Brand Commitments

- The name is "o11y", always lowercase in text. The logo is the SVG wordmark in `docs/brand/`, with a compact mark for the favicon and icons; its rules are in `docs/brand/README.md`.
- Never name or compare against other error-tracking products in the UI or its copy.

## Evidence on Hand

No screenshots, testimonials, customers or benchmarks for UI use. Do not invent any.

## Product Principles

1. Time to diagnosis first: every screen shortens the path from an Issue to its cause.
2. Data is the interface: stack traces, IDs and timestamps are read exactly, never decorated.
3. Calm under pressure: an incident is stressful enough; the UI stays quiet, stable and predictable.
4. Own your data: nothing in the UI depends on an external service.

## Accessibility & Inclusion

WCAG 2.2 AA. Respect `prefers-color-scheme` and `prefers-reduced-motion`.
