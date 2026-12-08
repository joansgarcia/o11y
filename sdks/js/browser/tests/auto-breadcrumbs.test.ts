import type { Server } from 'node:http'
import type { AddressInfo } from 'node:net'
import type { IngestServer } from '../../node/tests/support/ingest-server.ts'
import { createServer } from 'node:http'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { startIngestServer } from '../../node/tests/support/ingest-server.ts'
import { captureException, close, flush, init } from '../src/index.ts'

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
    res.setHeader('Access-Control-Allow-Origin', '*')
    res.writeHead(req.url?.startsWith('/missing')
      ? 404
      : 200).end('ok')
  })
  await new Promise<void>(resolve => api.listen(0, '127.0.0.1', resolve))
  apiUrl = `http://127.0.0.1:${(api.address() as AddressInfo).port}`
})

afterEach(async () => {
  await close()
  vi.restoreAllMocks()
  document.body.innerHTML = ''
  api.closeAllConnections()
  await new Promise(resolve => api.close(resolve))
  await server.close()
})

describe('console Breadcrumbs', () => {
  it('record what the application warned and logged as errors, which is still printed', async () => {
    const printed = vi.spyOn(console, 'warn').mockImplementation(() => {})
    vi.spyOn(console, 'error').mockImplementation(() => {})
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    console.warn('cache miss for', 'cart', { attempt: 2 })
    // eslint-disable-next-line no-console -- the level the SDK must leave out
    console.info('not a warning')
    console.error('payment failed:', new Error('declined'))
    const breadcrumbs = await capturedBreadcrumbs()

    expect(printed).toHaveBeenCalledWith('cache miss for', 'cart', { attempt: 2 })
    expect(breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'console',
        message: 'cache miss for cart {"attempt":2}',
        data: { level: 'warn' },
      },
      {
        timestamp: expect.any(String),
        type: 'console',
        message: 'payment failed: Error: declined',
        data: { level: 'error' },
      },
    ])
  })

  it('record an argument that cannot be serialized without breaking the call', async () => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    const cycle: Record<string, unknown> = {}
    cycle.self = cycle

    console.warn('state', cycle, 10n)
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs.map(breadcrumb => breadcrumb.message)).toEqual(['state [object Object] 10'])
  })

  it('leave out what the SDK itself logs with debug', async () => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    init({
      endpoint: server.endpoint,
      ingestKey: 'k',
      debug: true,
      maxQueueSize: 1,
    })
    captureException(new Error('kept'))
    captureException(new Error('dropped, which debug reports'))
    await flush()
    await server.next()

    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs).toEqual([])
  })
})

describe('http Breadcrumbs', () => {
  it('record the method, URL, status and duration of a fetch request, without its body', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    const response = await fetch(`${apiUrl}/orders?page=2`, { method: 'post', body: 'card=4111' })
    const breadcrumbs = await capturedBreadcrumbs()

    expect(await response.text()).toBe('ok')
    expect(breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'http',
        data: {
          method: 'POST',
          url: `${apiUrl}/orders?page=2`,
          status: 200,
          duration_ms: expect.any(Number),
        },
      },
    ])
  })

  it('record a fetch of a Request object', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    await fetch(new Request(`${apiUrl}/missing`, { method: 'DELETE' }))
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs.map(breadcrumb => breadcrumb.data)).toEqual([
      {
        method: 'DELETE',
        url: `${apiUrl}/missing`,
        status: 404,
        duration_ms: expect.any(Number),
      },
    ])
  })

  it('record a fetch that got no response without a status, and the application still sees it fail', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    const failure = await fetch(`${apiUrl}/down`).catch((err: unknown) => err)
    const breadcrumbs = await capturedBreadcrumbs()

    expect(failure).toBeInstanceOf(TypeError)
    expect(breadcrumbs.map(breadcrumb => breadcrumb.data)).toEqual([
      {
        method: 'GET',
        url: `${apiUrl}/down`,
        duration_ms: expect.any(Number),
      },
    ])
  })

  it('record the method, URL, status and duration of an XMLHttpRequest', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    const status = await xhr('post', `${apiUrl}/missing?page=2`, 'card=4111')
    const breadcrumbs = await capturedBreadcrumbs()

    expect(status).toBe(404)
    expect(breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'http',
        data: {
          method: 'POST',
          url: `${apiUrl}/missing?page=2`,
          status: 404,
          duration_ms: expect.any(Number),
        },
      },
    ])
  })

  it('record a relative URL in full, so the secrets in its query are redacted', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    await xhr('GET', '/login?token=abc&page=2')
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs.map(breadcrumb => breadcrumb.data)).toEqual([
      {
        method: 'GET',
        url: `${location.origin}/login?token=[redacted]&page=2`,
        duration_ms: expect.any(Number),
      },
    ])
  })

  it('never record the requests the SDK sends', async () => {
    init({ endpoint: server.endpoint, ingestKey: 'k' })
    captureException(new Error('first'))
    await flush()
    await server.next()

    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs).toEqual([])
  })
})

