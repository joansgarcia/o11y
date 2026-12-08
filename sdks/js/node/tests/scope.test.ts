import type { IngestServer } from './support/ingest-server.ts'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { addBreadcrumb, captureException, init, setTag, setUser, withScope } from '../src/index.ts'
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
  init({ endpoint: server.endpoint, ingestKey: 'k', enabled: false })
  await server.close()
})

async function eventsByMessage(count: number): Promise<Record<string, SentEvent>> {
  const events: Record<string, SentEvent> = {}
  for (let i = 0; i < count; i++) {
    const request = await server.next()
    expect(request.schemaErrors).toEqual([])
    events[request.events[0]!.exceptions[0].message] = request.events[0]!
  }
  return events
}

function breadcrumbMessages(event: SentEvent): string[] {
  return event.breadcrumbs.map((breadcrumb: { message: string }) => breadcrumb.message)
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
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    const identified = gate()
    const queried = gate()
    const handle = (name: string): Promise<void> => withScope(async () => {
      setUser({ id: name })
      setTag('request', name)
      await identified.opened
      addBreadcrumb({ message: `${name} queried` })
      await queried.opened
      captureException(new Error(name))
    })

    const handled = Promise.all([
      handle('a'),
      handle('b'),
    ])
    identified.open()
    queried.open()
    await handled
    const events = await eventsByMessage(2)

    for (const name of ['a', 'b']) {
      expect(events[name]).toMatchObject({
        user: { id: name },
        tags: { request: name },
        breadcrumbs: [
          { message: `${name} queried` },
        ],
      })
    }
  })

  it('starts from the global context and leaves it as it was', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    setTag('region', 'eu')
    addBreadcrumb({ message: 'booted' })

    withScope(() => {
      setTag('request', 'r1')
      addBreadcrumb({ message: 'handled' })
      captureException(new Error('inside'))
    })
    captureException(new Error('outside'))
    const events = await eventsByMessage(2)

    expect(events.inside!.tags).toEqual({ region: 'eu', request: 'r1' })
    expect(breadcrumbMessages(events.inside!)).toEqual(['booted', 'handled'])
    expect(events.outside!.tags).toEqual({ region: 'eu' })
    expect(breadcrumbMessages(events.outside!)).toEqual(['booted'])
  })

  it('still runs the callback before init', async () => {
    vi.resetModules()
    const fresh = await import('../src/index.ts')

    expect(fresh.withScope(() => 'ran')).toBe('ran')
  })
})
