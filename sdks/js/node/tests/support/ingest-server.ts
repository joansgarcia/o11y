import type { IncomingMessage, Server } from 'node:http'
import type { AddressInfo } from 'node:net'
import { Buffer } from 'node:buffer'
import { readFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { join } from 'node:path'
import addFormats from 'ajv-formats'
import { Ajv2020 } from 'ajv/dist/2020.js'

const schema = JSON.parse(
  // A path, not a URL: under jsdom the global URL is not the one node:fs takes.
  readFileSync(join(import.meta.dirname, '../../../../../docs/raw/event.schema.json'), 'utf8'),
)

const ajv = new Ajv2020({ allErrors: true, strict: false })
addFormats(ajv)
ajv.addSchema({ ...schema, $id: 'https://o11y.test/event.schema.json' })
const validateBatch = ajv.getSchema('https://o11y.test/event.schema.json#/$defs/batch')!

const ERROR_CODES: Record<number, string> = {
  400: 'invalid_event',
  429: 'rate_limited',
  503: 'ingest_overloaded',
}

export interface RetryReply {
  status: 429 | 503
  retryAfter?: number
}

export type Reply = 202 | 400 | 429 | 503 | 'hang' | 'reset' | RetryReply

export interface ReceivedRequest {
  method: string
  path: string
  headers: IncomingMessage['headers']
  body: unknown
  bytes: number
  events: Record<string, any>[]
  schemaErrors: string[]
  receivedAt: number
}

export interface IngestServer {
  endpoint: string
  reply: (...replies: Reply[]) => void
  next: () => Promise<ReceivedRequest>
  received: ReceivedRequest[]
  close: () => Promise<void>
}

export async function startIngestServer(): Promise<IngestServer> {
  const received: ReceivedRequest[] = []
  const waiting: ((r: ReceivedRequest) => void)[] = []
  const replies: Reply[] = []
  let delivered = 0
  const sockets = new Set<import('node:net').Socket>()

  const server: Server = createServer(async (req, res) => {
    const chunks: Buffer[] = []
    for await (const chunk of req) chunks.push(chunk as Buffer)
    const bytes = Buffer.concat(chunks)
    const raw = bytes.toString('utf8')

    let body: unknown
    let schemaErrors: string[] = []
    try {
      body = JSON.parse(raw)
      if (!validateBatch(body)) {
        schemaErrors = (validateBatch.errors ?? []).map(e => `${e.instancePath} ${e.message}`)
      }
    }
    catch {
      schemaErrors = ['body is not JSON']
    }

    const request: ReceivedRequest = {
      method: req.method ?? '',
      path: req.url ?? '',
      headers: req.headers,
      body,
      bytes: bytes.length,
      events: (body as { events?: Record<string, any>[] } | undefined)?.events ?? [],
      schemaErrors,
      receivedAt: Date.now(),
    }
    received.push(request)
    const waiter = waiting.shift()
    if (waiter) {
      delivered++
      waiter(request)
    }

    const reply = replies.shift() ?? (schemaErrors.length > 0
      ? 400
      : 202)
    if (reply === 'hang')
      return
    if (reply === 'reset') {
      req.socket.destroy()
      return
    }
    const { status, retryAfter }: { status: number, retryAfter?: number } = typeof reply === 'number'
      ? { status: reply }
      : reply
    res.setHeader('Content-Type', 'application/json')
    if (retryAfter !== undefined)
      res.setHeader('Retry-After', String(retryAfter))
    res.writeHead(status).end(JSON.stringify(status === 202
      ? { accepted: request.events.length }
      : {
          error: { code: ERROR_CODES[status], message: 'the batch was not accepted', details: [] },
        }))
  })
  server.on('connection', (socket) => {
    sockets.add(socket)
    socket.on('close', () => sockets.delete(socket))
  })

  await new Promise<void>(resolve => server.listen(0, '127.0.0.1', resolve))
  const { port } = server.address() as AddressInfo

  return {
    endpoint: `http://127.0.0.1:${port}`,
    received,
    reply: (...r) => { replies.push(...r) },
    next: () => {
      const seen = received[delivered]
      if (seen) {
        delivered++
        return Promise.resolve(seen)
      }
      return new Promise(resolve => waiting.push(resolve))
    },
    close: () => new Promise((resolve) => {
      for (const s of sockets) s.destroy()
      server.close(() => resolve())
    }),
  }
}
