import type { IngestServer } from './support/ingest-server.ts'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import pkg from '../package.json' with { type: 'json' }
import { o11y, O11yClient } from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

const UUID_V7 =
  /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  vi.useRealTimers()
  o11y.init({ endpoint: server.endpoint, ingestKey: 'k', enabled: false })
  await server.close()
})

describe('captureException', () => {
  it('sends a protocol-valid Event and returns its UUID v7 synchronously', async () => {
    o11y.init({
      endpoint: server.endpoint,
      ingestKey: 'key-1',
      environment: 'staging',
      release: 'shop@1.2.3',
    })

    const id = o11y.captureException(new TypeError('x is undefined'), {
      tags: { region: 'eu' },
      extra: { cart: 3 },
      user: { id: 'u1' },
      level: 'warning',
    })
    await o11y.flush()
    const request = await server.next()

    expect(id).toMatch(UUID_V7)
    expect(request.schemaErrors).toEqual([])
    expect(request.method).toBe('POST')
    expect(request.path).toBe('/api/ingest/events')
    expect(request.headers['x-o11y-ingest-key']).toBe('key-1')
    expect(request.events).toHaveLength(1)
    expect(request.events[0]).toMatchObject({
      event_id: id,
      platform: 'node',
      sdk: { name: 'o11y.javascript.node', version: pkg.version },
      level: 'warning',
      environment: 'staging',
      release: 'shop@1.2.3',
      tags: { region: 'eu' },
      extra: { cart: 3 },
      user: { id: 'u1' },
      exceptions: [{ type: 'TypeError', message: 'x is undefined' }],
    })
  })

  it('starts each event_id with the time of the capture, so ids sort by time', () => {
    vi.useFakeTimers({
      toFake: ['Date'],
    })
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    vi.setSystemTime(new Date('2026-12-08T10:00:00.000Z'))
    const first = o11y.captureException(new Error('first'))
    vi.setSystemTime(new Date('2026-12-08T10:00:00.001Z'))
    const second = o11y.captureException(new Error('second'))

    expect(first).toMatch(/^01a25518-8500-7/)
    expect(second).toMatch(/^01a25518-8501-7/)
    expect(first).not.toBe(second)
  })

  it('wraps a thrown non-Error as the protocol says', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    o11y.captureException('x')
    await o11y.flush()
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.events[0]!.exceptions).toEqual([
      { type: 'Error', message: 'x' },
    ])
  })

  it('sends each cause of the error, outermost first', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    o11y.captureException(
      new Error('outer', {
        cause: new RangeError('inner'),
      }),
    )
    await o11y.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.exceptions.map((e: { type: string }) => e.type)).toEqual([
      'Error',
      'RangeError',
    ])
  })

  it('trims what the protocol limits instead of getting the Event rejected', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    o11y.captureException(new Error('m'.repeat(9000)), {
      tags: {
        long: 'v'.repeat(300),
      },
      extra: {
        blob: 'x'.repeat(20000),
      },
    })
    await o11y.flush()
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.events[0]!.exceptions[0].message).toHaveLength(8192)
    expect(request.events[0]!.tags.long).toHaveLength(200)
    expect(request.events[0]!.extra).toBeUndefined()
  })
})

describe('without a client', () => {
  it('does nothing and returns undefined before init', async () => {
    vi.resetModules()
    const fresh = await import('../src/index.ts')

    expect(fresh.o11y.captureException(new Error('x'))).toBeUndefined()
  })

  it('does nothing when enabled is false', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k', enabled: false })

    const id = o11y.captureException(new Error('x'))
    await new Promise((r) => setTimeout(r, 50))

    expect(id).toBeUndefined()
    expect(server.received).toHaveLength(0)
  })

  it('stays a no-op when init gets an endpoint that is not a URL', () => {
    expect(() =>
      o11y.init({ endpoint: 'not a url', ingestKey: 'k' }),
    ).not.toThrow()
    expect(o11y.captureException(new Error('x'))).toBeUndefined()
  })
})

describe('endpoint with a path prefix', () => {
  it('keeps the prefix when it posts', async () => {
    const client = new O11yClient({
      endpoint: `${server.endpoint}/o11y/`,
      ingestKey: 'k',
    })

    client.captureException(new Error('x'))
    await client.flush()
    const request = await server.next()

    expect(request.path).toBe('/o11y/api/ingest/events')
  })
})

describe('transport failures', () => {
  it('drops the Event after a 400 instead of sending it again', async () => {
    server.reply(400)
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    client.captureException(new Error('x'))
    await client.flush()

    expect(server.received).toHaveLength(1)
  })

  it('sends the Event again when the server has not answered within timeoutMs', async () => {
    server.reply('hang')
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      timeoutMs: 100,
    })

    const id = client.captureException(new Error('x'))
    await client.flush(3000)

    expect(server.received.map((r) => r.events[0]!.event_id)).toEqual([id, id])
  })

  it('does not crash when the server is unreachable', async () => {
    const client = new O11yClient({
      endpoint: 'http://127.0.0.1:1',
      ingestKey: 'k',
    })

    const id = client.captureException(new Error('x'))

    expect(id).toMatch(UUID_V7)
    await expect(client.flush(100)).resolves.toBe(false)
  })
})

describe('captureException handled', () => {
  it('sends handled false when the context says so, keeping the manual mechanism', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    o11y.captureException(new Error('boom'), { handled: false })
    await o11y.flush()
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.events[0]).toMatchObject({
      handled: false,
      mechanism: 'manual',
    })
  })

  it('keeps handled true when the context does not set it', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    o11y.captureException(new Error('boom'))
    await o11y.flush()
    const request = await server.next()

    expect(request.events[0]).toMatchObject({
      handled: true,
      mechanism: 'manual',
    })
  })
})
