# Changelog

The changes of the o11y server that an Operator or an SDK author has to act on: the binary and the ingest protocol. The notes of each [release](https://github.com/joansgarcia/o11y/releases) list every change. The SDK packages are [released on their own](docs/sdk-js-release.md) and are not listed here.

The server follows [semantic versioning](https://semver.org). The ingest protocol has no version of its own, so a change that breaks it is listed here under "⚠️ Breaking changes", with the old form and the new one.

## Unreleased

## 0.3.0 - 2026-12-18

No migration: upgrading changes only the binary. Put `0.3` in the image tag of your `compose.yaml` and follow [Upgrade](docs/deploy.md#upgrade).

- **New: redesigned UI.** New components (buttons, inputs, dialogs, toasts, filter chips), a theme toggle, a paginated list of Issues, and a redesigned Issue detail and Event panels.
- **New: create and edit Projects, Keys and Admins in dialogs.**
- **New: change your password** from the UI.
- **Removed: the Home page.**

## 0.2.0 - 2026-12-14

Upgrading migrates `data.db`, and 0.1 refuses to start on the migrated file. Take an [offline copy](docs/deploy.md#offline-copy) first, then put `0.2` in the image tag of your `compose.yaml` and follow [Upgrade](docs/deploy.md#upgrade).

- **New: a retention period for Events.** `o11y serve --retention-days=<n>`, or `O11Y_RETENTION_DAYS`, deletes the Events older than `n` days and the Issues left without Events. It is off by default: upgrading deletes nothing until you set it. An Issue deleted this way that happens again is a new Issue, not a Regression, even if it was ignored. See the [deployment guide](docs/deploy.md#retention-period).
- **New: search Issues by text**, and the list of Issues is paginated.
- **New: manage backups.** `o11y backup list`, `o11y backup prune --keep=<n>` and `o11y restore --undo`. See [Backup and restore](docs/deploy.md#backup-and-restore).
- **New: `o11y healthcheck`**, which the image runs as its `HEALTHCHECK`.
- **Stricter Redaction of URLs.** It now also redacts sensitive values in URL fragments, in nested or percent-encoded queries, and the `user:pass@` of URLs without a scheme.
