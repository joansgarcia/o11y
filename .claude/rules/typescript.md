---
paths:
  - "**/*.ts"
  - "**/*.tsx"
  - "**/*.js"
  - "**/*.jsx"
---

A single `any` or unbounded promise can crash in production what the compiler swore would work.

* **Use `satisfies` to preserve intent**: Validates an expression's type without widening it or losing exact literal inference.
* **Prefer `async` and `await` over `.then()` chains**: Flat code lets TypeScript narrow types across lines; nested callbacks break that flow.
* **Prefer isomorphic code**: Strip dependencies on `node:fs`, `window`, or runtime-specific APIs so the same module runs in Node, browsers, and workers.
* **Explicit return types**: Declare return types on exported functions so internal changes cannot break public contracts silently.
* **Avoid complex inline types**: Extract compound types into `type` or `interface` declarations for readable compiler errors and reuse.

## Async Patterns

* **Use `Promise.allSettled` for independent fan-out**: Inspect each outcome (`fulfilled` or `rejected`) without dropping the entire batch over one failure; reserve `Promise.all` for all-or-nothing work requiring fail-fast behavior.
* **Bound concurrency with a worker pool**: Cap parallel batches to a fixed worker count (typically 5 to 10) instead of firing hundreds of simultaneous promises that exhaust sockets and stall the event loop.
* **Enforce cancellation and timeouts**: Thread `AbortSignal` through every network call or long task to release resources on cancellation, and wrap non-abortable operations with `Promise.race` and an explicit timer.

## Anti-Patterns to Avoid

* **`any` as a speed hack**: Turns static verification into a runtime crash; use `unknown` and narrow its shape before operating on it.
* **`as` casts that lie**: Forcing a type without validating the underlying data hides `TypeError` and `undefined` property bugs; validate first and confine the cast inside the validator module.
* **Deeply nested callbacks / promise chains**: Nesting promises fragments error handling and forces repeated type narrowing in every block.
* **`enum` coercion bugs**: Enums emit runtime code and unpredictable reverse mappings; use string-literal unions (`'a' | 'b'`).
* **Giant god types**: Splitting an interface with dozens of optional fields into a discriminated union makes impossible states unrepresentable at compile time.
* **Optional-only option objects**: An options object where every property is optional silently accepts call-site typos; mark critical parameters as required.
* **The `void` operator**: Do not write `void promise()` to silence unawaited promises; handle errors inside the function to prevent `UnhandledPromiseRejection`. Use `void` solely as a return type.
* **Silent catch**: An empty `catch {}` block swallows critical failures and leaves state corrupted without logs.
* **Mixing sync and async error paths**: Non-`async` functions that return promises can throw synchronously before returning, forcing callers to handle both `try/catch` and `.catch()`; mark the function `async` to unify every failure as a rejection.
