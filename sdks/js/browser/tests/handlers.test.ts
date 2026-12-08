import type { IngestServer } from '../../node/tests/support/ingest-server.ts'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { startIngestServer } from '../../node/tests/support/ingest-server.ts'
import { captureException, close, flush, init, O11yClient } from '../src/index.ts'

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
  window.addEventListener('error', appListener)
})

afterEach(async () => {
  await close()
  window.removeEventListener('error', appListener)
  window.onerror = null
  window.onunhandledrejection = null
  await server.close()
})

describe('an uncaught error', () => {
  it('is sent as an unhandled error Event and still reaches the application\'s own handler', async () => {
    const seenByApp: unknown[] = []
    window.onerror = (_message, _source, _line, _column, error) => {
      seenByApp.push(error)
    }
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    const error = new RangeError('boom')

    const event = throwUncaught(error)
    await flush()
    const request = await server.next()

    expect(seenByApp).toEqual([error])
    expect(event.defaultPrevented).toBe(false)
    expect(request.schemaErrors).toEqual([])
    expect(request.events).toEqual([
      expect.objectContaining({
        level: 'error',
        handled: false,
        mechanism: 'onerror',
        exceptions: [
          expect.objectContaining({ type: 'RangeError', message: 'boom' }),
        ],
      }),
    ])
  })
})

describe('an unhandled rejection', () => {
  it('is sent as an unhandled error Event and still reaches the application\'s own handler', async () => {
    const seenByApp: unknown[] = []
    window.onunhandledrejection = (event) => {
      seenByApp.push(event.reason)
    }
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    const reason = new TypeError('rejected')

    const event = rejectUnhandled(reason)
    await flush()
    const request = await server.next()

    expect(seenByApp).toEqual([reason])
    expect(event.defaultPrevented).toBe(false)
    expect(request.schemaErrors).toEqual([])
    expect(request.events).toEqual([
      expect.objectContaining({
        level: 'error',
        handled: false,
        mechanism: 'unhandledrejection',
        exceptions: [
          expect.objectContaining({ type: 'TypeError', message: 'rejected' }),
        ],
      }),
    ])
  })
})

describe('a muted cross-origin "Script error."', () => {
  it('is dropped by default, and the next real error is still sent', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    throwUncaught(null, 'Script error.')
    throwUncaught(new Error('real'))
    await flush()

    expect(sentMessages()).toEqual(['real'])
  })

  it('is sent as the protocol says with ignoreScriptErrors: false', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k', ignoreScriptErrors: false })

    throwUncaught(null, 'Script error.')
    await flush()
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.events[0]!.exceptions).toEqual([
      { type: 'Error', message: 'Script error.' },
    ])
  })
})

describe('autoCapture: false', () => {
  it('leaves uncaught errors and rejections alone, and still sends what is captured by hand', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k', autoCapture: false })

    throwUncaught(new Error('uncaught'))
    rejectUnhandled(new Error('rejected'))
    captureException(new Error('by hand'))
    await flush()

    expect(sentMessages()).toEqual(['by hand'])
  })
})

describe('close', () => {
  it('stops capturing uncaught errors and rejections', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    const other = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k', autoCapture: false })

    await close()
    throwUncaught(new Error('uncaught'))
    rejectUnhandled(new Error('rejected'))
    other.captureException(new Error('other client'))
    await other.close()

    expect(sentMessages()).toEqual(['other client'])
  })
})

// Vitest fails the run for an error event that no listener of the page takes.
function appListener(): void {}

function sentMessages(): string[] {
  return server.received.flatMap(request => request.events.map(event => event.exceptions[0].message))
}

function rejectUnhandled(reason: unknown): PromiseRejectionEvent {
  const promise = Promise.reject(reason)
  promise.catch(() => {})
  const event = new PromiseRejectionEvent('unhandledrejection', { promise, reason, cancelable: true })
  window.dispatchEvent(event)
  return event
}

function throwUncaught(error: unknown, message = String(error)): ErrorEvent {
  const event = new ErrorEvent('error', { error, message, cancelable: true })
  window.dispatchEvent(event)
  return event
}
