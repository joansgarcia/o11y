import type { IncomingMessage, ServerResponse } from 'node:http'
import { createServer } from 'node:http'
import process from 'node:process'
import { o11y } from '@geto11y/node'

const PORT = Number(process.env.PORT ?? 3000)
const ORIGIN = `http://127.0.0.1:${PORT}`
const ENDPOINT = process.env.O11Y_ENDPOINT ?? 'http://127.0.0.1:8090'
const INGEST_KEY = process.env.O11Y_INGEST_KEY

interface Route {
  description: string
  run: (url: URL) => string | Promise<string>
}

const routes: Record<string, Route> = {
  '/checkout': {
    description: 'throws with a User, a tag and a Breadcrumb; try ?user=42',
    run: (url) => {
      o11y.setUser({ id: url.searchParams.get('user') ?? 'anonymous' })
      o11y.setTag('feature', 'checkout')
      o11y.addBreadcrumb({
        message: 'cart loaded',
        data: { items: 3 },
      })
      return chargeCard(0)
    },
  },
  '/upstream': {
    description: 'fails after an HTTP call and a console.warn, which leave automatic Breadcrumbs',
    run: async () => {
      const response = await fetch(`${ORIGIN}/inventory`)
      console.warn('inventory answered', response.status)
      throw new Error('inventory is unavailable', {
        cause: new Error(`upstream answered ${response.status}`),
      })
    },
  },
  '/payment': {
    description: 'groups every provider in one Issue with a Custom Group Key; try ?provider=acme',
    run: (url) => {
      const provider = url.searchParams.get('provider') ?? 'acme'
      o11y.captureException(new Error(`payment provider ${provider} timed out`), {
        groupKey: ['payment-timeout'],
        level: 'warning',
        extra: { provider },
      })
      return 'reported as a warning, and the request still succeeded'
    },
  },
  '/uncaught': {
    description: 'throws outside any request: a fatal Event, and the process exits',
    run: () => {
      setImmediate(() => {
        throw new Error('uncaught exception in a timer')
      })
      return 'the process is about to exit; start it again'
    },
  },
  '/rejection': {
    description: 'rejects a promise nobody awaits: a fatal Event, and the process exits',
    run: () => {
      // The missing await is the bug this route shows.
      syncInventory()
      return 'the process is about to exit; start it again'
    },
  },
}

if (!INGEST_KEY) {
  console.error('O11Y_INGEST_KEY is not set: copy .env.example to .env and paste the Ingest Key of a Project.')
  process.exit(1)
}

o11y.init({
  endpoint: ENDPOINT,
  ingestKey: INGEST_KEY,
  environment: 'development',
  release: 'example-node@0.0.0',
  debug: true,
})

const server = createServer((req, res) => o11y.withScope(() => serve(req, res)))

server.listen(PORT, () => {
  process.stdout.write(`example-node listens on ${ORIGIN} and reports to ${ENDPOINT}\n\n${index()}\n`)
})

process.on('SIGINT', shutDown)
process.on('SIGTERM', shutDown)

// What a framework integration would do: report what a route throws, and
// answer 500 instead of taking the process down.
async function serve(req: IncomingMessage, res: ServerResponse): Promise<void> {
  const url = new URL(req.url ?? '/', ORIGIN)
  const route = routes[url.pathname]
  if (!route) {
    respond(res, url.pathname === '/'
      ? 200
      : 404, index())
    return
  }

  o11y.setRequest(req)
  o11y.setTag('route', url.pathname)
  try {
    respond(res, 200, await route.run(url))
  }
  catch (err) {
    const eventId = o11y.captureException(err)
    respond(res, 500, `reported as Event ${eventId}`)
  }
}

async function shutDown(): Promise<void> {
  server.close()
  await o11y.close()
  process.exit(0)
}

function respond(res: ServerResponse, status: number, body: string): void {
  res.writeHead(status, { 'Content-Type': 'text/plain; charset=utf-8' })
  res.end(`${body}\n`)
}

function index(): string {
  return Object.entries(routes)
    .map(([path, route]) => `${ORIGIN}${path}\n  ${route.description}`)
    .join('\n')
}

function chargeCard(amount: number): string {
  if (amount <= 0)
    throw new RangeError(`cannot charge ${amount}`)
  return `charged ${amount}`
}

async function syncInventory(): Promise<never> {
  throw new Error('inventory sync failed')
}
