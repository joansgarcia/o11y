import type { Server } from 'node:http'
import type { AddressInfo } from 'node:net'
import type { IngestServer } from './support/ingest-server.ts'
import { createServer, get } from 'node:http'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { o11y } from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

let server: IngestServer
let api: Server
let apiUrl: string

beforeEach(async () => {
  server = await startIngestServer()
  api = createServer((req, res) => {
    req.resume()
    if (req.url === '/down') {
      req.socket.destroy()
      return
    }
    res.writeHead(req.url?.startsWith('/missing')
      ? 404
      : 200).end('ok')
  })
  await new Promise<void>(resolve => api.listen(0, '127.0.0.1', resolve))
  apiUrl = `http://127.0.0.1:${(api.address() as AddressInfo).port}`
})

afterEach(async () => {
  o11y.init({ endpoint: server.endpoint, ingestKey: 'k', enabled: false })
  api.closeAllConnections()
  await new Promise(resolve => api.close(resolve))
  await server.close()
})

describe('console Breadcrumbs', () => {
  it('record what the application warned and logged as errors before the Event', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    console.warn('cache miss for %s', 'cart', { attempt: 2 })
    console.error('payment failed')
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'console',
        message: 'cache miss for cart { attempt: 2 }',
        data: { level: 'warn' },
      },
      {
        timestamp: expect.any(String),
        type: 'console',
        message: 'payment failed',
        data: { level: 'error' },
      },
    ])
  })
})

describe('http Breadcrumbs', () => {
  it('record the method, URL, status and duration of a node:http request', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    await request(`${apiUrl}/missing?page=2`)
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'http',
        message: `GET ${apiUrl}/missing?page=2`,
        data: {
          method: 'GET',
          url: `${apiUrl}/missing?page=2`,
          status: 404,
          duration_ms: expect.any(Number),
        },
      },
    ])
  })

  it('record a fetch request the same way, without its body', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    await fetch(`${apiUrl}/orders`, { method: 'POST', body: 'card=4111' })
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'http',
        message: `POST ${apiUrl}/orders`,
        data: {
          method: 'POST',
          url: `${apiUrl}/orders`,
          status: 200,
          duration_ms: expect.any(Number),
        },
      },
    ])
  })

  it('record a request that got no response, without a status', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })

    await request(`${apiUrl}/down`).catch(() => {})
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'http',
        message: `GET ${apiUrl}/down`,
        data: {
          method: 'GET',
          url: `${apiUrl}/down`,
          duration_ms: expect.any(Number),
        },
      },
    ])
  })

  it('never record the requests the SDK sends', async () => {
    o11y.init({ endpoint: server.endpoint, ingestKey: 'k' })
    o11y.captureException(new Error('first'))
    await o11y.flush()
    await server.next()

    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs).toEqual([])
  })
})

describe('automatic Breadcrumbs', () => {
  it.each([
    {
      off: 'console',
      left: ['http'],
    },
    {
      off: 'http',
      left: ['console'],
    },
  ])('of type $off can be turned off on their own', async ({ off, left }) => {
    o11y.init({
      endpoint: server.endpoint,
      ingestKey: 'k',
      breadcrumbs: { [off]: false },
    })

    console.warn('slow query')
    await request(`${apiUrl}/`)
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs.map(breadcrumb => breadcrumb.type)).toEqual(left)
  })

  it('leave out what the SDK itself logs with debug', async () => {
    o11y.init({
      endpoint: server.endpoint,
      ingestKey: 'k',
      debug: true,
      maxQueueSize: 1,
    })
    o11y.captureException(new Error('kept'))
    o11y.captureException(new Error('dropped, which debug reports'))

    await o11y.flush()
    const request = await server.next()
    const breadcrumbs = await capturedBreadcrumbs()

    expect(request.events).toHaveLength(1)
    expect(breadcrumbs).toEqual([])
  })
})

async function capturedBreadcrumbs(): Promise<Record<string, any>[]> {
  o11y.captureException(new Error('x'))
  await o11y.flush()
  const request = await server.next()
  expect(request.schemaErrors).toEqual([])
  return request.events[0]!.breadcrumbs ?? []
}

function request(url: string): Promise<void> {
  return new Promise((resolve, reject) => {
    get(url, (res) => {
      res.resume()
      res.on('end', resolve)
    }).on('error', reject)
  })
}
