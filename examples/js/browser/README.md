# Browser example

A page served by Vite that reports its failures to a local o11y server with `@geto11y/browser`. Each button fails in a different way, to see how o11y captures and groups it.

It uses the SDK of this repository, not the one published to npm.

## Run it

From the root of the repository:

```sh
pnpm install
pnpm --filter "./sdks/js/*" build   # the example imports the built SDK

make dev                            # the o11y server and its UI
```

Open the UI that `make dev` printed. The first time, the server logs an installation URL to create the first Admin.

In the UI, create a Project and copy the Ingest Key it shows. In another terminal:

```sh
cp examples/js/browser/.env.example examples/js/browser/.env
# paste the Ingest Key into VITE_O11Y_INGEST_KEY

pnpm --filter @geto11y/example-browser start
```

Open http://localhost:5174, click a button and watch its Issue appear in the UI.

## Buttons

Every Event carries the User of the input and a `button` tag with the button that sent it.

| Button                   | What it shows                                                                               |
| ------------------------ | ------------------------------------------------------------------------------------------- |
| Throw in a click handler | An uncaught error, captured by the `error` listener, with the Breadcrumb of the click       |
| Reject a promise         | An unhandled promise rejection                                                              |
| Fail after a fetch       | A chained error (`cause`), with the automatic Breadcrumbs of a `fetch` and a `console.warn` |
| Fail after navigating    | An error after `history.pushState`, which leaves a navigation Breadcrumb                    |
| Report a warning         | A handled warning with a Custom Group Key: every provider lands in the same Issue           |

Resolve an Issue in the UI and click its button again to see a Regression.

## Line numbers

o11y does not apply source maps yet. The frames point at the JavaScript Vite serves, not at `src/main.ts`, so their line numbers differ from the source. A production build (`vite build`) would make them minified.
