# Deployment

This guide takes an Operator from nothing to an o11y instance in production with Docker Compose, the one supported way to deploy o11y. o11y needs no database server and no configuration file: every setting is a flag of `o11y serve` with a `O11Y_*` environment variable, and the flag wins over the variable.

## Requirements

- **Docker with Compose**, on linux/amd64 or linux/arm64.
- **A local disk for the volume.** o11y keeps its data in SQLite files in WAL mode and locks the directory with `flock`. Network file systems (NFS, SMB/CIFS, EFS and the like) break both, and can corrupt the data. A block volume attached to the machine, such as EBS or a cloud persistent disk, is a local disk.
- **One o11y container per volume.** A second one on the same volume exits with `data directory ... is in use by another process`. o11y does not scale horizontally ([ADR 0001](adr/0001-sqlite-single-process.md)).

### Capacity

The reference capacity is ~500 Events/s with an ingest p99 under 50 ms on 2 vCPU / 4 GB. The [benchmark](benchmark.md) measures the full ingest endpoint: 500 Events/s with a p99 of 10.4 ms, on a 16 GB macOS host with the server at `GOMAXPROCS=2`. A run on a real 2 vCPU / 4 GB machine is still pending.

## Run it

The image `ghcr.io/joansgarcia/o11y` runs as the `nonroot` user (uid 65532) on a distroless base, and stores its data in the volume `/data`. Tags: `X.Y.Z` for each release, `X.Y` for the newest stable patch of that minor version, and `latest` for the newest stable release. Pre-releases publish only their `X.Y.Z` tag.

```yaml
# docker-compose.yml
services:
  o11y:
    image: ghcr.io/joansgarcia/o11y:0.1
    restart: unless-stopped
    # More than --shutdown-timeout, so Docker never kills a graceful shutdown.
    stop_grace_period: 30s
    ports:
      - "127.0.0.1:8090:8090"
    environment:
      O11Y_LOG_FORMAT: json
    volumes:
      - o11y_data:/data

volumes:
  o11y_data:
    # A fixed name, so the backup commands below find it.
    name: o11y_data
```

```sh
docker compose up -d
curl -fsS http://127.0.0.1:8090/api/health
docker compose logs -f o11y
```

