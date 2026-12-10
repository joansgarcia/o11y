---
'@geto11y/core': patch
---

The Event types come from a Valibot schema instead of a generated JSON Schema file. `valibot` is a new dependency, but the schema is not exported, so the runtime bundle does not include it.
