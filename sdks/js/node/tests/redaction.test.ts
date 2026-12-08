import type { CaptureContext } from '../src/index.ts'
import type { IngestServer } from './support/ingest-server.ts'
import { readdirSync, readFileSync } from 'node:fs'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { O11yClient } from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

const FIXTURES = new URL('../../../../docs/raw/fixtures/redaction/', import.meta.url)

interface FixtureException {
  type: string
  message: string
  raw_stack?: string | undefined
}

interface FixtureEvent {
  exceptions: FixtureException[]
  tags?: Record<string, string> | undefined
  extra?: Record<string, unknown> | undefined
  user?: { id: string } | undefined
}

interface Fixture {
  name: string
  description: string
  terms?: string[]
  input: FixtureEvent
  output: FixtureEvent
}

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  await server.close()
})

describe('redaction', () => {
  it.each(loadFixtures())('sends $name as the contract stores it', async (fixture) => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      redactKeys: fixture.terms ?? [],
    })

    client.captureException(toError(fixture.input.exceptions), toContext(fixture.input))
    await client.flush()
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(carried(request.events[0] as FixtureEvent)).toEqual(carried(fixture.output))
  })

  it('keeps the default terms when redactKeys adds its own', async () => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      redactKeys: ['order-ref'],
    })

    client.captureException(new Error('x'), {
      extra: { password: 'hunter2', order_ref: 'A-1' },
    })
    await client.flush()
    const request = await server.next()

    expect(request.events[0]!.extra).toEqual({ password: '[redacted]', order_ref: '[redacted]' })
  })

  it('keeps a message that Redaction lengthens within the protocol limit', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    client.captureException(new Error('Bearer a '.repeat(900)))
    await client.flush()
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.events[0]!.exceptions[0].message).toContain('Bearer [redacted]')
  })
})

function loadFixtures(): Fixture[] {
  return readdirSync(FIXTURES)
    .filter(file => file.endsWith('.json'))
    .sort()
    .map(file => ({
      ...JSON.parse(readFileSync(new URL(file, FIXTURES), 'utf8')) as Omit<Fixture, 'name'>,
      name: file,
    }))
}

function toError(exceptions: FixtureException[]): Error {
  const [first, ...causes] = exceptions
  const error = new Error(first!.message, causes.length > 0
    ? {
        cause: toError(causes),
      }
    : undefined)
  error.name = first!.type
  if (first!.raw_stack === undefined)
    delete error.stack
  else
    error.stack = first!.raw_stack
  return error
}

function toContext(event: FixtureEvent): CaptureContext {
  const context: CaptureContext = {}
  if (event.tags)
    context.tags = event.tags
  if (event.extra)
    context.extra = event.extra
  if (event.user)
    context.user = event.user
  return context
}

// The parts of an Event that captureException can carry today. Breadcrumbs,
// request and contexts.browser join when the SDK can emit them.
function carried(event: FixtureEvent): FixtureEvent {
  return {
    exceptions: event.exceptions.map(({ type, message, raw_stack }) => ({ type, message, raw_stack })),
    tags: event.tags,
    extra: event.extra,
    user: event.user,
  }
}
