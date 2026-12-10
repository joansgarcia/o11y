# @geto11y/browser

## 0.2.1

### Patch Changes

- Updated dependencies [0b342fb]
  - @geto11y/core@0.2.1

## 0.2.0

### Minor Changes

- 4ac869a: Rename `createModuleApi` to `defineO11y` and the `ModuleApi` type to `O11y`.
  
  Export the SDK as a single `o11y` object instead of loose functions: call `o11y.init(...)`, `o11y.captureException(...)` and so on. In `@geto11y/node`, `withScope` is now `o11y.withScope`.

### Patch Changes

- Updated dependencies [4ac869a]
  - @geto11y/core@0.2.0
