import type { BreadcrumbInput } from '@geto11y/core'
import type { ClientRequest } from 'node:http'
import { subscribe, unsubscribe } from 'node:diagnostics_channel'
import { format } from 'node:util'
import { LOG_PREFIX } from '@geto11y/core'
import { isSdkRequest } from './transport.ts'

const CONSOLE_LEVELS = ['warn', 'error'] as const

export interface AutoBreadcrumbs {
  console?: boolean
  http?: boolean
}

interface HttpCall {
  method: string
  url: string
}

interface Started {
  request: object
}

interface FetchRequest {
  method: string
  origin: string
  path: string
}

export interface BreadcrumbsOptions {
  add: AddBreadcrumb
  debug: Debug
  types: AutoBreadcrumbs | undefined
}

type AddBreadcrumb = (breadcrumb: BreadcrumbInput) => void
type Debug = (message: string, err: unknown) => void
type Subscriber = (message: any) => void
type Subscription = [channel: string, subscriber: Subscriber]

export function installBreadcrumbs({ add, debug, types = {} }: BreadcrumbsOptions): () => void {
  const subscriptions: Subscription[] = [
    ...(types.console === false
      ? []
      : consoleSubscriptions(add)),
    ...(types.http === false
      ? []
      : httpSubscriptions(add)),
  ].map(([channel, subscriber]) => [
    channel,
    neverThrow(subscriber, debug),
  ])

  for (const [channel, subscriber] of subscriptions) subscribe(channel, subscriber)
  return () => {
    for (const [channel, subscriber] of subscriptions) unsubscribe(channel, subscriber)
  }
}

function consoleSubscriptions(add: AddBreadcrumb): Subscription[] {
  return CONSOLE_LEVELS.map(level => [
    `console.${level}`,
    (args: unknown[]) => {
    // The SDK's own debug output would otherwise push the application's Breadcrumbs out.
      if (typeof args[0] === 'string' && args[0].startsWith(LOG_PREFIX))
        return
      add({
        type: 'console',
        message: format(...args),
        data: { level },
      })
    },
  ])
}

// node:http and fetch (undici) publish on different channels and with
// different request objects.
function httpSubscriptions(add: AddBreadcrumb): Subscription[] {
  const startedAt = new WeakMap<object, number>()

  function start({ request }: Started): void {
    if (!isSdkRequest(request))
      startedAt.set(request, performance.now())
  }

  function finish(request: object, call: HttpCall, status?: number): void {
    const started = startedAt.get(request)
    // Absent for a request of the SDK, and for one that already left its Breadcrumb.
    if (started === undefined)
      return
    startedAt.delete(request)
    add({
      type: 'http',
      message: `${call.method} ${call.url}`,
      data: {
        ...call,
        ...(status !== undefined && { status }),
        duration_ms: Math.round(performance.now() - started),
      },
    })
  }

  return [
    ['http.client.request.start', start],
    [
      'http.client.response.finish',
      ({ request, response }) => finish(request, toHttpCall(request), response.statusCode),
    ],
    [
      'http.client.request.error',
      ({ request }) => finish(request, toHttpCall(request)),
    ],
    ['undici:request:create', start],
    [
      'undici:request:headers',
      ({ request, response }) => finish(request, toFetchCall(request), response.statusCode),
    ],
    [
      'undici:request:error',
      ({ request }) => finish(request, toFetchCall(request)),
    ],
  ]
}

function toHttpCall(request: ClientRequest): HttpCall {
  const host = request.getHeader('host') ?? request.host
  return { method: request.method, url: `${request.protocol}//${host}${request.path}` }
}

function toFetchCall(request: FetchRequest): HttpCall {
  return { method: request.method, url: `${request.origin}${request.path}` }
}

// Node rethrows what a subscriber throws as an uncaught exception.
function neverThrow(subscriber: Subscriber, debug: Debug): Subscriber {
  return (message) => {
    try {
      subscriber(message)
    }
    catch (err) {
      debug('automatic Breadcrumb failed', err)
    }
  }
}