describe('navigation Breadcrumbs', () => {
  it('record where pushState, replaceState and the back button took the page', async () => {
    history.replaceState(null, '', '/')
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    history.pushState(null, '', '/cart?step=1')
    history.replaceState({ scrolled: true }, '', '/cart?step=1')
    history.replaceState(null, '', '/cart?step=2')
    await goBack()
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'navigation',
        data: { from: `${location.origin}/`, to: `${location.origin}/cart?step=1` },
      },
      {
        timestamp: expect.any(String),
        type: 'navigation',
        data: { from: `${location.origin}/cart?step=1`, to: `${location.origin}/cart?step=2` },
      },
      {
        timestamp: expect.any(String),
        type: 'navigation',
        data: { from: `${location.origin}/cart?step=2`, to: `${location.origin}/` },
      },
    ])
  })
})

describe('ui Breadcrumbs', () => {
  it('record a click as a short CSS selector, without the text of the page', async () => {
    document.body.innerHTML = `
      <main>
        <form id="checkout" class="card wide padded shadow">
          <p><button class="btn primary">Pay 4111 1111 1111 1111</button></p>
        </form>
      </main>`
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    document.querySelector('button')!.click()
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs).toEqual([
      {
        timestamp: expect.any(String),
        type: 'ui',
        message: 'form#checkout.card.wide > p > button.btn.primary',
        data: { event: 'click' },
      },
    ])
  })

  it('record a click the application stops from bubbling', async () => {
    document.body.innerHTML = '<a id="buy">Buy</a>'
    const link = document.querySelector('a')!
    link.addEventListener('click', event => event.stopPropagation())
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    link.click()
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs.map(breadcrumb => breadcrumb.message)).toEqual(['body > a#buy'])
  })
})

describe('automatic Breadcrumbs', () => {
  it.each([
    {
      off: 'console',
      left: ['http', 'navigation', 'ui'],
    },
    {
      off: 'http',
      left: ['console', 'navigation', 'ui'],
    },
    {
      off: 'navigation',
      left: ['console', 'http', 'ui'],
    },
    {
      off: 'ui',
      left: ['console', 'http', 'navigation'],
    },
  ])('of type $off can be turned off on their own', async ({ off, left }) => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    history.replaceState(null, '', '/')
    init({
      endpoint: server.endpoint,
      ingestKey: 'k',
      breadcrumbs: { [off]: false },
    })

    console.warn('slow query')
    await fetch(`${apiUrl}/`)
    history.pushState(null, '', '/cart')
    document.body.click()
    const breadcrumbs = await capturedBreadcrumbs()

    expect(breadcrumbs.map(breadcrumb => breadcrumb.type)).toEqual(left)
  })

  it('stop at close, which gives the application its functions back', async () => {
    const app = {
      warn: console.warn,
      fetch: globalThis.fetch,
      pushState: history.pushState,
      open: XMLHttpRequest.prototype.open,
      send: XMLHttpRequest.prototype.send,
    }
    init({ endpoint: server.endpoint, ingestKey: 'k' })

    await close()

    expect({
      warn: console.warn,
      fetch: globalThis.fetch,
      pushState: history.pushState,
      open: XMLHttpRequest.prototype.open,
      send: XMLHttpRequest.prototype.send,
    }).toEqual(app)
  })
})

async function capturedBreadcrumbs(): Promise<Record<string, any>[]> {
  captureException(new Error('x'))
  await flush()
  const request = await server.next()
  expect(request.schemaErrors).toEqual([])
  return request.events[0]!.breadcrumbs ?? []
}

function xhr(method: string, url: string, body?: string): Promise<number> {
  return new Promise((resolve) => {
    const request = new XMLHttpRequest()
    request.open(method, url)
    request.onloadend = () => resolve(request.status)
    request.send(body)
  })
}

function goBack(): Promise<void> {
  return new Promise((resolve) => {
    window.addEventListener('popstate', () => resolve(), { once: true })
    history.back()
  })
}
