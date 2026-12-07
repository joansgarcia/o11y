import type { IngestServer } from './support/ingest-server.ts'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { captureException, init, O11yClient } from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

const UUID_V7 = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  init({ endpoint: server.endpoint, ingestKey: 'k', enabled: false })
  await server.close()
})

describe('captureException', () => {
  it('sends a protocol-valid Event and returns its UUID v7 synchronously', async () => {
    init({
      endpoint: server.endpoint,
      ingestKey: 'key-1',
      environment: 'staging',
      release: 'shop@1.2.3',
    })

    const id = captureException(new TypeError('x is undefined'), {
      tags: { region: 'eu' },
      extra: { cart: 3 },
      user: { id: 'u1' },
      level: 'warning',
    })
    const request = await server.next()

    expect(id).toMatch(UUID_V7)
    expect(request.schemaErrors).toEqual([])
    expect(request.method).toBe('POST')
    expect(request.path).toBe('/api/ingest/v1/events')
    expect(request.headers['x-o11y-ingest-key']).toBe('key-1')
    expect(request.events).toHaveLength(1)
    expect(request.events[0]).toMatchObject({
      event_id: id,
      platform: 'node',
      level: 'warning',
      environment: 'staging',
      release: 'shop@1.2.3',
      tags: { region: 'eu' },
      extra: { cart: 3 },
      user: { id: 'u1' },
      exceptions: [
        { type: 'TypeError', message: 'x is undefined' },
      ],
    })
  })

  it('wraps a thrown non-Error as the protocol says', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    captureException('x')
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.events[0]!.exceptions).toEqual([
      { type: 'Error', message: 'x' },
    ])
  })

  it('identifies the SDK by name and package version', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    captureException(new Error('boom'))
    const { events } = await server.next()

    expect(events[0]!.sdk).toEqual({ name: 'o11y.javascript.node', version: '0.1.0' })
  })

  it('sends each cause of the error, outermost first', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    captureException(new Error('outer', {
      cause: new RangeError('inner'),
    }))
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.exceptions.map((e: { type: string }) => e.type)).toEqual(['Error', 'RangeError'])
  })

  it('trims what the protocol limits instead of getting the Event rejected', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    captureException(new Error('m'.repeat(9000)), {
      tags: {
        long: 'v'.repeat(300),
      },
      extra: {
        blob: 'x'.repeat(20000),
      },
    })
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.events[0]!.exceptions[0].message).toHaveLength(8192)
    expect(request.events[0]!.tags.long).toHaveLength(200)
    expect(request.events[0]!.extra).toBeUndefined()
  })

  it('never throws on a circular extra and still reports the error', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    const extra: Record<string, unknown> = {}
    extra.self = extra

    const id = captureException(new Error('boom'), { extra })
    const request = await server.next()

    expect(id).toMatch(UUID_V7)
    expect(request.schemaErrors).toEqual([])
  })
})

describe('without a client', () => {
  it('does nothing and returns undefined before init', () => {
    expect(captureException(new Error('x'))).toBeUndefined()
  })

  it('does nothing when enabled is false', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k', enabled: false })

    const id = captureException(new Error('x'))
    await new Promise(r => setTimeout(r, 50))

    expect(id).toBeUndefined()
    expect(server.received).toHaveLength(0)
  })

  it('does not throw with unusable options', () => {
    expect(() => init({ endpoint: 'not a url', ingestKey: 'k' })).not.toThrow()
    expect(() => captureException(new Error('x'))).not.toThrow()
  })
})

describe('o11yClient', () => {
  it('can be instantiated directly, apart from the module functions', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'direct' })

    const id = client.captureException(new Error('x'))
    const request = await server.next()

    expect(request.headers['x-o11y-ingest-key']).toBe('direct')
    expect(request.events[0]!.event_id).toBe(id)
  })
})

describe('endpoint with a path prefix', () => {
  it('keeps the prefix when it posts', async () => {
    const client = new O11yClient({ endpoint: `${server.endpoint}/o11y/`, ingestKey: 'k' })

    client.captureException(new Error('x'))
    const request = await server.next()

    expect(request.path).toBe('/o11y/api/ingest/v1/events')
  })
})

describe('transport failures', () => {
  it('survives a 400 reply', async () => {
    server.reply(400)
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    expect(() => client.captureException(new Error('x'))).not.toThrow()
    await server.next()
  })

  it('gives up on a server that never answers, within the total timeout', async () => {
    server.reply('hang')
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k', timeoutMs: 100 })

    client.captureException(new Error('x'))
    await server.next()

    await expect(client.flush()).resolves.toBeUndefined()
  })

  it('survives an unreachable server', async () => {
    const client = new O11yClient({ endpoint: 'http://127.0.0.1:1', ingestKey: 'k' })

    expect(() => client.captureException(new Error('x'))).not.toThrow()
    await expect(client.flush()).resolves.toBeUndefined()
  })
})
