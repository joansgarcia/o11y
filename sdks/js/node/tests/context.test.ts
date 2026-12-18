import type { IngestServer } from './support/ingest-server.ts'
import { Buffer } from 'node:buffer'
import process from 'node:process'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { o11y, O11yClient } from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

const JWT =
  'eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U'

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  o11y.init({ endpoint: server.endpoint, ingestKey: 'k', enabled: false })
  await server.close()
})

describe('global context', () => {
  it('goes out with every Event captured after it was set', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    o11y.setUser({ id: 'u1' })
    o11y.setTag('region', 'eu')
    o11y.setTags({ plan: 'pro', tier: 'gold' })
    o11y.setExtra('cart', { items: 3 })
    o11y.setContext('runtime', { name: 'bun', version: '1.2.0' })

    o11y.captureException(new Error('first'))
    o11y.captureException(new Error('second'))
    await o11y.flush()
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.events).toHaveLength(2)
    for (const event of request.events) {
      expect(event).toMatchObject({
        user: { id: 'u1' },
        tags: { region: 'eu', plan: 'pro', tier: 'gold' },
        extra: {
          cart: { items: 3 },
        },
        contexts: {
          runtime: { name: 'bun', version: '1.2.0' },
          os: { name: process.platform },
        },
      })
    }
  })

  it('yields to the context given to captureException, key by key', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    o11y.setUser({ id: 'global' })
    o11y.setTags({ region: 'eu', plan: 'pro' })
    o11y.setExtra('cart', 3)
    o11y.setExtra('step', 'browse')

    o11y.captureException(new Error('x'), {
      user: { id: 'local' },
      tags: { region: 'us' },
      extra: { step: 'pay' },
    })
    await o11y.flush()
    const { events } = await server.next()

    expect(events[0]).toMatchObject({
      user: { id: 'local' },
      tags: { region: 'us', plan: 'pro' },
      extra: { cart: 3, step: 'pay' },
    })
  })

  it('keeps the global User when the one given to captureException is not valid', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    o11y.setUser({ id: 'u1' })

    o11y.captureException(new Error('x'), {
      user: { id: '' },
    })
    await o11y.flush()
    const { events } = await server.next()

    expect(events[0]!.user).toEqual({ id: 'u1' })
  })

  it('keeps the tags given to captureException when the global ones already fill the limit', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    o11y.setTags(
      Object.fromEntries(Array.from({ length: 50 }, (_, i) => [`t${i}`, 'v'])),
    )

    o11y.captureException(new Error('x'), {
      tags: { request: 'r1' },
    })
    await o11y.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.tags.request).toBe('r1')
  })

  it('leaves out one extra value it cannot serialize and keeps the rest', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    o11y.setExtra('broken', {
      toJSON: () => {
        throw new Error('toJSON')
      },
    })
    o11y.setExtra('cart', 3)

    o11y.captureException(new Error('x'), {
      extra: { step: 'pay' },
    })
    await o11y.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.extra).toEqual({ cart: 3, step: 'pay' })
  })

  it('never throws into the host application, whatever it is given', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    const hostile = Object.defineProperty({}, 'region', {
      enumerable: true,
      get: () => {
        throw new Error('getter')
      },
    }) as Record<string, string>

    expect(() => {
      o11y.setTags(hostile)
      o11y.setContext('os', hostile)
      o11y.addBreadcrumb(null as never)
      o11y.addBreadcrumb({ data: hostile })
    }).not.toThrow()
    o11y.captureException(new Error('x'))
    await o11y.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.contexts.os).toEqual({ name: process.platform })
  })

  it('stops sending what was cleared', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    o11y.setUser({ id: 'u1' })
    o11y.setContext('os', { name: 'custom' })
    o11y.setUser(null)
    o11y.setContext('os', null)

    o11y.captureException(new Error('x'))
    await o11y.flush()
    const { events } = await server.next()

    expect(events[0]!.user).toBeUndefined()
    expect(events[0]!.contexts.os).toEqual({ name: process.platform })
  })
})

