import type { IngestServer } from './support/ingest-server.ts'
import { fileURLToPath } from 'node:url'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { runScript } from './support/child-process.ts'
import { startIngestServer } from './support/ingest-server.ts'

const CAPTURE_AND_RETURN = fileURLToPath(
  new URL('./fixtures/capture-and-return.ts', import.meta.url),
)

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  await server.close()
})

describe('a process that returns without flushing', () => {
  it.each([
    { name: 'Events are waiting for the next batch', events: 3, requests: 0 },
    { name: 'a batch is waiting to be retried', events: 10, requests: 1 },
  ])('exits at once when $name', async ({ events, requests }) => {
    server.reply(503, 503, 503, 503)

    const exit = await runScript(CAPTURE_AND_RETURN, {
      env: {
        O11Y_ENDPOINT: server.endpoint,
        O11Y_EVENTS: String(events),
      },
    })

    expect(exit).toEqual({ code: 0, stderr: '' })
    expect(server.received).toHaveLength(requests)
  })
})
