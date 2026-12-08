import type { IngestServer } from './support/ingest-server.ts'
import { Buffer } from 'node:buffer'
import process from 'node:process'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import {
  addBreadcrumb,
  captureException,
  flush,
  init,
  O11yClient,
  setContext,
  setExtra,
  setTag,
  setTags,
  setUser,
} from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

const JWT = 'eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U'

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  init({ endpoint: server.endpoint, ingestKey: 'k', enabled: false })
  await server.close()
})

describe('global context', () => {
  it('goes out with every Event captured after it was set', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    setUser({ id: 'u1' })
    setTag('region', 'eu')
    setTags({ plan: 'pro', tier: 'gold' })
    setExtra('cart', { items: 3 })
    setContext('runtime', { name: 'bun', version: '1.2.0' })

    captureException(new Error('first'))
    captureException(new Error('second'))
    await flush()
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
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    setUser({ id: 'global' })
    setTags({ region: 'eu', plan: 'pro' })
    setExtra('cart', 3)
    setExtra('step', 'browse')

    captureException(new Error('x'), {
      user: { id: 'local' },
      tags: { region: 'us' },
      extra: { step: 'pay' },
    })
    await flush()
    const { events } = await server.next()

    expect(events[0]).toMatchObject({
      user: { id: 'local' },
      tags: { region: 'us', plan: 'pro' },
      extra: { cart: 3, step: 'pay' },
    })
  })

  it('keeps the global User when the one given to captureException is not valid', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    setUser({ id: 'u1' })

    captureException(new Error('x'), {
      user: { id: '' },
    })
    await flush()
    const { events } = await server.next()

    expect(events[0]!.user).toEqual({ id: 'u1' })
  })

  it('keeps the tags given to captureException when the global ones already fill the limit', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    setTags(Object.fromEntries(Array.from({ length: 50 }, (_, i) => [`t${i}`, 'v'])))

    captureException(new Error('x'), {
      tags: { request: 'r1' },
    })
    await flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.tags.request).toBe('r1')
  })

  it('leaves out one extra value it cannot serialize and keeps the rest', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    setExtra('big', 1n)
    setExtra('loop', circular())
    setExtra('cart', 3)

    captureException(new Error('x'), {
      extra: { step: 'pay' },
    })
    await flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.extra).toEqual({ cart: 3, step: 'pay' })
  })

  it('never throws into the host application, whatever it is given', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    const hostile = Object.defineProperty({}, 'region', {
      enumerable: true,
      get: () => {
        throw new Error('getter')
      },
    }) as Record<string, string>

    expect(() => {
      setTags(hostile)
      setContext('os', hostile)
      addBreadcrumb(null as never)
      addBreadcrumb({ data: hostile })
    }).not.toThrow()
    captureException(new Error('x'))
    await flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.contexts.os).toEqual({ name: process.platform })
  })

  it('stops sending what was cleared', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    setUser({ id: 'u1' })
    setContext('os', { name: 'custom' })
    setUser(null)
    setContext('os', null)

    captureException(new Error('x'))
    await flush()
    const { events } = await server.next()

    expect(events[0]!.user).toBeUndefined()
    expect(events[0]!.contexts.os).toEqual({ name: process.platform })
  })
})

describe('addBreadcrumb', () => {
  it('sends the Breadcrumbs from the oldest to the newest', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    const before = Date.now()
    addBreadcrumb({
      type: 'navigation',
      message: 'opened /cart',
      data: { from: '/home' },
    })
    addBreadcrumb({ message: 'clicked pay' })

    captureException(new Error('x'))
    await flush()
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
    expect(Date.parse(events[0]!.breadcrumbs[0].timestamp)).toBeGreaterThanOrEqual(before)
  })

  it.each([
    { name: 'keeps the newest maxBreadcrumbs', maxBreadcrumbs: 3, kept: 3 },
    { name: 'never keeps more than the 100 the protocol accepts', maxBreadcrumbs: 500, kept: 100 },
    { name: 'keeps none when maxBreadcrumbs is 0', maxBreadcrumbs: 0, kept: 0 },
  ])('$name', async ({ maxBreadcrumbs, kept }) => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k', maxBreadcrumbs })
    for (let i = 0; i < 120; i++)
      client.addBreadcrumb({ message: `step ${i}` })

    client.captureException(new Error('x'))
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    const messages = (events[0]!.breadcrumbs ?? []).map((b: { message: string }) => b.message)
    expect(messages).toEqual(Array.from({ length: kept }, (_, i) => `step ${120 - kept + i}`))
  })

  it('trims a message longer than the protocol accepts', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    addBreadcrumb({
      message: 'm'.repeat(2000),
    })
    captureException(new Error('x'))
    await flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.breadcrumbs[0].message).toHaveLength(1024)
  })

  it.each([
    {
      name: 'circular',
      data: circular(),
    },
    {
      name: 'serialized as something other than an object',
      data: new Date(0),
    },
  ])('leaves out data that is $name', async ({ data }) => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    addBreadcrumb({ message: 'm', data: data as Record<string, unknown> })
    captureException(new Error('x'))
    await flush()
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
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    addBreadcrumb({ message: `${'a'.repeat(1000)} ${JWT}` })
    captureException(new Error('x'))
    await flush()
    const { events } = await server.next()

    expect(events[0]!.breadcrumbs[0].message).not.toContain('eyJ')
  })

  it('drops the Breadcrumbs when they would push the Event over the size limit', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    for (let i = 0; i < 50; i++) {
      addBreadcrumb({
        data: {
          blob: 'x'.repeat(10_000),
        },
      })
    }

    captureException(new Error('boom'))
    await flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(Buffer.byteLength(JSON.stringify(events[0]))).toBeLessThanOrEqual(128 * 1024)
    expect(events[0]!.exceptions[0].frames.length).toBeGreaterThan(0)
  })

  it('redacts sensitive values in a Breadcrumb', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    addBreadcrumb({
      type: 'http',
      data: { password: 'hunter2', status: 200 },
    })
    captureException(new Error('x'))
    await flush()
    const { events } = await server.next()

    expect(events[0]!.breadcrumbs[0].data).toEqual({ password: '[redacted]', status: 200 })
  })
})

function circular(): Record<string, unknown> {
  const value: Record<string, unknown> = {}
  value.self = value
  return value
}