Then [create the first Admin](#create-the-first-admin).

The image already sets `O11Y_HTTP=0.0.0.0:8090` and passes `serve --dir=/data`. To change a setting, set its `O11Y_*` variable under `environment`.

A new named volume takes the right owner from the image. To use a host directory instead, give it to uid 65532 first: `sudo chown 65532:65532 /srv/o11y`.

The port binds to `127.0.0.1`, so only the host reaches o11y. o11y has no built-in TLS, so do not publish the port on a public interface: the Ingest Keys would travel in plain text.

## Create the first Admin

There are two ways, and either one is enough.

**With the installation URL.** While no Admin exists, every start logs an installation URL, `http://<address>/bootstrap?token=<token>`. Open it, with the host you reach o11y on in place of the listen address (`0.0.0.0:8090` in the container), to create the first Admin. The token changes on every start and stops working once that Admin exists.

**With `o11y admin create`**, without a browser. The command needs o11y stopped and a migrated data directory. A start of o11y migrates it, so `migrate apply` is only needed on a volume o11y never started on, or after an upgrade that has not started yet:

```sh
docker compose stop o11y
docker compose run --rm o11y migrate apply --dir=/data
docker compose run --rm o11y admin create ana@example.com --name=Ana --dir=/data
docker compose up -d
```

It asks for the password twice, without echoing it. In a script, pass `--password-stdin` and `-T`, so Compose allocates no terminal, and pipe the password from your secret manager, so it never reaches a file:

```sh
pass show o11y/ana | head -n1 |
  docker compose run --rm -T o11y admin create ana@example.com --password-stdin --dir=/data
```

No flag takes the password. Once an Admin exists, `serve` logs no installation URL.

## Admins from the command line

If no Admin can sign in, replace the password of one. It ends every session of that Admin:

```sh
docker compose stop o11y
docker compose run --rm o11y admin set-password ana@example.com --dir=/data
docker compose start o11y
```

`admin list` only reads, so it also works on a running instance:

```sh
docker compose exec o11y /o11y admin list --dir=/data
```

The commands apply the same rules as the web UI: a valid email that no other Admin has, and a password of at least 10 characters. Unlike an Admin added in the web UI, one created or given a password here does not have to change it at the first sign-in. With o11y running, `create` and `set-password` exit with code `3` and change nothing; with migrations pending, all three fail until you run `migrate apply`.

## Settings

| Flag | Environment variable | Default in the image | Meaning |
|---|---|---|---|
| `--http` | `O11Y_HTTP` | `0.0.0.0:8090` | TCP address to listen on for HTTP |
| `--dir` | `O11Y_DIR` | `/data` | data directory, created if it does not exist |
| `--log-format` | `O11Y_LOG_FORMAT` | `text` | log format: `json` or `text` |
| `--log-level` | `O11Y_LOG_LEVEL` | `info` | minimum log level: `debug`, `info`, `warn` or `error` |
| `--shutdown-timeout` | `O11Y_SHUTDOWN_TIMEOUT` | `10s` | maximum time to wait for a graceful shutdown |
| `--trusted-proxies` | `O11Y_TRUSTED_PROXIES` | none | comma-separated CIDRs of the reverse proxies whose `X-Forwarded-For` and `X-Forwarded-Proto` headers are trusted |
| `--ingest-rate-limit` | `O11Y_INGEST_RATE_LIMIT` | `200` | default rate limit of each Project, in Events/s, with a burst of 5 s of it (at least 100 Events); a Project may override it |
| `--ingest-max-pending` | `O11Y_INGEST_MAX_PENDING` | `100000` | largest backlog of accepted Events not yet processed; beyond it, ingestion answers `503 ingest_overloaded` |
| `--sse-max-connections` | `O11Y_SSE_MAX_CONNECTIONS` | `100` | largest number of open Realtime streams (`GET /api/realtime`); beyond it, a new one answers `503 realtime_overloaded` |

`docker compose run --rm o11y serve --help` lists the same flags. Logs go to stdout.

`GET /api/health` answers `200 {"status":"ok"}` when both databases respond and the writer is alive, and `503` otherwise. The image declares a `HEALTHCHECK`, because the distroless base has no shell or `curl` to run one. It runs `o11y healthcheck`, which calls `GET /api/health` on `O11Y_HTTP` and exits 0 on `200` and 1 otherwise. `docker ps` then shows the container as `healthy` or `unhealthy`. To move the port, change `O11Y_HTTP` rather than passing `--http` to `serve`, so the healthcheck follows it.

## The data directory

```
/data/
├── .lock          held by the running process
├── ingest.db      queue of accepted Events (+ -wal, -shm)
├── data.db        processed data: Projects, Issues, Events (+ -wal, -shm)
└── backups/       snapshots of data.db: o11y-*, pre-restore-* and pre-migrate-*
```

An Event is durable in `ingest.db` once o11y answers `202`. Background workers move it to `data.db`. On shutdown, Events still in `ingest.db` stay there and are processed on the next start, so both files matter for a backup.

The image has no shell, so the commands below reach the volume through a throwaway `alpine` container.

## Backup and restore

There are two ways to back up o11y:

| | `o11y backup` | Offline copy |
|---|---|---|
| o11y keeps running | yes | no |
| Contains | `data.db`: Admins, Projects, Ingest Keys, Issues and processed Events | the whole volume, with the Events still in `ingest.db` |

### Back up a running instance

```sh
docker compose exec o11y /o11y backup --dir=/data
# backup written to /data/backups/o11y-20261204T093000Z.db
docker compose cp o11y:/data/backups/o11y-20261204T093000Z.db .
```

Without Compose, it is `docker exec <container> /o11y backup --dir=/data`. The command only reads `data.db`, and checks the integrity of the copy before it reports it. `--out` writes the copy to another path inside the container; it never overwrites a file. Keep a copy outside the volume. o11y never deletes the files in `backups/`, so remove the old ones.

### Restore a backup

`o11y restore` replaces `data.db`, so stop o11y first. With o11y running it exits with code `3` and changes nothing.

```sh
docker compose stop o11y
docker compose run --rm -v "$PWD":/restore:ro o11y \
  restore /restore/o11y-20261204T093000Z.db --dir=/data
docker compose start o11y
```

For a backup that is still in the volume, drop `-v` and pass its path, `/data/backups/<file>`. The file must be readable by uid 65532.

Before it changes anything, the command checks the integrity of the backup and refuses one with a newer schema than the image; an older one is migrated on the next start. It moves the current `data.db` to `backups/pre-restore-<UTC>.db`, so restoring that file undoes the restore. The exception is a `data.db` too damaged to take its WAL into it: the WAL is then kept as `pre-restore-<UTC>.db-wal`, and `o11y restore` refuses the pair, which is only good for recovery with SQLite tools.

`ingest.db` is kept: the Events still queued in it are processed into the restored data on the next start.

### Offline copy

Stop o11y, copy the volume, and start it again:

```sh
docker compose stop o11y
docker run --rm -v o11y_data:/data:ro -v "$PWD":/backup alpine \
  tar -czf /backup/o11y-$(date +%F).tar.gz -C /data --exclude=.lock .
docker compose start o11y
```

Do not copy the `.db` files of a running instance: the copy can mix two moments and miss the WAL. Use `o11y backup` instead.

To restore it, replace the contents of the volume with the copy:

```sh
docker compose stop o11y
docker run --rm -v o11y_data:/data -v "$PWD":/backup alpine sh -c '
  find /data -mindepth 1 -delete &&
  tar -xzf /backup/o11y-2026-11-27.tar.gz -C /data &&
  chown -R 65532:65532 /data'
docker compose start o11y
```

### The pre-migrate backups

Before a new version migrates the schema of `data.db`, o11y writes a consistent snapshot of it to `backups/pre-migrate-<from>-<to>.db`, where `<from>` and `<to>` are the schema versions. It is the way back if an upgrade goes wrong. It is not a substitute for regular backups: it exists only for migrations, and o11y never deletes old snapshots, so remove them once you trust the new version.

## Upgrade

Migrations run on start, before o11y listens. Take an offline copy, change the tag in `docker-compose.yml`, then:

```sh
docker compose pull
docker compose up -d
```

To migrate before starting the new image, or to check the schema versions without changing anything:

```sh
docker compose stop o11y
docker compose run --rm o11y migrate apply --dir=/data
docker compose run --rm o11y migrate status --dir=/data --json
```

`o11y migrate apply` writes the same pre-migrate snapshot as a start does. It takes the directory lock, so with o11y running it exits with code `3` and changes nothing. `o11y migrate status` only reads, so it also works on a running instance (`docker compose exec o11y /o11y migrate status --dir=/data`).

On SIGTERM, o11y stops accepting requests, commits what it has accepted, and leaves unprocessed Events in `ingest.db` for the next start, within `--shutdown-timeout`. Nothing accepted is lost across the restart.

o11y refuses to start if a file's schema is newer than the image (`... schema version N is newer than this binary supports`), so an accidental downgrade cannot damage the data. To roll back an upgrade that migrated `data.db`:

```sh
docker compose stop o11y
docker run --rm -v o11y_data:/data alpine sh -c '
  mkdir -p /data/rollback &&
  mv /data/data.db* /data/rollback/ &&
  cp /data/backups/pre-migrate-<from>-<to>.db /data/data.db &&
  chown -R 65532:65532 /data'
# Put the old tag back in docker-compose.yml.
docker compose up -d
```

Changes made after the upgrade are lost. If the upgrade also migrated `ingest.db`, the old image refuses it: restore the offline copy you took before the upgrade.
