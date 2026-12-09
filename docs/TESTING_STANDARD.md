# Testing standards

The worked examples behind the testing rule in
[`CODING_STANDARDS.md`](../CODING_STANDARDS.md#testing). Read that rule
first: behavior through public interfaces, real dependencies, fakes only at
a boundary. Everything here is how it looks in practice.

Do not write tautological tests, and avoid testing internal implementation details or trivial mocks. Each test should validate actual business behavior or an edge case where the code might fail if someone were to change the logic tomorrow. If a test cannot fail in the event of a real bug, do not include it.

## Commands

| Command | What it runs |
| --- | --- |
| `make test` | Everything: the UI tests, `go test -race ./...` with the placeholder page, and `apis`, `cmd` and `ui` again against the embedded UI build. |
| `pnpm test` | The UI tests. |
| `go test -race -run TestName ./core` | One test while you work on it. |

Always run with `-race`: the queue, the limiter and the broker are
concurrent, and a data race is a real bug.

## What earns a test its place

The rule: a test must be able to fail for a plausible real bug in behavior a
user or caller observes. If you can't name the bug, don't write the test.

Worth a test:

- **Business rules**: grouping into Issues, Redaction, rate limits, the
  Issue lifecycle (Regression, ignored Issues, manual transitions).
- **The protocol contract**: what `POST /api/ingest/events` accepts and
  rejects, with which status, code and `Retry-After`
  ([`docs/raw/spec.md`](./raw/spec.md)).
- **Data integrity**: an accepted Event survives a restart, a resent
  `event_id` counts once, a migration backs up `data.db`, a newer schema is
  refused.
- **Failure modes**: a stalled writer, a full disk, an unreachable
  database, a shutdown timeout.
- **Regressions**: a test from a `fix:` commit stays.

Not worth a test:

- **Tautologies**: a restated default (`--dir` is `./o11y_data` in
  `--help`), a pragma table, a constant, a lookup table.
- **Implementation details**: pool sizes, cache hits, call counts, private
  helpers, internal state. Anything that breaks on a harmless refactor.
- **Near-duplicates**: the same rule at the same seam with another literal.
  Every flag reads its env variable through one `applyEnv`, so one flag
  proves the precedence for all of them.
- **Glue**: a pass-through or a one-line mapping. Test what it delegates to.

## Seams

Test through one of these, from the outside in. Pick the narrowest one that
still shows the behavior a caller sees.

| Seam | Helper | Use it for |
| --- | --- | --- |
| The binary | `execute` in [`cmd/helpers_test.go`](../cmd/helpers_test.go): runs the cobra commands in process, as `main` does, and returns stdout, stderr and the exit code | Flags, env variables, the offline commands and their errors. |
| The HTTP server | `NewApp`, `StartApp` and `Case` in [`apis/helpers_test.go`](../apis/helpers_test.go) | Routes, health, the web UI, proxies, shutdown. |
| The ingest endpoint | `newEndpoint`, `send`, `postEvents` in [`core/ingest_test.go`](../core/ingest_test.go) | The protocol, rate limits, overload, grouping and lifecycle end to end. |
| A package's exported API | `openDatabase(t, t.TempDir())` in [`core/helpers_test.go`](../core/helpers_test.go) | Pure rules with many cases: `NormalizeFilename`, `Redact`, `ComputeGroupKey`, `Limiter`. |
| Fixtures | [`docs/raw/fixtures/`](./raw/fixtures/) | A new valid or invalid body, or a Redaction case: add a file, not a test. |

## Real dependencies, fakes at a boundary

SQLite is part of the system, not a boundary: every test runs against a
real, migrated data directory under `t.TempDir()`. Never mock the database.

Simulate a failure with the real mechanism, not a mock:

| Failure | How |
| --- | --- |
| Stalled writer | Hold the only write connection: `Ingest.Write.BeginTx`. |
| Full disk | `PRAGMA max_page_count = 1`. |
| Unreachable database | Close a pool: `Data.Write.Close()`. |
| Crash and restart | Close the queue and the database, then open `dir` again. |

Fake only what crosses a boundary of the package under test:

- **Time**: pass `now` in, as `Limiter.Take` does, instead of sleeping.
- **Processing**: `QueueConfig.Process` is the queue's boundary with the
  domain, so a queue test may pass a recorder or a failing function.
- **Logs**: a writer that collects JSON records (`Logs`, `syncBuffer`).
- **Files**: `fstest.MapFS` for the web UI.

## Good tests

```go
// GOOD: observable behavior through the endpoint, checked through the
// response and the public API.
func TestRateLimitedBatchConsumesNoTokens(t *testing.T) {
	e := newEndpoint(t, withRateLimit(1))
	_, key := createProject(t, e)
	post(t, e, key, 60, http.StatusAccepted)

	res, body := send(t, e, request{Headers: map[string]string{"X-O11y-Ingest-Key": key}, Body: batchOf(50)})

	assertError(t, res, body, http.StatusTooManyRequests, "rate_limited")
	post(t, e, key, 40, http.StatusAccepted)
}
```

- The name states the behavior, not the mechanism.
- Arrange, act and assert are split by blank lines.
- One logical assertion per test; a table covers the cases of one rule.
- It survives a rewrite of the limiter.

## Bad tests

```go
// BAD: restates the configuration. Changing a pragma on purpose breaks
// it, and no caller sees a pragma.
func TestOpenAppliesPragmas(t *testing.T) {
	s := openEmptyDatabase(t, t.TempDir())
	var got string
	_ = s.Data.Read.QueryRow("PRAGMA cache_size").Scan(&got)
	if got != "-32000" {
		t.Errorf("cache_size = %s, want -32000", got)
	}
}

// BAD: checks the cache by deleting rows behind the API's back. The
// behavior a caller sees, a revoked key stops resolving, is tested elsewhere.
func TestKeysAreResolvedFromMemory(t *testing.T) {
	_, _ = data.Write.Exec("DELETE FROM ingest_keys")
	resolve(t, p, key)
}
```

Red flags:

- Mocking your own types or packages.
- Testing an unexported function.
- Asserting on call counts or order of internal calls.
- A test breaks on a refactor that changes no behavior.
- The name describes how, not what.
- Checking through SQL instead of the public API. The exception is when the
  property is about what is at rest: `TestQueuedEventIsAlreadyRedacted`
  reads `ingest.db` because a secret on disk is the bug.
- A second test for a rule another test already proves at the same seam.

## Go conventions

- **External test package**: `package core_test`, so a test only sees the
  exported API. Helpers shared by a package live in `helpers_test.go`.
- **The standard library only**: `testing`, `httptest`, `fstest`. No
  assertion library.
- **`t.Helper()`** first in every helper; **`t.Cleanup`** instead of
  `defer` for what the helper opens; **`t.TempDir()`**, **`t.Context()`**
  and **`t.Setenv`** instead of hand-made equivalents.
- **Messages**: `got = X, want Y`, with the subject first:
  `t.Errorf("Retry-After = %q, want 10", got)`.
- **`t.Fatalf`** when the rest of the test can't run; **`t.Errorf`** to
  report and keep going.
- **Table tests** with `t.Run(c.name, ...)`, where the name reads as the
  case's behavior.
- **No sleep to wait**: poll with a deadline (`waitPending`, `Logs.Wait`,
  `waitHealthy`). Sleep only to let a timer that the test is about expire.

## TDD workflow: vertical slices

Write one test, make it pass, then write the next. Writing every test first
produces tests that verify _imagined_ behavior and are insensitive to real
changes.

```
RED→GREEN: test1→impl1
RED→GREEN: test2→impl2
RED→GREEN: test3→impl3
```

Each test responds to what you learned from the previous cycle. Get to
GREEN before you refactor.
