import type { NodeClientOptions, O11yEvent } from '../src/index.ts'
import type { IngestServer } from './support/ingest-server.ts'
import { Buffer } from 'node:buffer'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { O11yClient } from '../src/index.ts'
import { startIngestServer } from './support/ingest-server.ts'

type Frame = NonNullable<O11yEvent['exceptions'][number]['frames']>[number]

let server: IngestServer

beforeEach(async () => {
  server = await startIngestServer()
})

afterEach(async () => {
  await server.close()
})

async function capture(
  stack: string,
  options: Partial<NodeClientOptions> = {},
  message = 'boom',
): Promise<Record<string, any>> {
  const client = new O11yClient({
    endpoint: server.endpoint,
    ingestKey: 'k',
    ...options,
  })
  const error = new Error(message)
  error.stack = stack

  client.captureException(error)
  await client.flush()
  const request = await server.next()

  expect(request.schemaErrors).toEqual([])
  return request.events[0]!.exceptions[0]
}

async function framesOf(
  stack: string,
  options: Partial<NodeClientOptions> = {},
  message?: string,
): Promise<Frame[]> {
  return (await capture(stack, options, message)).frames
}

describe('a V8 stack', () => {
  it('becomes frames, innermost first, with the raw stack kept as printed', async () => {
    const stack = [
      'Error: sync',
      '    at baz (/private/tmp/rs5/scripts/sample.js:4:24)',
      '    at Object.<anonymous> (/private/tmp/rs5/scripts/sample.js:5:7)',
      '    at Module._compile (node:internal/modules/cjs/loader:1812:14)',
      '    at Module.executeUserEntryPoint [as runMain] (node:internal/modules/run_main:154:5)',
    ].join('\n')

    const exception = await capture(stack)

    expect(exception.raw_stack).toBe(stack)
    expect(exception.frames).toEqual([
      {
        function: 'baz',
        filename: '/private/tmp/rs5/scripts/sample.js',
        lineno: 4,
        colno: 24,
        in_app: true,
      },
      {
        function: 'Object.<anonymous>',
        filename: '/private/tmp/rs5/scripts/sample.js',
        lineno: 5,
        colno: 7,
        in_app: true,
      },
      {
        function: 'Module._compile',
        filename: 'node:internal/modules/cjs/loader',
        lineno: 1812,
        colno: 14,
        in_app: false,
      },
      {
        function: 'Module.executeUserEntryPoint',
        filename: 'node:internal/modules/run_main',
        lineno: 154,
        colno: 5,
        in_app: false,
      },
    ])
  })

  it.each<{ name: string; line: string; frame: Frame }>([
    {
      name: 'a constructor call loses its new',
      line: '    at new Widget (/private/tmp/rs5/scripts/sample.js:6:38)',
      frame: {
        function: 'Widget',
        filename: '/private/tmp/rs5/scripts/sample.js',
        lineno: 6,
        colno: 38,
        in_app: true,
      },
    },
    {
      name: 'an anonymous function has only its location',
      line: '    at /private/tmp/rs5/scripts/sample.js:11:35',
      frame: {
        filename: '/private/tmp/rs5/scripts/sample.js',
        lineno: 11,
        colno: 35,
        in_app: true,
      },
    },
    {
      name: 'a native frame has no filename and is not in-app',
      line: '    at Array.map (<anonymous>)',
      frame: { function: 'Array.map', in_app: false },
    },
    {
      name: 'an async frame loses its async',
      line: '    at async a1 (/private/tmp/rs5/scripts/sample.js:14:23)',
      frame: {
        function: 'a1',
        filename: '/private/tmp/rs5/scripts/sample.js',
        lineno: 14,
        colno: 23,
        in_app: true,
      },
    },
    {
      name: 'an anonymous async frame of an ES module keeps its file URL',
      line: '    at async file:///private/tmp/rs5/scripts/esm.mjs:4:7',
      frame: {
        filename: 'file:///private/tmp/rs5/scripts/esm.mjs',
        lineno: 4,
        colno: 7,
        in_app: true,
      },
    },
    {
      name: 'a Promise.all frame has no location',
      line: '    at async Promise.all (index 0)',
      frame: { function: 'Promise.all', in_app: false },
    },
    {
      name: 'an eval frame points at the call to eval, even in a path with parentheses',
      line: '    at eval (eval at load (/srv/app/(shop)/page.js:10:5), <anonymous>:1:1)',
      frame: {
        function: 'eval',
        filename: '/srv/app/(shop)/page.js',
        lineno: 10,
        colno: 5,
        in_app: true,
      },
    },
    {
      name: 'code without a file has no filename and is not in-app',
      line: '    at <anonymous>:1:1',
      frame: { in_app: false },
    },
    {
      name: 'a browser frame keeps its URL, port included',
      line: '    at render (http://localhost:3000/assets/app.js:1:2345)',
      frame: {
        function: 'render',
        filename: 'http://localhost:3000/assets/app.js',
        lineno: 1,
        colno: 2345,
        in_app: true,
      },
    },
  ])('$name', async ({ line, frame }) => {
    expect(await framesOf(`Error: boom\n${line}`)).toEqual([frame])
  })

  it('does not stall the host application on a long eval frame without a position', async () => {
    const line = `    at run (eval at ${'eval at step ('.repeat(300)}native)`
    const started = Date.now()

    const frames = await framesOf(`Error: boom\n${line}`)

    expect(frames).toEqual([{ function: 'run', in_app: false }])
    expect(Date.now() - started).toBeLessThan(1000)
  })
})

