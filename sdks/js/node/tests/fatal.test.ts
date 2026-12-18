import type { IngestServer } from './support/ingest-server.ts'
import { fileURLToPath } from 'node:url'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { runScript } from './support/child-process.ts'
import { startIngestServer } from './support/ingest-server.ts'

const FATAL = fileURLToPath(new URL('./fixtures/fatal.ts', import.meta.url))
const FATAL_IN_SCOPE = fileURLToPath(
  new URL('./fixtures/fatal-in-scope.ts', import.meta.url),
)

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  await server.close()
})

describe('an uncaught exception', () => {
  it('is sent as a fatal Event before the process dies as it would without the SDK', async () => {
    const exit = await runScript(FATAL, {
      env: { O11Y_ENDPOINT: server.endpoint },
    })

    expect(exit.code).toBe(1)
    expect(exit.stderr).toMatch(/Error: boom\n\s+at /)
    expect(server.received).toHaveLength(1)
    expect(server.received[0]!.schemaErrors).toEqual([])
    expect(server.received[0]!.events).toEqual([
      expect.objectContaining({
        level: 'fatal',
        handled: false,
        mechanism: 'uncaughtException',
        exceptions: [
          expect.objectContaining({ type: 'Error', message: 'boom' }),
        ],
      }),
    ])
  })
})

describe('an unhandled rejection', () => {
  it.each([
    {
      name: 'ends the process by default',
      nodeArgs: [],
      code: 1,
      stderr: /Error: boom\n\s+at /,
    },
    {
      name: 'ends the process with strict',
      nodeArgs: ['--unhandled-rejections=strict'],
      code: 1,
      stderr: /Error: boom\n\s+at /,
    },
    {
      name: 'only warns with warn',
      nodeArgs: ['--unhandled-rejections=warn'],
      code: 0,
      stderr: /UnhandledPromiseRejectionWarning: Error: boom/,
    },
    {
      name: 'only warns with warn set in NODE_OPTIONS',
      nodeArgs: [],
      nodeOptions: '--unhandled-rejections=warn',
      code: 0,
      stderr: /UnhandledPromiseRejectionWarning: Error: boom/,
    },
    {
      name: 'warns and fails the exit code with warn-with-error-code',
      nodeArgs: ['--unhandled-rejections=warn-with-error-code'],
      code: 1,
      stderr: /UnhandledPromiseRejectionWarning: Error: boom/,
    },
    {
      name: 'stays silent with none',
      nodeArgs: ['--unhandled-rejections=none'],
      code: 0,
      stderr: /^$/,
    },
  ])(
    '$name, and is sent as a fatal Event',
    async ({ nodeArgs, nodeOptions = '', code, stderr }) => {
      const exit = await runScript(FATAL, {
        nodeArgs,
        env: {
          O11Y_ENDPOINT: server.endpoint,
          O11Y_FAILURE: 'reject',
          NODE_OPTIONS: nodeOptions,
        },
      })

      expect(exit.code).toBe(code)
      expect(exit.stderr).toMatch(stderr)
      expect(
        server.received.flatMap((request) => request.schemaErrors),
      ).toEqual([])
      expect(server.received.flatMap((request) => request.events)).toEqual([
        expect.objectContaining({
          level: 'fatal',
          handled: false,
          mechanism: 'unhandledrejection',
          exceptions: [
            expect.objectContaining({ type: 'Error', message: 'boom' }),
          ],
        }),
      ])
    },
  )
})

