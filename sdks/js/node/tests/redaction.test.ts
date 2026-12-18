import type { CaptureContext } from '../src/index.ts'
import type { IngestServer } from './support/ingest-server.ts'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { O11yClient } from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

interface CaseException {
  type: string
  message: string
  raw_stack?: string | undefined
}

interface CaseEvent {
  exceptions: CaseException[]
  tags?: Record<string, string> | undefined
  extra?: Record<string, unknown> | undefined
  user?: { id: string } | undefined
  request?: { url?: string; method?: string } | undefined
}

interface RedactionCase {
  name: string
  terms?: string[]
  input: CaseEvent
  output: CaseEvent
}

const R = '[redacted]'

const CASES: RedactionCase[] = [
  {
    name: 'sensitive keys in tags and extra',
    input: {
      exceptions: [{ type: 'TypeError', message: 'x is undefined' }],
      tags: { auth_header: 'x', plan: 'pro' },
      extra: {
        user_password: 'hunter2',
        'X-Api-Key': 'abc123',
        author: 'ann',
        order: 42,
        nested: {
          'Session-Id': 's-1',
          list: [{ token: 't-1', plan: 'pro' }],
          Private_Key: { pem: '---' },
        },
      },
    },
    output: {
      exceptions: [{ type: 'TypeError', message: 'x is undefined' }],
      tags: { auth_header: R, plan: 'pro' },
      extra: {
        user_password: R,
        'X-Api-Key': R,
        author: R,
        order: 42,
        nested: {
          'Session-Id': R,
          list: [{ token: R, plan: 'pro' }],
          Private_Key: R,
        },
      },
    },
  },
  {
    name: 'only card numbers that pass Luhn',
    input: {
      exceptions: [
        {
          type: 'Error',
          message:
            'orders 4111111111111112 and 4111111111111111, id 123456789012',
        },
      ],
    },
    output: {
      exceptions: [
        {
          type: 'Error',
          message: `orders 4111111111111112 and ${R}, id 123456789012`,
        },
      ],
    },
  },
  {
    name: 'cards, Bearer tokens and JWTs as fragments',
    input: {
      exceptions: [
        {
          type: 'PaymentError',
          message:
            'charge failed for 4111 1111 1111 1111 with Bearer abc.def-123',
          raw_stack:
            'PaymentError: session eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U\n    at charge (billing/charge.js:10:5)',
        },
      ],
      extra: {
        note: 'paid with 4242-4242-4242-4242 today',
        items: ['card 5555555555554444'],
      },
    },
    output: {
      exceptions: [
        {
          type: 'PaymentError',
          message: `charge failed for ${R} with Bearer ${R}`,
          raw_stack: `PaymentError: session ${R}\n    at charge (billing/charge.js:10:5)`,
        },
      ],
      extra: {
        note: `paid with ${R} today`,
        items: [`card ${R}`],
      },
    },
  },
  {
    name: 'sensitive query parameters in URLs',
    input: {
      exceptions: [{ type: 'TypeError', message: 'x is undefined' }],
      extra: { callback: 'https://hooks.example.com/notify?secret=s&id=7' },
      request: { method: 'GET', url: '/cart?token=abc&page=2' },
    },
    output: {
      exceptions: [{ type: 'TypeError', message: 'x is undefined' }],
      extra: { callback: `https://hooks.example.com/notify?secret=${R}&id=7` },
      request: { method: 'GET', url: `/cart?token=${R}&page=2` },
    },
  },
  {
    name: 'the extra terms of redactKeys',
    terms: ['order-ref'],
    input: {
      exceptions: [{ type: 'TypeError', message: 'x is undefined' }],
      tags: { orderref: 'x' },
      extra: { order_ref: 'A-1', OrderRef2: 'B-2', total: 10 },
    },
    output: {
      exceptions: [{ type: 'TypeError', message: 'x is undefined' }],
      tags: { orderref: R },
      extra: { order_ref: R, OrderRef2: R, total: 10 },
    },
  },
  {
    name: 'emails and IPs as sent',
    input: {
      exceptions: [
        { type: 'Error', message: 'user ann@example.com from 10.0.0.1 failed' },
      ],
      extra: { email: 'ann@example.com', ip: '10.0.0.1' },
      user: { id: 'ann@example.com' },
    },
    output: {
      exceptions: [
        { type: 'Error', message: 'user ann@example.com from 10.0.0.1 failed' },
      ],
      extra: { email: 'ann@example.com', ip: '10.0.0.1' },
      user: { id: 'ann@example.com' },
    },
  },
]

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  await server.close()
})

