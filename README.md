# Trace

> **Status: under active development.** Trace is not yet ready for production or general use. The ingest protocol, commands, and data format may change without notice until the first stable release. Do not deploy it with data you cannot afford to lose.

It is an open-source, platform-agnostic engine for real-time error capture, grouping, and diagnosis, designed to be self-hosted on any server or cloud environment without heavy dependencies.

## Deployment

Trace is self-hosted with Docker Compose, from the image `ghcr.io/joansgarcia/trace`. It needs no database server and no configuration file.

The [deployment guide](docs/deploy.md) covers Docker Compose, backups, upgrades and the reference capacity.

## Public contract

Trace follows [semantic versioning](https://semver.org). Its public contract is only:

- **the ingest protocol**: the HTTP API through which SDKs send Events to a Trace server;
- **the binary**: the `trace` commands, their flags and `TRACE_*` environment variables, the data directory it reads, and the image's volume, port and defaults.

A breaking change to either needs a new major version. The Go packages in this repository are not part of the contract: they are the implementation of the binary, and they can change in any release. Do not import them.
