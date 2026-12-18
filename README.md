<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/o11y-wordmark-on-dark.svg">
    <img src="docs/brand/o11y-wordmark-on-light.svg" alt="o11y" height="42">
  </picture>
</h1>

> **Status: under active development.** o11y is not yet ready for production or general use. The ingest protocol, commands, and data format may change without notice until the first stable release. Do not deploy it with data you cannot afford to lose.

It is an open-source, platform-agnostic engine for real-time error capture, grouping, and diagnosis, designed to be self-hosted on any server or cloud environment without heavy dependencies.

## Deployment

o11y is self-hosted with Docker Compose, from the image `ghcr.io/joansgarcia/o11y`. It needs no database server and no configuration file.

The [deployment guide](docs/deploy.md) covers Docker Compose, backups, upgrades and the reference capacity.

## Public contract

o11y is released with [semantic versioning](https://semver.org), and so are its SDK packages. The public contract of o11y is only:

- **the ingest protocol**: the HTTP API through which SDKs send Events to an o11y server;
- **the binary**: the `o11y` commands, their flags and `O11Y_*` environment variables, the data directory it reads, and the image's volume, port and defaults.

The ingest protocol has no version of its own: it has one endpoint and one shape of Event, and it changes with the releases of o11y. A breaking change to either is listed in [`CHANGELOG.md`](CHANGELOG.md) and in the notes of the release that makes it. The Go packages in this repository are not part of the contract: they are the implementation of the binary, and they can change in any release. Do not import them.
