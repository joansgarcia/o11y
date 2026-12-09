# Node example

A small HTTP server that reports its failures to a local o11y server with `@geto11y/node`. Each route fails in a different way, to see how o11y captures and groups it.

It uses the SDK of this repository, not the one published to npm.

## Run it

From the root of the repository:

```sh
pnpm install
pnpm --filter "./sdks/js/*" build   # the example imports the built SDK

make dev                            # the o11y server and its UI
```

Open the UI that `make dev` printed. The first time, the server logs an installation URL to create the first Admin.

In the UI, create a Project and copy the Ingest Key it shows. The `o11y project create` command does the same, but only while the server is stopped: one process owns the data directory.

In another terminal:

```sh
cp examples/js/node/.env.example examples/js/node/.env
# paste the Ingest Key into O11Y_INGEST_KEY

pnpm --filter @geto11y/example-node start
```

Request a route and watch its Issue appear in the UI:

```sh
curl "http://127.0.0.1:3000/checkout?user=42"
```

## Routes

| Route                    | What it shows                                                                                  |
| ------------------------ | ---------------------------------------------------------------------------------------------- |
| `/checkout?user=42`      | An error a request handler throws, with a User, tags and a manual Breadcrumb                   |
| `/upstream`              | A chained error (`cause`), with the automatic Breadcrumbs of an HTTP call and a `console.warn` |
| `/payment?provider=acme` | A handled warning with a Custom Group Key: every provider lands in the same Issue              |
| `/uncaught`              | An uncaught exception: a fatal Event, sent before the process exits                            |
| `/rejection`             | An unhandled promise rejection: a fatal Event, sent before the process exits                   |

After `/uncaught` or `/rejection`, start the example again. Resolve an Issue in the UI and request its route once more to see a Regression.
