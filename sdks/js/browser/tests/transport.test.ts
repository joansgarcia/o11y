import type { IngestServer } from '../../node/tests/support/ingest-server.ts'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { startIngestServer } from '../../node/tests/support/ingest-server.ts'
import { O11yClient } from '../src/index.ts'

const KEEPALIVE_QUOTA = 64 * 1024
const MAX_BATCH_BYTES = 60 * 1024
const nodeFetch = globalThis.fetch

let server: IngestServer
let client: O11yClient
let keepalives: (boolean | undefined)[]
let beaconTakes: boolean

beforeEach(async () => {
  server = await startIngestServer()
  keepalives = []
  beaconTakes = true
  // The browser's side of fetch and sendBeacon, which jsdom lacks: both reach the server for real.
  vi.stubGlobal('fetch', (input: RequestInfo | URL, options?: RequestInit) => {
    keepalives.push(options?.keepalive)
    return nodeFetch(input, options)
  })
  navigator.sendBeacon = (url, body) => {
    if (!beaconTakes || byteLength(body as string) > KEEPALIVE_QUOTA)
      return false
    void nodeFetch(url, { method: 'POST', body: body as string })
    return true
  }
})

afterEach(async () => {
  await client.close()
  vi.unstubAllGlobals()
  showPage()
  await server.close()
})

describe('sending with fetch', () => {
  it('keeps each request alive past the page and within 60 KiB', async () => {
    client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    const ids = capture(9, 15_000)
    await client.flush()

    expect(server.received.flatMap(request => request.schemaErrors)).toEqual([])
    expect(server.received.flatMap(request => request.events.map(event => event.event_id))).toEqual(ids)
    expect(server.received.length).toBeGreaterThan(1)
    expect(Math.max(...server.received.map(request => request.bytes))).toBeLessThanOrEqual(MAX_BATCH_BYTES)
    expect(keepalives).toEqual(server.received.map(() => true))
  })

  it('sends an Event that alone is over 60 KiB without keepalive, which the browser would refuse', async () => {
    client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    const [small, big] = [
      ...capture(1, 100),
      ...capture(1, 70_000),
    ]
    await client.flush()

    expect(server.received.map(request => request.events.map(event => event.event_id))).toEqual([
      [small],
      [big],
    ])
    expect(keepalives).toEqual([true, false])
  })
})

describe('when the page is hidden', () => {
  it('hands what is queued to sendBeacon, as text/plain with the Ingest Key in the URL', async () => {
    client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'key 1' })
    const ids = capture(3, 100)

    hidePage()
    const request = await server.next()
    await client.flush()

    expect(request.schemaErrors).toEqual([])
    expect(request.method).toBe('POST')
    expect(request.path).toBe('/api/ingest/events?ingest_key=key%201')
    expect(request.headers['content-type']).toMatch(/^text\/plain\b/)
    expect(request.headers['x-o11y-ingest-key']).toBeUndefined()
    expect(server.received.map(r => r.events.map(event => event.event_id))).toEqual([ids])
  })

  it('splits what is queued into beacons of at most 60 KiB', async () => {
    client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    const ids = capture(9, 15_000)

    hidePage()
    await waitFor(() => server.received.flatMap(request => request.events).length === ids.length)

    expect(server.received.length).toBeGreaterThan(1)
    expect(Math.max(...server.received.map(request => request.bytes))).toBeLessThanOrEqual(MAX_BATCH_BYTES)
    expect(server.received.flatMap(request => request.schemaErrors)).toEqual([])
  })

  it('keeps for fetch what sendBeacon does not take', async () => {
    client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    beaconTakes = false
    const ids = capture(3, 100)

    hidePage()
    await client.flush()

    expect(server.received.map(request => [
      request.headers['x-o11y-ingest-key'],
      request.events.map(event => event.event_id),
    ])).toEqual([
      ['k', ids],
    ])
  })
})

describe('when the page is shown again', () => {
  it('leaves what is queued to the next batch', async () => {
    client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    const ids = capture(3, 100)

    showPage()
    await client.flush()

    expect(server.received.map(request => [
      request.headers['x-o11y-ingest-key'],
      request.events.map(event => event.event_id),
    ])).toEqual([
      ['k', ids],
    ])
  })
})

describe('close', () => {
  it('stops sending when the page is hidden', async () => {
    client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    const beacons: unknown[] = []
    navigator.sendBeacon = (url) => {
      beacons.push(url)
      return true
    }
    server.reply('hang')
    capture(3, 100)

    await client.close(50)
    hidePage()

    expect(beacons).toEqual([])
  })
})

// Each Event carries a stack of about `stackBytes`, so a few of them fill a request.
function capture(count: number, stackBytes: number): (string | undefined)[] {
  return Array.from({ length: count }, (_, i) => {
    const error = new Error(`e${i}`)
    error.stack = `Error: e${i}\n${'x'.repeat(stackBytes)}`
    return client.captureException(error)
  })
}

function hidePage(): void {
  setVisibility('hidden')
}

function showPage(): void {
  setVisibility('visible')
}

function setVisibility(state: DocumentVisibilityState): void {
  Object.defineProperty(document, 'visibilityState', { configurable: true, value: state })
  document.dispatchEvent(new Event('visibilitychange'))
}

function byteLength(text: string): number {
  return new TextEncoder().encode(text).length
}

async function waitFor(condition: () => boolean): Promise<void> {
  const deadline = Date.now() + 2000
  while (!condition() && Date.now() < deadline)
    await new Promise(resolve => setTimeout(resolve, 5))
}
