# Coding standards

The rules a human or an agent holds in their head while writing and reviewing
code here. Each rule's essence is here; the longer reasoning lives in the doc it
links.

## Code ordering

A file should tell a readable story from top to bottom. When helpers, constants, and types are scattered randomly, the reader — human or agent — is forced to untangle implementation details before understanding what the module actually does. Follow a predictable vertical structure so anyone opening the file knows exactly where to look.

### The top-to-bottom flow

Every file must follow this general order, omitting any steps that don't apply to the language:

1. **Module setup:** Package declarations or compiler pragmas. No file-level or package comments, except a copyright or license banner when the language or project requires one (see [Comments](#comments)).
2. **Imports:** Grouped and sorted. Standard library first, third-party packages second, and internal/local paths last.
3. **Module-level Constants:** Magic numbers, environment variable keys, and static configurations. Keep them together before any execution logic.
4. **Types and Data Structures:** The interfaces, structs, or models that define the domain shapes used or returned by the module.
5. **The Public API (Main logic):** The primary exported class, main function, or core services. This is what the caller cares about; put it as high as possible.
6. **Internal Helpers:** Private utilities and implementation details that support the main logic.

### Public first, private last

This rule orders steps 5 and 6 only: the main logic and its helpers. Steps 1–4 keep their place whatever their visibility, so a private type or constant stays in its step, and a type's methods stay next to the type.

Keep the entry points high, and push the internal details down. Whenever the compiler or interpreter allows it, place helper functions at the very bottom of the file.

If the language strictly requires defining a function before it is called, group all internal helpers together neatly just above the main logic. Never interleave them. Do not write a public function, followed by its private helper, followed by another public function. Group the public interface together, and group the private implementation together.

## Naming

Names follow the conventions of the language being used. They should be written in simplified technical English: straightforward, direct, and standard.

- **Functions and methods:** A verb in the imperative mood, optionally accompanied by a simple noun.
- **Types, variables, and packages:** A simple noun.
- **Domain concepts:** Use the term specified in [`GLOSSARY.md`](./GLOSSARY.md); never use a synonym listed in the "Avoid" section of that document.
- **No phrases:** Avoid long compound names, filler words (`Manager`, `Helper`, `Util`, `Data`), and names that describe the implementation rather than the purpose.
- **No product names in identifiers:** Product names may change. Do not use them—except in cases where including one is necessary.

## Comments

A comment must tell the reader something the code does not. A comment that repeats the name, the signature or a short body is noise: it costs reading time and drifts out of date.

- **No package or file comments:** Never write a comment above the `package` clause (`// Package x ...`) or a free comment at the top of a file. The only exception is a copyright or license banner, when the language or project requires one. Build constraints (`//go:build`) and directives (`//go:embed`) are not comments and stay.
- **No comments that restate:** Do not comment a function, method or field when its name, signature and body already say what it does. Short private helpers (`parseTime`, `raiseLevel`, `isFile`), getters (`Addr`, `Pending`), and functions whose body shows the whole behavior (`Close` closing every channel, `Publish` never blocking through a `select` with `default`) get no comment. This applies to exported names and test helpers too.
- **Comment the why, not the what:** Keep a comment only when it records what the code cannot show: a reason (why a plain ping is not enough), a constraint or hazard (must be idempotent, call only after the server stops), a non-obvious contract (unit, what zero or nil means, what an unnamed `bool` result means), or a link to a decision (an ADR, a spec, an external config).
- **When in doubt, delete:** If removing the comment would not leave a reader confused or likely to break something, remove it.

## Testing

Every test must be able to fail for a plausible real bug a user or caller would see; if you can't name the bug, don't write it.

- **Behavior through public interfaces:** Test from an external package (`package core_test`) through the binary, the HTTP server, the ingest endpoint or an exported function. Check the result through the same interface, not through SQL.
- **Real dependencies:** Run against a real, migrated SQLite under `t.TempDir()`. Simulate failures with the real mechanism (a held write transaction, `max_page_count`, a closed pool), never with a mock of your own code.
- **Fakes only at a boundary:** Time (pass `now`), the `Process` function of the queue, log writers and `fs.FS`.
- **No tautologies, details or duplicates:** Don't restate a default, a constant or a configuration; don't assert on pool sizes, caches or call counts; don't repeat a rule another test proves at the same seam.

For the commands, the seams and their helpers, worked examples, red flags and TDD, read [`docs/TESTING_STANDARD.md`](./docs/TESTING_STANDARD.md).

## Agents

### How to approach decisions and uncertainties

For each option (grilling, design or implementation), provide a brief summary: what it does, what it affects, and why it is a good choice. Avoid unexplained jargon and repetition.
