# @geto11y/node

## 0.4.0

### Minor Changes

- e119ff4: `captureException` accepts `handled` in its context, so an integration can send Events with `handled: false`. It stays `true` by default and the `mechanism` stays `manual`.

### Patch Changes

- Updated dependencies [e119ff4]
  - @geto11y/core@0.4.0

## 0.3.0

### Minor Changes

- 703f07e: Add `o11y.setRequest({ url, method })`, which fills the `request` of the Events captured after it. In `@geto11y/node`, call it inside `o11y.withScope` to keep it to one request. The query string is sent with its sensitive values redacted, and a `url` over 2048 characters is cut. `o11y.setRequest(null)` clears it.

### Patch Changes

- 703f07e: Redact the sensitive values of a URL that were sent as they were: the parameters of its fragment (`#access_token=…`), those of a URL inside another (`?next=/cart?token=…`, encoded or not), and the `user:pass@` of a URL without a scheme.
- Updated dependencies [703f07e]
- Updated dependencies [703f07e]
  - @geto11y/core@0.3.0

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
