import type { IngestServer } from './support/ingest-server.ts'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { o11y } from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

type SentEvent = Record<string, any>

interface Gate {
  opened: Promise<void>
  open: () => void
}

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  o11y.init({ endpoint: server.endpoint, ingestKey: 'k', enabled: false })
  await server.close()
})

async function eventsByMessage(): Promise<Record<string, SentEvent>> {
  await o11y.flush()
  const request = await server.next()
  expect(request.schemaErrors).toEqual([])
  return Object.fromEntries(
    request.events.map((event) => [event.exceptions[0].message, event]),
  )
}

function breadcrumbMessages(event: SentEvent): string[] {
  return event.breadcrumbs.map(
    (breadcrumb: { message: string }) => breadcrumb.message,
  )
}

function gate(): Gate {
  let open!: () => void
  const opened = new Promise<void>((resolve) => {
    open = resolve
  })
  return { opened, open }
}

describe('withScope', () => {
  it('keeps the context of two concurrent requests apart', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    const identified = gate()
    const queried = gate()
    const handle = (name: string): Promise<void> =>
      o11y.withScope(async () => {
        o11y.setUser({ id: name })
        o11y.setTag('request', name)
        await identified.opened
        o11y.addBreadcrumb({ message: `${name} queried` })
        await queried.opened
        o11y.captureException(new Error(name))
      })

    const handled = Promise.all([handle('a'), handle('b')])
    identified.open()
    queried.open()
    await handled
    const events = await eventsByMessage()

    for (const name of ['a', 'b']) {
      expect(events[name]).toMatchObject({
        user: { id: name },
        tags: { request: name },
        breadcrumbs: [{ message: `${name} queried` }],
      })
    }
  })

  it('inherits the request of the outer scope, and replaces it only inside', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    o11y.withScope(() => {
      o11y.setRequest({ method: 'GET', url: '/outer' })
      o11y.withScope(() => {
        o11y.captureException(new Error('inherited'))
        o11y.setRequest({ method: 'POST', url: '/inner' })
        o11y.captureException(new Error('replaced'))
      })
      o11y.captureException(new Error('after'))
    })
    const events = await eventsByMessage()

    expect(events.inherited!.request).toEqual({ method: 'GET', url: '/outer' })
    expect(events.replaced!.request).toEqual({ method: 'POST', url: '/inner' })
    expect(events.after!.request).toEqual({ method: 'GET', url: '/outer' })
  })

  it('starts from the global context and leaves it as it was', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    o11y.setTag('region', 'eu')
    o11y.addBreadcrumb({ message: 'booted' })

    o11y.withScope(() => {
      o11y.setTag('request', 'r1')
      o11y.addBreadcrumb({ message: 'handled' })
      o11y.captureException(new Error('inside'))
    })
    o11y.captureException(new Error('outside'))
    const events = await eventsByMessage()

    expect(events.inside!.tags).toEqual({ region: 'eu', request: 'r1' })
    expect(breadcrumbMessages(events.inside!)).toEqual(['booted', 'handled'])
    expect(events.outside!.tags).toEqual({ region: 'eu' })
    expect(breadcrumbMessages(events.outside!)).toEqual(['booted'])
  })

  it('still runs the callback before init', async () => {
    vi.resetModules()
    const fresh = await import('../src/index.ts')

    expect(fresh.o11y.withScope(() => 'ran')).toBe('ran')
  })
})
