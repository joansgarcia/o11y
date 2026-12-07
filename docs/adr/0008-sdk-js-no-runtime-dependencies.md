# The JS SDK has no runtime dependencies; the schema is the only validator

`@geto11y/core` and `@geto11y/node` ship with zero runtime dependencies, are built with tsdown (ESM + CJS + types) and are written in TypeScript. `O11yEvent` is generated from [`event.schema.json`](../raw/v1/event.schema.json) at build time, and the tests validate every Event the SDK sends against that same schema with Ajv, through a fake ingest server. Effect, Zod and Valibot are not used.

## Considered Options

- **Zod or Valibot for the Event**: a second definition of the protocol that must be kept in sync with the JSON Schema the server and the conformance fixtures already use, and extra bytes in every host application. The SDK builds the Event itself from values it controls, so it has no untrusted input to parse; the unsafe input (`extra`, `tags`, thrown values) is normalized by hand, which also trims to the limits.
- **Effect**: typed errors and retries are attractive, but the SDK's contract is "never throws", which a `try/catch` at the public boundary gives with no runtime. It would weigh on the bundle and force Effect on host applications.
- **Ajv at runtime**: validates what the SDK itself just built; it would only turn a bug of ours into a dropped Event. It stays a dev dependency of the tests.

## Consequences

- Safety comes from the boundary: every public function catches, `extra` is serialized inside `try/catch` and dropped when it exceeds 16384 bytes, and the transport resolves on any failure.
- A change to the schema regenerates the type (`pnpm -F @geto11y/core generate`, run by `build` and `typecheck`), so the compiler flags the SDK code that no longer fits.
