# Solid 2 for the embedded UI

Supersedes [ADR 0002](./0002-vue-for-embedded-ui.md). The embedded web UI is built with Solid 2 (`solid-js`/`@solidjs/web` 2.0.4 at adoption, Vite with `@solidjs/vite-plugin`, `@solidjs/router` 2, `@solid-primitives/i18n` 3) instead of Vue 3. ADR 0002 rejected Solid because its tooling still lived in `next`; since 2026-11-17 core, Vite plugin, router and i18n are stable.

The criteria are runtime performance, optimistic UI and few dependencies:

- **Optimistic UI** is what sets Solid 2 apart: `action` with `createOptimistic`/`createOptimisticStore` is built in, while Svelte 5, Preact and Vue leave rollback to application code.
- **Performance** does not separate the candidates for this UI. Fine-grained reactivity suits a list updated by the Realtime stream, but runtime speed was not measured.
- **Dependencies and size** favor Preact, with Solid second: in the ADR 0002 prototype (one screen, no router) Preact with `@preact/signals` and its own catalog was 10.4 KB gzip and Solid 2 with `@solid-primitives/i18n` 16.7 KB. Preact was rejected because optimistic updates and their rollback would be ours to write and maintain.

The younger ecosystem is the accepted cost. The UI's JavaScript is 35.4 KB gzip with router and i18n (measured 2026-12-04 with `vite build`).

## Consequences

- Solid 2 holds writes that touch an async computation until it settles, so live Realtime state lives in its own store, filled by plain async REST loads and Signal upserts, never derived from `createMemo(async)`.
- How an optimistic `action` behaves when a Signal updates the same Issue while it is in flight is unverified; the first optimistic mutation on live state needs a test for it, including the failed request.
- Client routing uses `browserHistory`; the Go server returns `index.html` for any GET that is not `/api/*` or a static asset.
- Two gaps are accepted: component tests use `@solidjs/testing-library` 1.0.0-rc.2 (still a release candidate), and lint adds `eslint-plugin-solid/configs/v2` by hand because the `solid` option of `@antfu/eslint-config` targets Solid 1.
- Most third-party material and libraries still target Solid 1.x; any added dependency must have a Solid 2 release.
