---
'@geto11y/core': patch
---

The Event types come from a Valibot schema instead of a generated JSON Schema file. `valibot` is a new dependency for the types only; it adds nothing to the runtime bundle.
