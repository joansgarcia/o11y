---
"@geto11y/core": minor
"@geto11y/node": minor
"@geto11y/browser": minor
---

Rename `createModuleApi` to `defineO11y` and the `ModuleApi` type to `O11y`.

Export the SDK as a single `o11y` object instead of loose functions: call `o11y.init(...)`, `o11y.captureException(...)` and so on. In `@geto11y/node`, `withScope` is now `o11y.withScope`.
