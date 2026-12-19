# Contributing to o11y

Thanks for your interest in contributing. o11y is under active development, so
open an issue to discuss a change before you start on anything large.

By participating, you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).
To report a vulnerability, follow [SECURITY.md](SECURITY.md) instead of opening
a public issue.

## Overview

o11y is a self-hosted engine for real-time error capture, grouping, and
diagnosis. The repository holds:

| Path        | What it is                                                                                                            |
| ----------- | --------------------------------------------------------------------------------------------------------------------- |
| `core/`     | The Go server: `cmd/` (the `o11y` binary), `apis/`, `engine/` (ingestion, grouping, storage), `migrations/`, `bench/` |
| `web/`      | The web UI (Svelte 5, Tailwind CSS v4, Bits UI)                                                                       |
| `sdks/js/`  | The JavaScript SDKs (`core`, `node`, `browser`)                                                                       |
| `sdks/go/`  | The Go SDK                                                                                                            |
| `examples/` | Example apps that use the SDKs                                                                                        |
| `bin/`      | Smoke tests of the binary and Compose                                                                                 |
| `docs/`     | Deployment guide, ADRs, and standards                                                                                 |

The domain terms are defined in [GLOSSARY.md](../GLOSSARY.md).

## Development setup

Requirements:

- Go 1.26+
- Node.js 24.15+ and pnpm 11

```sh
pnpm install
make dev   # runs the server and the UI together
```

Open the URL that Vite prints; it proxies `/api` to the server.

## Before you open a pull request

Run the checks for the parts you changed:

```sh
make lint        # gofmt and golangci-lint
make test        # Go tests with -race
pnpm lint        # oxlint
pnpm typecheck
pnpm test
```

Follow [CODING_STANDARDS.md](../CODING_STANDARDS.md). UI changes must also
follow [PRODUCT.md](../PRODUCT.md) and [DESIGN.md](../DESIGN.md).

If you change an SDK package in `sdks/js/`, add a changeset:

```sh
pnpm changeset
```

## Pull requests

- Branch from `main` and keep each pull request focused on one change.
- Use [Conventional Commits](https://www.conventionalcommits.org) for commit
  messages and pull request titles, e.g. `feat(ui): ...`, `fix: ...`. Mark
  breaking changes with `!`.
- Link the issue the pull request resolves.
- Add or update tests for any change in behavior.

## License

By contributing, you agree that your contributions are licensed under the
[MIT License](../LICENSE).
