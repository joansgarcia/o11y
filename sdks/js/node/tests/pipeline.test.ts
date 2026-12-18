import type { O11yEvent } from '../src/index.ts'
import type { IngestServer } from './support/ingest-server.ts'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { O11yClient } from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  await server.close()
})

describe('serialization', () => {
  it('sends a cycle and a BigInt as text instead of losing the value', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    const cart: Record<string, unknown> = {
      total: 9007199254740993n,
      items: [],
    }
    cart.self = cart
    const shared = { sku: 'a' }

    client.addBreadcrumb({
      type: 'custom',
      data: { cart },
    })
    client.captureException(new Error('x'), {
      extra: { cart, first: shared, second: shared },
    })
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.extra).toEqual({
      cart: { total: '9007199254740993', items: [], self: '[Circular]' },
      first: { sku: 'a' },
      second: { sku: 'a' },
    })
    expect(events[0]!.breadcrumbs[0].data.cart.self).toBe('[Circular]')
  })

  it('describes a thrown object that holds a BigInt', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    client.captureException({ code: 7n })
    await client.flush()
    const { events } = await server.next()

    expect(events[0]!.exceptions[0].message).toBe('{"code":"7"}')
  })
})

describe('sampleRate', () => {
  it('sends no Event and returns no id at 0', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      sampleRate: 0,
    })

    const ids = Array.from({ length: 20 }, () =>
      client.captureException(new Error('x')),
    )
    await client.flush()

    expect(ids).toEqual(Array.from({ length: 20 }).fill(undefined))
    expect(server.received).toHaveLength(0)
  })

  it('sends every Event at 1', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      sampleRate: 1,
    })

    for (let i = 0; i < 20; i++) client.captureException(new Error('x'))
    await client.flush()

    expect(server.received.flatMap((request) => request.events)).toHaveLength(
      20,
    )
  })
})

describe('beforeSend', () => {
  it('sends the Event as the hook returns it', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      beforeSend: (event) => ({
        ...event,
        tags: { ...event.tags, team: 'checkout' },
      }),
    })

    client.captureException(new Error('x'), {
      tags: { region: 'eu' },
    })
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.tags).toEqual({ region: 'eu', team: 'checkout' })
  })

  it('gets the Event already redacted and the exception as it was thrown', async () => {
    const seen: { event?: O11yEvent; original?: unknown } = {}
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      beforeSend: (event, hint) => {
        seen.event = event
        seen.original = hint.originalException
        return event
      },
    })
    const error = new Error('login failed with Bearer abc123')

    client.captureException(error, {
      extra: { password: 'hunter2' },
    })

    expect(seen.original).toBe(error)
    expect(seen.event!.exceptions[0].message).toBe(
      'login failed with Bearer [redacted]',
    )
    expect(seen.event!.extra).toEqual({ password: '[redacted]' })
  })

  it('drops the Event when the hook returns null', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      beforeSend: () => null,
    })

    const id = client.captureException(new Error('x'))
    await client.flush()

    expect(id).toBeUndefined()
    expect(server.received).toHaveLength(0)
  })

  it('sends the Event as it was before the hook when the hook throws', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      debug: true,
      beforeSend: (event) => {
        event.tags = { half: 'done' }
        event.exceptions[0].message = 'rewritten'
        throw new Error('bug in the hook')
      },
    })

    const id = client.captureException(new Error('x'), {
      tags: { region: 'eu' },
    })
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]).toMatchObject({
      event_id: id,
      tags: { region: 'eu' },
      exceptions: [{ message: 'x' }],
    })
    expect(warn.mock.calls.map((call) => call[0])).toContain(
      '[o11y] beforeSend failed, the Event is sent as it was',
    )
    warn.mockRestore()
  })

  it('sends the Event as it was before the hook when what the hook returns cannot be sent', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      beforeSend: () => 'nope' as never,
    })

    client.captureException(new Error('x'))
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.exceptions[0].message).toBe('x')
  })
})

