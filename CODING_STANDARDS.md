# Coding standards

The rules a human or an agent holds in their head while writing and reviewing
code here. Each rule's essence is here; the longer reasoning lives in the doc it
links.

## Core Principles

### KISS (Keep It Simple)

- Prefer the simplest solution that actually works
- Avoid premature optimization
- Optimize for clarity over cleverness

### DRY (Don't Repeat Yourself)

- Extract repeated logic into shared functions or utilities
- Avoid copy-paste implementation drift
- Introduce abstractions when repetition is real, not speculative

## Code Organization

- **Single responsibility**: Each source file should have a clear, focused scope/purpose
- **Split large files**: Break files when they become large or handle too many concerns

## Code ordering

A file that scatters helpers, constants, and types makes readers decode implementation details before they learn what the module does. Order every file as follows, skipping steps the language lacks:

1. **Imports:** Standard library, third-party packages, then internal paths; each group sorted.
2. **Constants:** Magic numbers, environment variable keys, static configuration.
3. **Types and data structures:** Interfaces, structs, and models the module uses or returns.
4. **Public API:** Exported classes, functions, and services, as high as possible.
5. **Internal helpers:** Private utilities that support the public API.

### Public first, private last

This rule orders steps 4 and 5 only. Steps 1–3 keep their place whatever their visibility, and a type's methods stay next to the type.

Put helpers at the bottom of the file when the language allows. If it requires definition before use, group all helpers just above the public API. Never interleave them: no public function, its helper, then another public function.

### Comments

- **Avoid unnecessary comments**: Code should be self-explanatory
- **Explain "why" not "how"**: Comments should describe the reasoning or intent, not what the code does
