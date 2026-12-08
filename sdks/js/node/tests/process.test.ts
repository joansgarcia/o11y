import type { IngestServer } from './support/ingest-server.ts'
import { execFile } from 'node:child_process'
import process from 'node:process'
import { fileURLToPath } from 'node:url'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { startIngestServer } from './support/ingest-server.ts'

const RESOLVE_CORE = fileURLToPath(new URL('./support/resolve-core.ts', import.meta.url))
const CAPTURE_AND_RETURN = fileURLToPath(new URL('./fixtures/capture-and-return.ts', import.meta.url))

interface Exit {
  code: number | null
  stderr: string
}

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

    const exit = await run(CAPTURE_AND_RETURN, {
      O11Y_EVENTS: String(events),
    })

    expect(exit).toEqual({ code: 0, stderr: '' })
    expect(server.received).toHaveLength(requests)
  })
})

function run(script: string, env: Record<string, string>): Promise<Exit> {
  return new Promise((resolve) => {
    const child = execFile(process.execPath, ['--import', RESOLVE_CORE, script], {
      env: {
        ...process.env,
        O11Y_ENDPOINT: server.endpoint,
        ...env,
      },
    }, (_err, _stdout, stderr) => resolve({ code: child.exitCode, stderr }))
  })
}
