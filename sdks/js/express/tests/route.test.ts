import type { Express, Response } from 'express'
import type { AddressInfo } from 'node:net'
import type { IngestServer } from '../../node/tests/support/ingest-server.ts'
import { createServer } from 'node:http'
import { o11y } from '@geto11y/node'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { startIngestServer } from '../../node/tests/support/ingest-server.ts'
import { asyncHandler, o11yErrorHandler, setup } from '../src/index.ts'

const versions: Record<string, () => Promise<() => Express>> = {
  'express 4': () =>
    import('express-4').then(
      (module) => module.default as unknown as () => Express,
    ),
  'express 5': () =>
    import('express-5').then(
      (module) => module.default as unknown as () => Express,
    ),
}

let ingest: IngestServer

beforeEach(async () => {
  ingest = await startIngestServer()
  o11y.init({ endpoint: ingest.endpoint, ingestKey: 'k' })
})

afterEach(async () => {
  o11y.init({ endpoint: ingest.endpoint, ingestKey: 'k', enabled: false })
  await ingest.close()
})

async function withServer<T>(
  app: Express,
  run: (base: string) => Promise<T>,
): Promise<T> {
  const server = createServer(app)
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  const { port } = server.address() as AddressInfo
  try {
    return await run(`http://127.0.0.1:${port}`)
  } finally {
    server.closeAllConnections()
    server.close()
  }
}

