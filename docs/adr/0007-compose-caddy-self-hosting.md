# Self-hosting is supported through Docker Compose with Caddy

The supported way to run Trace is the published image under Docker Compose, in two recipes: Trace alone (local trials, or behind the Operator's own proxy) and Trace with Caddy (a domain with automatic HTTPS). The Operator needs a VPS with Docker, a domain and ports 80 and 443 open. `compose.yaml` and `Caddyfile` are versioned in the repo and attached to each release. Updating is changing the image tag and running `docker compose pull && docker compose up -d`; cloning `main` is not a way to self-host. The image carries a healthcheck through a `trace healthcheck` subcommand, because the distroless image has no shell or curl; this amends the decision of #16 to ship no `HEALTHCHECK`, which assumed an orchestrator that probes `GET /api/health` and does not hold for Compose.

## Considered Options

- **A single container and a volume, without HTTPS**: the simplest, but leaves TLS to the Operator; kept as the "Trace alone" recipe.
- **Compose with nginx or Traefik**: documented as proxy requirements, without an official recipe, since each recipe is one more thing to test on every release.
- **PaaS (Fly, Railway) and Coolify**: documented as requirements only; one volume per instance and no replicas fit SQLite, but a redeploy cuts the service briefly.
- **Litestream, Watchtower, Kubernetes, systemd**: out of scope for now. Watchtower's automatic updates clash with forward-only migrations.

## Consequences

- The image, not the binary, is the supported route; the release binaries stay published for whoever builds their own packaging.
- `trace healthcheck` calls `GET /api/health` on localhost and exits 0 or 1.
- The guide recommends a minimum VPS size only after the capacity measurement pending in `docs/deploy.md`.
- Findings and open questions: [docs/research/self-hosting.md](../research/self-hosting.md).