describe('an application with its own listeners', () => {
  it.each([
    {
      name: 'an uncaught exception',
      failure: 'throw',
      listener: 'uncaughtException',
      mechanism: 'uncaughtException',
    },
    {
      name: 'an unhandled rejection',
      failure: 'reject',
      listener: 'unhandledRejection',
      mechanism: 'unhandledrejection',
    },
    {
      name: 'an unhandled rejection that reaches its uncaughtException listener',
      failure: 'reject',
      listener: 'uncaughtException',
      mechanism: 'unhandledrejection',
    },
  ])(
    'keeps deciding how the process ends after $name, and the Event is still sent',
    async ({ failure, listener, mechanism }) => {
      const exit = await runScript(FATAL, {
        env: {
          O11Y_ENDPOINT: server.endpoint,
          O11Y_FAILURE: failure,
          O11Y_OWN_LISTENER: listener,
        },
      })

      expect(exit).toEqual({ code: 0, stderr: 'own listener: boom\n' })
      expect(server.received.flatMap((request) => request.events)).toEqual([
        expect.objectContaining({ level: 'fatal', handled: false, mechanism }),
      ])
    },
  )
})

describe('a rejection whose reason is not an Error', () => {
  it('reaches the uncaughtException listener of the application as the error Node raises for it', async () => {
    const exit = await runScript(FATAL, {
      env: {
        O11Y_ENDPOINT: server.endpoint,
        O11Y_FAILURE: 'reject-string',
        O11Y_OWN_LISTENER: 'uncaughtException',
      },
    })

    expect(exit.code).toBe(0)
    expect(exit.stderr).toMatch(
      /^own listener: This error originated .* The promise rejected with the reason "boom"\.\n$/,
    )
    expect(server.received.flatMap((request) => request.events)).toEqual([
      expect.objectContaining({
        mechanism: 'unhandledrejection',
        exceptions: [
          expect.objectContaining({ type: 'UnhandledPromiseRejection' }),
        ],
      }),
    ])
  })
})

describe('fatal errors of concurrent scopes', () => {
  it('are sent each with the request of the scope it came from', async () => {
    const exit = await runScript(FATAL_IN_SCOPE, {
      env: { O11Y_ENDPOINT: server.endpoint },
    })

    const events = server.received.flatMap((request) => request.events)
    const requests = Object.fromEntries(
      events.map((event) => [event.exceptions[0].message, event.request]),
    )
    expect(exit).toEqual({ code: 0, stderr: '' })
    expect(requests).toEqual({
      thrown: { method: 'GET', url: '/throws' },
      rejected: { method: 'POST', url: '/rejects' },
    })
  })
})

describe('onFatalError', () => {
  it.each([
    { name: 'an uncaught exception', failure: 'throw' },
    { name: 'an unhandled rejection', failure: 'reject' },
  ])(
    'replaces the exit of the process after $name, once the Event is sent',
    async ({ failure }) => {
      const exit = await runScript(FATAL, {
        env: {
          O11Y_ENDPOINT: server.endpoint,
          O11Y_FAILURE: failure,
          O11Y_ON_FATAL_ERROR: '1',
        },
      })

      expect(exit).toEqual({ code: 7, stderr: 'onFatalError: boom\n' })
      expect(server.received.flatMap((request) => request.events)).toHaveLength(
        1,
      )
    },
  )
})

describe('autoCapture: false', () => {
  it.each([
    { name: 'an uncaught exception', failure: 'throw' },
    { name: 'an unhandled rejection', failure: 'reject' },
  ])('leaves $name to Node and sends nothing', async ({ failure }) => {
    const exit = await runScript(FATAL, {
      env: {
        O11Y_ENDPOINT: server.endpoint,
        O11Y_FAILURE: failure,
        O11Y_AUTO_CAPTURE: 'false',
      },
    })

    expect(exit.code).toBe(1)
    expect(exit.stderr).toMatch(/Error: boom\n\s+at /)
    expect(server.received).toEqual([])
  })
})

describe('an ingest server that does not answer', () => {
  it('holds the dying process for about two seconds, not for the request timeout', async () => {
    server.reply('hang')
    const startedAt = Date.now()

    const exit = await runScript(FATAL, {
      env: { O11Y_ENDPOINT: server.endpoint },
    })

    expect(exit.code).toBe(1)
    expect(Date.now() - startedAt).toBeLessThan(4000)
  })
})