describe('redaction', () => {
  it.each(CASES)('redacts $name', async (c) => {
    const client = new O11yClient({
      endpoint: server.endpoint,
      ingestKey: 'k',
      redactKeys: c.terms ?? [],
    })

    client.setRequest(c.input.request ?? null)
    client.captureException(toError(c.input.exceptions), toContext(c.input))
    await client.flush()
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(carried(request.events[0] as CaseEvent)).toEqual(carried(c.output))
  })

  it.each([
    {
      name: 'a parameter of the fragment',
      url: '/cb?page=2#access_token=abc&state=1',
      sent: `/cb?page=2#access_token=${R}&state=1`,
    },
    {
      name: 'a parameter of the fragment without a query',
      url: '/cb#access_token=abc',
      sent: `/cb#access_token=${R}`,
    },
    {
      name: 'a parameter of a route in the fragment',
      url: '/#/session?page=2&token=abc',
      sent: `/#/session?page=2&token=${R}`,
    },
    {
      name: 'the user and password without a scheme',
      url: '//ann:pa55@shop.example/cart',
      sent: `//${R}@shop.example/cart`,
    },
    {
      name: 'a parameter of a URL inside another',
      url: '/login?next=/cart?token=abc&page=2',
      sent: `/login?next=/cart?token=${R}&page=2`,
    },
    {
      name: 'a parameter of an encoded URL inside another',
      url: '/login?next=%2Fcart%3Fid%3D7%26token%3Dabc&page=2',
      sent: `/login?next=${encodeURIComponent(`/cart?id=7&token=${R}`)}&page=2`,
    },
    {
      name: 'the whole value when it holds separators',
      url: '/cart?token=a?b=c%26d&page=2',
      sent: `/cart?token=${R}&page=2`,
    },
    {
      name: 'nothing in a URL without sensitive values',
      url: '/session?next=%2fcart%3fid%3d7&q=a+b&bad=%zz%3F#top',
      sent: '/session?next=%2fcart%3fid%3d7&q=a+b&bad=%zz%3F#top',
    },
  ])('redacts $name in the url of the request', async ({ url, sent }) => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    client.setRequest({ url })
    client.captureException(new Error('x'))
    await client.flush()
    const { events } = await server.next()

    expect(events[0]!.request.url).toBe(sent)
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

    expect(request.events[0]!.extra).toEqual({
      password: '[redacted]',
      order_ref: '[redacted]',
    })
  })

  it('keeps a message that Redaction lengthens within the protocol limit', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    client.captureException(new Error('Bearer a '.repeat(900)))
    await client.flush()
    const request = await server.next()

    expect(request.schemaErrors).toEqual([])
    expect(request.events[0]!.exceptions[0].message).toContain(
      'Bearer [redacted]',
    )
  })
})

function toError(exceptions: CaseException[]): Error {
  const [first, ...causes] = exceptions
  const error = new Error(
    first!.message,
    causes.length > 0
      ? {
          cause: toError(causes),
        }
      : undefined,
  )
  error.name = first!.type
  if (first!.raw_stack === undefined) delete error.stack
  else error.stack = first!.raw_stack
  return error
}

function toContext(event: CaseEvent): CaptureContext {
  const context: CaptureContext = {}
  if (event.tags) context.tags = event.tags
  if (event.extra) context.extra = event.extra
  if (event.user) context.user = event.user
  return context
}

function carried(event: CaseEvent): CaseEvent {
  return {
    exceptions: event.exceptions.map(({ type, message, raw_stack }) => ({
      type,
      message,
      raw_stack,
    })),
    tags: event.tags,
    extra: event.extra,
    user: event.user,
    request: event.request,
  }
}
