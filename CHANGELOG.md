# Changelog

The changes of o11y that an Operator or an SDK author has to act on. The notes of each [release](https://github.com/joansgarcia/o11y/releases) list every change.

o11y and its SDK packages follow [semantic versioning](https://semver.org). The ingest protocol has no version of its own, so a change that breaks it is listed here under "⚠️ Breaking changes", with the old form and the new one.

## Unreleased

### ⚠️ Breaking changes

- The ingest endpoint has no version in its path:

  | Old | New |
  | --- | --- |
  | `POST /api/ingest/v1/events` | `POST /api/ingest/events` |

  The old path answers `404`. Update the SDK together with the server.