describe('setRequest', () => {
  it('sends only the url and method of a whole request object, as they were when it was set', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    const incoming = {
      method: 'POST',
      url: '/api/cart',
      headers: { cookie: 'sid=1' },
    }

    o11y.setRequest(incoming)
    // Express rewrites req.url while a mounted router runs.
    incoming.url = '/cart'
    o11y.captureException(new Error('x'))
    await o11y.flush()
    const { events } = await server.next()

    expect(events[0]!.request).toEqual({ method: 'POST', url: '/api/cart' })
  })

  it.each([
    {
      name: 'leaves out a url that is not a string',
      next: {
        method: 'GET',
        url: new URL('https://shop.example/'),
      },
      sent: { method: 'GET' },
    },
    {
      name: 'does not keep the previous request when the new one is not valid',
      next: 'GET /cart',
      sent: undefined,
    },
    {
      name: 'does not keep the previous request when reading the new one throws',
      next: {
        get url() {
          throw new Error('not readable')
        },
      },
      sent: undefined,
    },
    {
      name: 'stops sending the request once it is cleared',
      next: null,
      sent: undefined,
    },
  ])('$name', async ({ next, sent }) => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    o11y.setRequest({ method: 'POST', url: '/previous' })

    o11y.setRequest(next as never)
    o11y.captureException(new Error('x'))
    await o11y.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.request).toEqual(sent)
  })
})

describe('addBreadcrumb', () => {
  it('sends the Breadcrumbs from the oldest to the newest', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    const before = Date.now()
    o11y.addBreadcrumb({
      type: 'navigation',
      message: 'opened /cart',
      data: { from: '/home' },
    })
    o11y.addBreadcrumb({ message: 'clicked pay' })

    o11y.captureException(new Error('x'))
    await o11y.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'navigation',
        message: 'opened /cart',
        data: { from: '/home' },
      },
      {
        timestamp: expect.any(String),
        type: 'custom',
        message: 'clicked pay',
      },
    ])
    expect(
      Date.parse(events[0]!.breadcrumbs[0].timestamp),
    ).toBeGreaterThanOrEqual(before)
  })

  it.each([
    { name: 'keeps the newest maxBreadcrumbs', maxBreadcrumbs: 3, kept: 3 },
    {
      name: 'never keeps more than the 100 the protocol accepts',
      maxBreadcrumbs: 500,
      kept: 100,
    },
    { name: 'keeps none when maxBreadcrumbs is 0', maxBreadcrumbs: 0, kept: 0 },
  ])('$name', async ({ maxBreadcrumbs, kept }) => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      maxBreadcrumbs,
    })
    for (let i = 0; i < 120; i++) client.addBreadcrumb({ message: `step ${i}` })

    client.captureException(new Error('x'))
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    const messages = (events[0]!.breadcrumbs ?? []).map(
      (b: { message: string }) => b.message,
    )
    expect(messages).toEqual(
      Array.from({ length: kept }, (_, i) => `step ${120 - kept + i}`),
    )
  })

  it('trims a message longer than the protocol accepts', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    o11y.addBreadcrumb({
      message: 'm'.repeat(2000),
    })
    o11y.captureException(new Error('x'))
    await o11y.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.breadcrumbs[0].message).toHaveLength(1024)
  })

  it('leaves out data that is serialized as something other than an object', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    o11y.addBreadcrumb({
      message: 'm',
      data: new Date(0) as never,
    })
    o11y.captureException(new Error('x'))
    await o11y.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'custom',
        message: 'm',
      },
    ])
  })

  it('redacts a secret that the message limit would have cut in half', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    o11y.addBreadcrumb({ message: `${'a'.repeat(1000)} ${JWT}` })
    o11y.captureException(new Error('x'))
    await o11y.flush()
    const { events } = await server.next()

    expect(events[0]!.breadcrumbs[0].message).not.toContain('eyJ')
  })

  it('drops the Breadcrumbs when they would push the Event over the size limit', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    for (let i = 0; i < 50; i++) {
      o11y.addBreadcrumb({
        data: {
          blob: 'x'.repeat(10_000),
        },
      })
    }

    o11y.captureException(new Error('boom'))
    await o11y.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(Buffer.byteLength(JSON.stringify(events[0]))).toBeLessThanOrEqual(
      128 * 1024,
    )
    expect(events[0]!.exceptions[0].frames.length).toBeGreaterThan(0)
  })

  it('redacts sensitive values in a Breadcrumb', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    o11y.addBreadcrumb({
      type: 'http',
      data: { password: 'hunter2', status: 200 },
    })
    o11y.captureException(new Error('x'))
    await o11y.flush()
    const { events } = await server.next()

    expect(events[0]!.breadcrumbs[0].data).toEqual({
      password: '[redacted]',
      status: 200,
    })
  })
})
