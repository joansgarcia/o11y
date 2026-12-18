import type { IngestServer } from './support/ingest-server.ts'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { o11y, O11yClient } from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

const STEP_MS = 100
const realSetTimeout = setTimeout

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  vi.useRealTimers()
  await server.close()
})

describe('batching', () => {
  it('sends 10 Events in one batch as soon as the tenth is captured', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    const ids = capture(client, 10)
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.events.map((e) => e.event_id)).toEqual(ids)
  })

  it('holds fewer than 10 Events for about a second, then sends them together', async () => {
    useFakeClock()
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    const ids = capture(client, 3)
    await elapse(800)
    const sentEarly = server.received.length
    await elapse(400)

    expect(sentEarly).toBe(0)
    expect(server.received.map((r) => r.events.map((e) => e.event_id))).toEqual(
      [ids],
    )
  })

  it('never puts more than 100 Events in a batch', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      maxQueueSize: 250,
    })

    capture(client, 250)
    await client.flush()

    expect(server.received.map((r) => r.events.length)).toEqual([
      10, 100, 100, 40,
    ])
    expect(server.received.flatMap((r) => r.schemaErrors)).toEqual([])
  })
})

describe('maxQueueSize', () => {
  it('drops the newest Events once the queue is full', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      maxQueueSize: 5,
    })

    const ids = capture(client, 8)
    await client.flush()

    expect(ids.slice(5)).toEqual([undefined, undefined, undefined])
    expect(
      server.received.flatMap((r) => r.events.map((e) => e.event_id)),
    ).toEqual(ids.slice(0, 5))
  })
})

describe('retries', () => {
  it.each([
    { name: 'a 503', reply: 503 as const },
    { name: 'a 429', reply: 429 as const },
    { name: 'a network failure', reply: 'reset' as const },
  ])('sends the same Events again after $name', async ({ reply }) => {
    useFakeClock()
    server.reply(reply)
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    const ids = capture(client, 10)
    await elapse(2500)

    expect(server.received.map((r) => r.events.map((e) => e.event_id))).toEqual(
      [ids, ids],
    )
  })

  it('gives up on a batch after 3 retries and goes on with the next Events', async () => {
    useFakeClock()
    server.reply(503, 503, 503, 503)
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    capture(client, 10)
    await elapse(20_000)
    const later = capture(client, 10)
    await elapse(STEP_MS)

    expect(server.received).toHaveLength(5)
    expect(server.received[4]!.events.map((e) => e.event_id)).toEqual(later)
  })

  it('waits at least 1 s before the first retry and twice as long before each next one', async () => {
    useFakeClock()
    server.reply(503, 503, 503, 503)
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    capture(client, 10)
    await elapse(20_000)

    const [first, second, third, fourth] = server.received.map(
      (r) => r.receivedAt,
    ) as [number, number, number, number]
    expect(second - first).toBeGreaterThanOrEqual(1000)
    expect(third - second).toBeGreaterThanOrEqual(2000)
    expect(fourth - third).toBeGreaterThanOrEqual(4000)
  })

  it('waits the Retry-After of the response instead of its own backoff', async () => {
    useFakeClock()
    server.reply({ status: 503, retryAfter: 7 })
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    capture(client, 10)
    await elapse(6500)
    const sentBefore = server.received.length
    await elapse(1000)

    expect(sentBefore).toBe(1)
    expect(server.received).toHaveLength(2)
  })

  it('pauses every send after a 429, even a batch that is already full', async () => {
    useFakeClock()
    server.reply({ status: 429, retryAfter: 5 })
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    capture(client, 10)
    await elapse(STEP_MS)
    capture(client, 10)
    await elapse(4500)
    const sentWhilePaused = server.received.length
    await elapse(1000)

    expect(sentWhilePaused).toBe(1)
    expect(server.received.map((r) => r.events.length)).toEqual([10, 10, 10])
  })
})

describe('a batch rejected with 429 for the last time', () => {
  it('still holds the next batch until its Retry-After has passed', async () => {
    useFakeClock()
    const limited = { status: 429 as const, retryAfter: 2 }
    server.reply(limited, limited, limited, limited)
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      maxQueueSize: 20,
    })

    capture(client, 20)
    await elapse(7500)
    const sentWhilePaused = server.received.length
    await elapse(1000)

    expect(sentWhilePaused).toBe(4)
    expect(server.received).toHaveLength(5)
  })
})

describe('flush', () => {
  it('sends what is queued without waiting and resolves true once the server took it', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    const ids = capture(client, 3)
    const drained = await client.flush()

    expect(drained).toBe(true)
    expect(server.received.map((r) => r.events.map((e) => e.event_id))).toEqual(
      [ids],
    )
  })

  it('resolves false when the queue is not empty after timeoutMs', async () => {
    server.reply('hang')
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    capture(client, 3)
    const drained = await client.flush(100)

    expect(drained).toBe(false)
  })

  it('sends what the module functions captured', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    const id = o11y.captureException(new Error('x'))
    const drained = await o11y.flush()

    expect(drained).toBe(true)
    expect(server.received.map((r) => r.events.map((e) => e.event_id))).toEqual(
      [[id]],
    )
  })

  it('resolves true before init, when there is nothing to send', async () => {
    vi.resetModules()
    const fresh = await import('../src/index.ts')

    await expect(fresh.o11y.flush()).resolves.toBe(true)
  })
})

describe('close', () => {
  it('sends what is queued, resolves true and captures nothing afterwards', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    const ids = capture(client, 3)

    const drained = await client.close()
    const idAfterClose = client.captureException(new Error('late'))
    await client.flush()

    expect(drained).toBe(true)
    expect(idAfterClose).toBeUndefined()
    expect(server.received.map((r) => r.events.map((e) => e.event_id))).toEqual(
      [ids],
    )
  })

  it('resolves false and stops retrying when the queue is not empty after timeoutMs', async () => {
    useFakeClock()
    server.reply(503)
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    capture(client, 10)
    await elapse(STEP_MS)

    const closing = client.close(500)
    await elapse(20_000)

    await expect(closing).resolves.toBe(false)
    expect(server.received).toHaveLength(1)
  })

  it('settles a flush that was still waiting as not drained', async () => {
    server.reply('hang')
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    capture(client, 3)

    const flushing = client.flush(5000)
    await client.close(100)

    await expect(flushing).resolves.toBe(false)
  })

  it('disables the module functions', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    await o11y.close()

    expect(o11y.captureException(new Error('x'))).toBeUndefined()
  })
})

function capture(client: O11yClient, count: number): (string | undefined)[] {
  return Array.from({ length: count }, (_, i) =>
    client.captureException(new Error(`e${i}`)),
  )
}

function useFakeClock(): void {
  vi.useFakeTimers({
    toFake: ['setTimeout', 'clearTimeout', 'Date'],
  })
}

async function elapse(ms: number): Promise<void> {
  for (let passed = 0; passed < ms; passed += STEP_MS) {
    await vi.advanceTimersByTimeAsync(STEP_MS)
    await new Promise((resolve) => realSetTimeout(resolve, 2))
  }
}
