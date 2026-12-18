import type { IngestServer } from '../../node/tests/support/ingest-server.ts'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { startIngestServer } from '../../node/tests/support/ingest-server.ts'
import pkg from '../package.json' with { type: 'json' }
import { o11y } from '../src/index.ts'

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  await o11y.close()
  await server.close()
})

describe('captureException', () => {
  it('sends a protocol-valid Event from the browser SDK with the Ingest Key in the header', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'key-1' })

    const id = o11y.captureException(new TypeError('x is undefined'))
    await o11y.flush()
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.method).toBe('POST')
    expect(request.path).toBe('/api/ingest/events')
    expect(request.headers['x-o11y-ingest-key']).toBe('key-1')
    expect(request.events).toEqual([
      expect.objectContaining({
        event_id: id,
        platform: 'browser',
        sdk: { name: 'o11y.javascript.browser', version: pkg.version },
        handled: true,
        mechanism: 'manual',
        exceptions: [
          expect.objectContaining({
            type: 'TypeError',
            message: 'x is undefined',
          }),
        ],
      }),
    ])
  })

  it("marks as in_app only the frames of the page's own origin", async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    const error = new Error('boom')
    error.stack = [
      'Error: boom',
      `    at pay (${location.origin}/assets/app.js:10:5)`,
      '    at track (https://cdn.analytics.example/v2/tracker.js:1:900)',
      '    at dev (webpack-internal:///./src/checkout.ts:4:2)',
    ].join('\n')

    o11y.captureException(error)
    await o11y.flush()
    const request = await server.next()

    expect(
      request.events[0]!.exceptions[0].frames.map(
        (frame: Record<string, unknown>) => [frame.function, frame.in_app],
      ),
    ).toEqual([
      ['pay', true],
      ['track', false],
      ['dev', true],
    ])
  })
})
