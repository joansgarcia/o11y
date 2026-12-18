# Express example

A small Express app that reports its failures to a local o11y server with `@geto11y/express`.

It uses the SDK of this repository, not the one published to npm.

## Run it

From the root of the repository:

```sh
pnpm install

make dev                            # the o11y server and its UI
```

In the UI, create a Project and copy its Ingest Key. Then, in another terminal:

```sh
cp examples/js/express/.env.example examples/js/express/.env
# paste the Ingest Key into O11Y_INGEST_KEY

pnpm --filter @geto11y/example-express start                # builds the SDK it imports, then starts
```

Request a failing route and watch its Issue appear in the UI:

```sh
curl "http://127.0.0.1:3000/orders/7?user=42"
```

## Routes

| Route               | What it shows                                                                     |
| ------------------- | --------------------------------------------------------------------------------- |
| `/orders/7?user=42` | An error a sync route throws, with a User and the `route` tag (`GET /orders/:id`) |
| `/missing`          | A 404: not captured by default, see `shouldCapture`                               |