describe('a SpiderMonkey stack', () => {
  it('becomes frames though it has no header line', async () => {
    const stack = [
      'baz@https://example.com/filename.js:10:15',
      'async*bar@https://example.com/filename.js:6:3',
      '@https://example.com/filename.js:13:1',
      '',
    ].join('\n')

    expect(await framesOf(stack)).toEqual([
      {
        function: 'baz',
        filename: 'https://example.com/filename.js',
        lineno: 10,
        colno: 15,
        in_app: true,
      },
      {
        function: 'bar',
        filename: 'https://example.com/filename.js',
        lineno: 6,
        colno: 3,
        in_app: true,
      },
      {
        filename: 'https://example.com/filename.js',
        lineno: 13,
        colno: 1,
        in_app: true,
      },
    ])
  })

  it.each<{ name: string; line: string; frame: Frame }>([
    {
      name: 'an eval frame points at the line that called eval',
      line: '@https://example.com/filename.js line 3 > eval:1:1',
      frame: {
        filename: 'https://example.com/filename.js',
        lineno: 3,
        in_app: true,
      },
    },
    {
      name: 'an async cause of several words is not part of the function',
      line: 'promise callback*load@https://example.com/filename.js:6:3',
      frame: {
        function: 'load',
        filename: 'https://example.com/filename.js',
        lineno: 6,
        colno: 3,
        in_app: true,
      },
    },
    {
      name: 'a URL with an @ stays whole',
      line: 'send@https://example.com/@fs/src/api.js:8:11',
      frame: {
        function: 'send',
        filename: 'https://example.com/@fs/src/api.js',
        lineno: 8,
        colno: 11,
        in_app: true,
      },
    },
  ])('$name', async ({ line, frame }) => {
    expect(await framesOf(line)).toEqual([frame])
  })

  it('keeps the whole function name when the message is how that name starts', async () => {
    const frames = await framesOf(
      'loadUser@https://example.com/filename.js:10:15',
      {},
      'load',
    )

    expect(frames[0]!.function).toBe('loadUser')
  })
})

describe('a JavaScriptCore stack', () => {
  it('becomes frames, with its code markers and native frames left without a name or a file', async () => {
    const stack = [
      '@/tmp/rs5/scripts/sample.js:11:44',
      'map@[native code]',
      'async a1@/tmp/rs5/scripts/sample.js:14:31',
      'inEval@',
      'eval code@',
      'global code@/tmp/rs5/scripts/sample.js:11:14',
    ].join('\n')

    expect(await framesOf(stack)).toEqual([
      {
        filename: '/tmp/rs5/scripts/sample.js',
        lineno: 11,
        colno: 44,
        in_app: true,
      },
      { function: 'map', in_app: false },
      {
        function: 'a1',
        filename: '/tmp/rs5/scripts/sample.js',
        lineno: 14,
        colno: 31,
        in_app: true,
      },
      { function: 'inEval', in_app: false },
      { in_app: false },
      {
        filename: '/tmp/rs5/scripts/sample.js',
        lineno: 11,
        colno: 14,
        in_app: true,
      },
    ])
  })
})

