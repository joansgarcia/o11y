# @geto11y/core

## 0.2.1

### Patch Changes

- 0b342fb: The Event types come from a Valibot schema instead of a generated JSON Schema file. `valibot` is a new dependency, but the schema is not exported, so the runtime bundle does not include it.

## 0.2.0

### Minor Changes

- 4ac869a: Rename `createModuleApi` to `defineO11y` and the `ModuleApi` type to `O11y`.
  
  Export the SDK as a single `o11y` object instead of loose functions: call `o11y.init(...)`, `o11y.captureException(...)` and so on. In `@geto11y/node`, `withScope` is now `o11y.withScope`.
