# Coding standards

The rules a human or an agent holds in their head while writing and reviewing
code here. Each rule's essence is here; the longer reasoning lives in the doc it
links.

### Code Organization

- **Single responsibility**: Each source file should have a clear, focused scope/purpose
- **Split large files**: Break files when they become large or handle too many concerns

## Code ordering

A file should tell a readable story from top to bottom. When helpers, constants, and types are scattered randomly, the reader — human or agent — is forced to untangle implementation details before understanding what the module actually does. Follow a predictable vertical structure so anyone opening the file knows exactly where to look.

### The top-to-bottom flow

Every file must follow this general order, omitting any steps that don't apply to the language:

1. **Imports:** Grouped and sorted. Standard library first, third-party packages second, and internal/local paths last.
2. **Module-level Constants:** Magic numbers, environment variable keys, and static configurations. Keep them together before any execution logic.
3. **Types and Data Structures:** The interfaces, structs, or models that define the domain shapes used or returned by the module.
4. **The Public API (Main logic):** The primary exported class, main function, or core services. This is what the caller cares about; put it as high as possible.
5. **Internal Helpers:** Private utilities and implementation details that support the main logic.

### Public first, private last

This rule orders steps 5 and 6 only: the main logic and its helpers. Steps 1–4 keep their place whatever their visibility, so a private type or constant stays in its step, and a type's methods stay next to the type.

Keep the entry points high, and push the internal details down. Whenever the compiler or interpreter allows it, place helper functions at the very bottom of the file.

If the language strictly requires defining a function before it is called, group all internal helpers together neatly just above the main logic. Never interleave them. Do not write a public function, followed by its private helper, followed by another public function. Group the public interface together, and group the private implementation together.

### Comments

- **Avoid unnecessary comments**: Code should be self-explanatory
- **Explain "why" not "how"**: Comments should describe the reasoning or intent, not what the code does

## Testing

Every test must be able to fail for a plausible real bug a user or caller would see; if you can't name the bug, don't write it.

- **Behavior through public interfaces:** Test from an external package (`package core_test`) through the binary, the HTTP server, the ingest endpoint or an exported function. Check the result through the same interface, not through SQL.
- **Real dependencies:** Run against a real, migrated SQLite under `t.TempDir()`. Simulate failures with the real mechanism (a held write transaction, `max_page_count`, a closed pool), never with a mock of your own code.
- **Fakes only at a boundary:** Time (pass `now`), the `Process` function of the queue, log writers and `fs.FS`.
- **No tautologies, details or duplicates:** Don't restate a default, a constant or a configuration; don't assert on pool sizes, caches or call counts; don't repeat a rule another test proves at the same seam.

For the commands, the seams and their helpers, worked examples, red flags and TDD, read [`docs/TESTING_STANDARD.md`](./docs/TESTING_STANDARD.md).

## UI

The code under `ui/` follows everything above plus the rules in [`ui/CODING_STANDARDS.md`](./ui/CODING_STANDARDS.md).