describe('in_app', () => {
  const stack = [
    'Error: boom',
    '    at handler (/srv/app/src/routes/cart.js:10:5)',
    '    at Layer.handle (/srv/app/node_modules/express/lib/router/layer.js:95:5)',
    '    at run (C:\\srv\\app\\node_modules\\p-limit\\index.js:3:9)',
    '    at wrap (/srv/app/vendor/legacy/wrap.js:7:3)',
    '    at generated (/srv/app/src/generated/client.js:1:900)',
    '    at generatedToo (/srv/app/src/generated/server.js:1:40)',
    '    at retry (/srv/app/src/routes/retry.js:4:1)',
  ].join('\n')

  it('is false for the frames of dependencies', async () => {
    const frames = await framesOf(stack)

    expect(frames.map((f) => f.in_app)).toEqual([
      true,
      false,
      false,
      true,
      true,
      true,
      true,
    ])
  })

  it('is also false for what inAppExclude matches, by substring or by RegExp', async () => {
    const frames = await framesOf(stack, {
      inAppExclude: ['/vendor/', /\/generated\//g],
    })

    expect(frames.map((f) => f.in_app)).toEqual([
      true,
      false,
      false,
      false,
      false,
      false,
      true,
    ])
  })
})

describe('a RegExp of inAppExclude', () => {
  const stack =
    'Error: boom\n    at generated (/srv/app/src/generated/client.js:1:900)'

  it('still excludes when the host application froze it', async () => {
    const frames = await framesOf(stack, {
      inAppExclude: [Object.freeze(/\/generated\//)],
    })

    expect(frames[0]!.in_app).toBe(false)
  })

  it('is left as the host application had it', async () => {
    const pattern = /generated/g
    pattern.lastIndex = 7

    await framesOf(stack, {
      inAppExclude: [pattern],
    })

    expect(pattern.lastIndex).toBe(7)
  })
})

describe('frames too large for one Event', () => {
  it('are left out so that the Event still fits the protocol', async () => {
    const url = `data:text/javascript;base64,${'A'.repeat(4000)}`
    const lines = Array.from(
      { length: 100 },
      (_, i) => `    at f${i} (${url}:1:${i + 1})`,
    )
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    const error = new TypeError('boom')
    error.stack = ['TypeError: boom', ...lines].join('\n')

    client.captureException(error)
    await client.flush()
    const { events } = await server.next()

    expect(Buffer.byteLength(JSON.stringify(events[0]))).toBeLessThanOrEqual(
      128 * 1024,
    )
    expect(events[0]!.exceptions).toEqual([
      { type: 'TypeError', message: 'boom' },
    ])
  })
})

describe('a stack deeper than the protocol allows', () => {
  it('loses its middle frames and keeps both ends', async () => {
    const lines = Array.from(
      { length: 150 },
      (_, i) => `    at f${i} (/srv/app/src/deep.js:${i + 1}:1)`,
    )

    const frames = await framesOf(
      ['RangeError: Maximum call stack size exceeded', ...lines].join('\n'),
    )

    expect(frames).toHaveLength(100)
    expect(
      [frames[0], frames[49], frames[50], frames[99]].map((f) => f!.function),
    ).toEqual(['f0', 'f49', 'f100', 'f149'])
  })
})

describe('a message that looks like a frame', () => {
  const frame: Frame = {
    function: 'find',
    filename: '/srv/app/src/users.js',
    lineno: 3,
    colno: 9,
    in_app: true,
  }

  async function framesOfError(error: Error): Promise<Frame[]> {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })

    client.captureException(error)
    await client.flush()
    const { events } = await server.next()

    return events[0]!.exceptions[0].frames
  }

  it('is not taken for one when a line of it starts with at', async () => {
    const error = new Error('export failed\n    at least one row is broken')
    error.stack = `Error: ${error.message}\n    at find (/srv/app/src/users.js:3:9)`

    expect(await framesOfError(error)).toEqual([frame])
  })

  it('is not taken for one when it has an @ and was reworded after the throw', async () => {
    const error = new Error('no user named\nroot@example.com')
    error.stack = `Error: ${error.message}\n    at find (/srv/app/src/users.js:3:9)`
    error.message = 'lookup failed'

    expect(await framesOfError(error)).toEqual([frame])
  })
})

describe('a chain of causes', () => {
  it('stops at 5 exceptions, each with the frames of its own stack', async () => {
    const client = new O11yClient({ endpoint: server.endpoint, ingestKey: 'k' })
    let error: Error | undefined
    for (let depth = 6; depth >= 0; depth--) {
      error = new Error(`level ${depth}`, { cause: error })
      error.stack = `Error: level ${depth}\n    at level${depth} (/srv/app/src/chain.js:${depth + 1}:1)`
    }

    client.captureException(error)
    await client.flush()
    const { events, schemaErrors } = await server.next()

    expect(schemaErrors).toEqual([])
    expect(
      events[0]!.exceptions.map(
        (e: { frames: Frame[] }) => e.frames[0]!.function,
      ),
    ).toEqual(['level0', 'level1', 'level2', 'level3', 'level4'])
  })
})