describe('groupKey', () => {
  it('sends the Custom Group Key given to captureException', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    client.captureException(new Error('x'), {
      groupKey: ['checkout', 'payment-declined'],
    })
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.group_key).toEqual(['checkout', 'payment-declined'])
  })

  it('sends the Custom Group Key set in beforeSend', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      beforeSend: (event) => ({
        ...event,
        group_key: ['from-hook'],
      }),
    })

    client.captureException(new Error('x'), {
      groupKey: ['from-call'],
    })
    await client.flush()
    const { events } = await server.next()

    expect(events[0]!.group_key).toEqual(['from-hook'])
  })

  it.each([
    ['is empty', []],
    ['has more than 10 entries', Array.from({ length: 11 }, (_, i) => `k${i}`)],
    ['has an empty entry', ['checkout', '']],
    ['has an entry over 200 characters', ['k'.repeat(201)]],
    ['has an entry that is not a string', ['checkout', 7]],
    ['is not an array', 'checkout'],
  ])(
    'sends the Event without a Custom Group Key that %s',
    async (_case, groupKey) => {
      const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
      const client = new O11yClient({
        endpoint: server.endpoint,
        ingestKey: 'k',
        debug: true,
      })

      const id = client.captureException(new Error('x'), {
        groupKey: groupKey as never,
      })
      await client.flush()
      const { events, schemaErrors } = await server.next()

      expect(schemaErrors).toEqual([])
      expect(events[0]!.event_id).toBe(id)
      expect(events[0]).not.toHaveProperty('group_key')
      expect(warn.mock.calls.map((call) => call[0])).toContain(
        '[o11y] groupKey is not valid, the Event is sent without it',
      )
      warn.mockRestore()
    },
  )

  it('sends the Event without an invalid Custom Group Key set in beforeSend', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      beforeSend: (event) => ({ ...event, group_key: [] as never }),
    })

    const id = client.captureException(new Error('x'))
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.event_id).toBe(id)
    expect(events[0]).not.toHaveProperty('group_key')
  })

  it('counts the 200 characters of an entry as code points', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    client.captureException(new Error('x'), {
      groupKey: ['😀'.repeat(200)],
    })
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.group_key).toEqual(['😀'.repeat(200)])
  })
})

describe('limits', () => {
  it('cuts a request too long to fit in an Event, and keeps the stack', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    client.setRequest({
      method: 'M'.repeat(140_000),
      url: `/cart?state=${'s'.repeat(140_000)}`,
    })

    client.captureException(new Error('x'))
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.request.url).toMatch(/^\/cart\?state=s+$/)
    expect(events[0]!.request.url).toHaveLength(2048)
    expect(events[0]!.request.method).toHaveLength(32)
    expect(events[0]!.exceptions[0].frames).not.toHaveLength(0)
  })

  it('trims what beforeSend makes longer than the protocol allows', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      beforeSend: (event) => {
        event.exceptions[0].message = '😀'.repeat(9000)
        event.tags = Object.fromEntries(
          Array.from({ length: 60 }, (_, i) => [`t${i}`, 'v'.repeat(300)]),
        )
        event.user = {
          id: 'u'.repeat(300),
        }
        event.request = {
          url: `/${'p'.repeat(3000)}`,
        }
        event.extra = {
          blob: 'x'.repeat(20000),
          loop: 1n as never,
        }
        event.breadcrumbs = Array.from({ length: 120 }, (_, i) => ({
          timestamp: event.timestamp,
          type: 'custom',
          message: `${i} ${'m'.repeat(i === 119 ? 2000 : 0)}`,
        }))
        return event
      },
    })

    client.captureException(new Error('x'))
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(events[0]!.exceptions[0].message).toBe('😀'.repeat(8192))
    expect(Object.keys(events[0]!.tags)).toHaveLength(50)
    expect(events[0]!.tags.t0).toHaveLength(200)
    expect(events[0]!.user.id).toHaveLength(200)
    expect(events[0]!.request.url).toHaveLength(2048)
    expect(events[0]!.extra).toBeUndefined()
    expect(events[0]!.breadcrumbs).toHaveLength(100)
    expect(events[0]!.breadcrumbs[99].message).toHaveLength(1024)
    expect(events[0]!.breadcrumbs[99].message.startsWith('119 ')).toBe(true)
  })
})

describe('debug', () => {
  it.each([
    ['sampleRate', { sampleRate: 0 }, '[o11y] Event dropped by sampleRate'],
    [
      'beforeSend',
      {
        beforeSend: () => null,
      },
      '[o11y] Event dropped by beforeSend',
    ],
  ])('says that %s dropped the Event', (_option, options, message) => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      debug: true,
      ...options,
    })

    client.captureException(new Error('x'))

    expect(warn.mock.calls.map((call) => call[0])).toContain(message)
    warn.mockRestore()
  })
})