describe.each(Object.entries(versions))('%s', (name, load) => {
  it('captures what a synchronous route throws, with its request and route', async () => {
    const app = (await load())()
    setup(app)
    app.get('/orders/:id', () => {
      throw new Error('boom')
    })
    app.use(o11yErrorHandler())

    const response = await withServer(app, (base) =>
      fetch(`${base}/orders/42?token=secret`),
    )
    await o11y.flush()
    const request = await ingest.next()

    expect(response.status).toBe(500)
    expect(request.schemaErrors).toEqual([])
    expect(request.events).toHaveLength(1)
    expect(request.events[0]).toMatchObject({
      exceptions: [{ message: 'boom' }],
      handled: false,
      request: { method: 'GET', url: '/orders/42' },
      tags: { route: 'GET /orders/:id' },
    })
  })

  it('captures what an async route rejects with, with its request and route', async () => {
    const app = (await load())()
    setup(app)
    app.get(
      '/orders/:id',
      asyncHandler(async () => {
        await Promise.resolve()
        throw new Error('async boom')
      }),
    )
    app.use(o11yErrorHandler())

    const response = await withServer(app, (base) => fetch(`${base}/orders/42`))
    await o11y.flush()
    const request = await ingest.next()

    expect(response.status).toBe(500)
    expect(request.events).toHaveLength(1)
    expect(request.events[0]).toMatchObject({
      exceptions: [{ message: 'async boom' }],
      handled: false,
      request: { method: 'GET', url: '/orders/42' },
      tags: { route: 'GET /orders/:id' },
    })
  })

  it('leaves the response of a wrapped route that resolves untouched', async () => {
    const app = (await load())()
    setup(app)
    app.get(
      '/ok',
      asyncHandler(async (_req, res) => {
        await Promise.resolve()
        res.send('ok')
      }),
    )
    app.use(o11yErrorHandler())

    const response = await withServer(app, (base) => fetch(`${base}/ok`))

    expect(await response.text()).toBe('ok')
    expect(ingest.received).toHaveLength(0)
  })

  it('calls next(err) and leaves the response to the next handler', async () => {
    const app = (await load())()
    setup(app)
    app.get('/fail', () => {
      throw new Error('boom')
    })
    app.use(o11yErrorHandler())
    app.use((_err: unknown, _req: unknown, res: Response, _next: unknown) => {
      res.status(503).send('next handler')
    })

    const response = await withServer(app, (base) => fetch(`${base}/fail`))

    expect(response.status).toBe(503)
    expect(await response.text()).toBe('next handler')
  })

  it('tags an error from a request that matched no route as unmatched', async () => {
    const app = (await load())()
    setup(app)
    app.use(() => {
      throw new Error('middleware')
    })
    app.use(o11yErrorHandler())

    await withServer(app, (base) => fetch(`${base}/orders/42`))
    await o11y.flush()
    const request = await ingest.next()

    expect(request.events[0]).toMatchObject({
      tags: { route: 'GET unmatched' },
    })
  })

  it('keeps the context of two concurrent requests apart', async () => {
    const app = (await load())()
    const arrived: (() => void)[] = []
    const bothArrived = new Promise<void>((resolve) => {
      arrived.push(resolve)
    })
    let waiting = 0
    setup(app)
    app.get('/orders/:id', async (req, _res, next) => {
      o11y.setTag('order', String(req.params.id))
      if (++waiting === 2) arrived[0]!()
      await bothArrived
      next(new Error(`order ${req.params.id}`))
    })
    app.use(o11yErrorHandler())

    await withServer(app, (base) =>
      Promise.all([fetch(`${base}/orders/1`), fetch(`${base}/orders/2`)]),
    )
    await o11y.flush()
    const request = await ingest.next()
    const events = Object.fromEntries(
      request.events.map((event) => [event.exceptions[0].message, event]),
    )

    expect(events['order 1']).toMatchObject({
      tags: { order: '1' },
      request: { url: '/orders/1' },
    })
    expect(events['order 2']).toMatchObject({
      tags: { order: '2' },
      request: { url: '/orders/2' },
    })
  })

  it.each([
    ['status', { status: 404 }],
    ['statusCode', { statusCode: 400 }],
  ])(
    'does not capture a 4xx error with %s and still calls next(err)',
    async (_field, props) => {
      const app = (await load())()
      setup(app)
      app.get('/missing', () => {
        throw Object.assign(new Error('nope'), props)
      })
      app.use(o11yErrorHandler())
      app.use((_err: unknown, _req: unknown, res: Response, _next: unknown) => {
        res.status(418).send('next handler')
      })

      const response = await withServer(app, (base) => fetch(`${base}/missing`))
      await o11y.flush()

      expect(response.status).toBe(418)
      expect(ingest.received).toHaveLength(0)
    },
  )

  it('captures an error with a 5xx status', async () => {
    const app = (await load())()
    setup(app)
    app.get('/down', () => {
      throw Object.assign(new Error('down'), { status: 503 })
    })
    app.use(o11yErrorHandler())

    await withServer(app, (base) => fetch(`${base}/down`))
    await o11y.flush()
    const request = await ingest.next()

    expect(request.events).toHaveLength(1)
  })

  it('captures only the listed 4xx statuses on top of the default when given an array', async () => {
    const app = (await load())()
    setup(app)
    app.get('/conflict', () => {
      throw Object.assign(new Error('conflict'), { status: 409 })
    })
    app.get('/missing', () => {
      throw Object.assign(new Error('missing'), { status: 404 })
    })
    app.use(
      o11yErrorHandler({
        shouldCapture: [400, 409],
      }),
    )

    await withServer(app, async (base) => {
      await fetch(`${base}/missing`)
      await fetch(`${base}/conflict`)
    })
    await o11y.flush()
    const request = await ingest.next()

    expect(request.events).toHaveLength(1)
    expect(request.events[0]!.exceptions[0].message).toBe('conflict')
  })

  it('captures every error when given true and none when given false', async () => {
    const app = (await load())()
    setup(app)
    app.get('/missing', () => {
      throw Object.assign(new Error('missing'), { status: 404 })
    })
    app.use(
      o11yErrorHandler({
        shouldCapture: true,
      }),
    )

    await withServer(app, (base) => fetch(`${base}/missing`))
    await o11y.flush()
    const request = await ingest.next()
    expect(request.events).toHaveLength(1)

    const quiet = (await load())()
    setup(quiet)
    quiet.get('/boom', () => {
      throw new Error('boom')
    })
    quiet.use(
      o11yErrorHandler({
        shouldCapture: false,
      }),
    )
    const before = ingest.received.length

    await withServer(quiet, (base) => fetch(`${base}/boom`))
    await o11y.flush()

    expect(ingest.received).toHaveLength(before)
  })

  it('does not leak the scope of a request that never reached the error handler', async () => {
    const app = (await load())()
    setup(app)
    app.get('/ok', (_req, res) => {
      o11y.setTag('leaky', 'yes')
      res.send('ok')
    })
    app.get('/fail', () => {
      throw new Error('boom')
    })
    app.use(o11yErrorHandler())

    await withServer(app, async (base) => {
      await fetch(`${base}/ok`)
      await fetch(`${base}/fail`)
    })
    await o11y.flush()
    const request = await ingest.next()

    expect(request.events[0]!.tags).not.toHaveProperty('leaky')
  })

  it('rejects an invalid shouldCapture when the handler is created', async () => {
    expect(() => o11yErrorHandler({ shouldCapture: 'all' as never })).toThrow(
      TypeError,
    )
    expect(() =>
      o11yErrorHandler({
        shouldCapture: [404, '409'] as never,
      }),
    ).toThrow(TypeError)
  })

  it.runIf(name === 'express 5')(
    'captures what an unwrapped async route rejects with',
    async () => {
      const app = (await load())()
      setup(app)
      app.get('/orders/:id', async () => {
        await Promise.resolve()
        throw new Error('async boom')
      })
      app.use(o11yErrorHandler())

      const response = await withServer(app, (base) =>
        fetch(`${base}/orders/42`),
      )
      await o11y.flush()
      const request = await ingest.next()

      expect(response.status).toBe(500)
      expect(request.events[0]).toMatchObject({
        exceptions: [{ message: 'async boom' }],
        handled: false,
        request: { method: 'GET', url: '/orders/42' },
        tags: { route: 'GET /orders/:id' },
      })
    },
  )

  it.runIf(name === 'express 4')(
    'never reaches the error handler from an unwrapped async route',
    async () => {
      const app = (await load())()
      setup(app)
      app.get('/orders/:id', () => {
        const rejection = Promise.reject(new Error('async boom'))
        rejection.catch(() => {})
        return rejection
      })
      app.use(o11yErrorHandler())

      await withServer(app, (base) =>
        fetch(`${base}/orders/42`, {
          signal: AbortSignal.timeout(300),
        }),
      ).catch(() => {})
      await o11y.flush()

      expect(ingest.received).toHaveLength(0)
    },
  )
})
