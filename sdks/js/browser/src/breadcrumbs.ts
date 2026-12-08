import type { BreadcrumbInput } from '@geto11y/core'
import { LOG_PREFIX } from '@geto11y/core'
import { isSdkUrl } from './transport.ts'

const CONSOLE_LEVELS = ['warn', 'error'] as const
const HISTORY_METHODS = ['pushState', 'replaceState'] as const
const DEFAULT_METHOD = 'GET'
const SELECTOR_DEPTH = 3
const SELECTOR_CLASSES = 2

export interface AutoBreadcrumbs {
  console?: boolean
  http?: boolean
  navigation?: boolean
  ui?: boolean
}

export interface BreadcrumbsOptions {
  add: (breadcrumb: BreadcrumbInput) => void
  debug: (message: string, err: unknown) => void
  types: AutoBreadcrumbs | undefined
}

// Builds the Breadcrumb inside the application's own call, which it must never break.
type Record = (build: () => BreadcrumbInput | undefined) => void
type Uninstall = () => void
type Finish = (status?: number) => void

export function installBreadcrumbs({ add, debug, types = {} }: BreadcrumbsOptions): Uninstall {
  const record: Record = (build) => {
    try {
      const breadcrumb = build()
      if (breadcrumb)
        add(breadcrumb)
    }
    catch (err) {
      debug('automatic Breadcrumb failed', err)
    }
  }
  const uninstallers = Object.entries({
    console: consoleBreadcrumbs,
    http: httpBreadcrumbs,
    navigation: navigationBreadcrumbs,
    ui: uiBreadcrumbs,
  }).flatMap(([type, install]) => types[type as keyof AutoBreadcrumbs] === false
    ? []
    : install(record))

  return () => {
    for (const uninstall of uninstallers) uninstall()
  }
}

function consoleBreadcrumbs(record: Record): Uninstall[] {
  return CONSOLE_LEVELS.map(level => patch(console, level, original => function (this: unknown, ...args: unknown[]) {
    // The SDK's own debug output would otherwise push the application's Breadcrumbs out.
    const own = typeof args[0] === 'string' && args[0].startsWith(LOG_PREFIX)
    record(() => own
      ? undefined
      : {
          type: 'console',
          message: args.map(show).join(' '),
          data: { level },
        })
    return original.apply(this, args)
  }))
}

function httpBreadcrumbs(record: Record): Uninstall[] {
  const calls = new WeakMap<XMLHttpRequest, Finish>()

  // The clock starts at the call and the URL is read at the end, so nothing
  // here can fail before the application's request is made.
  function start(method: unknown, target: unknown): Finish {
    const started = performance.now()
    return status => record(() => {
      const url = new URL(String(target), location.href).href
      return isSdkUrl(url)
        ? undefined
        : {
            type: 'http',
            data: {
              method: String(method ?? DEFAULT_METHOD).toUpperCase(),
              url,
              // An XMLHttpRequest that got no response has status 0.
              ...(status && { status }),
              duration_ms: Math.round(performance.now() - started),
            },
          }
    })
  }

  return [
    patch(globalThis, 'fetch', original => function (this: unknown, input, init) {
      const request = input as Partial<Request>
      const finish = start(init?.method ?? request.method, request.url ?? input)
      const response = original.call(this, input, init)
      // The application gets the promise of its own call, not one chained here.
      response.then(({ status }) => finish(status), () => finish())
      return response
    }),
    patch(XMLHttpRequest.prototype, 'open', original => function (this: XMLHttpRequest, ...args: Parameters<XMLHttpRequest['open']>) {
      calls.set(this, start(args[0], args[1]))
      return original.apply(this, args)
    } as XMLHttpRequest['open']),
    patch(XMLHttpRequest.prototype, 'send', original => function (this: XMLHttpRequest, body) {
      // The duration counts from open(), which the application calls right before.
      const finish = calls.get(this)
      if (finish)
        this.addEventListener('loadend', () => finish(this.status), { once: true })
      return original.call(this, body)
    }),
  ]
}

function navigationBreadcrumbs(record: Record): Uninstall[] {
  let from = location.href

  function onNavigation(): void {
    record(() => {
      const to = location.href
      // replaceState is also how a router saves state without leaving the page.
      const breadcrumb = to === from
        ? undefined
        : {
            type: 'navigation',
            data: { from, to },
          }
      from = to
      return breadcrumb
    })
  }

  addEventListener('popstate', onNavigation)
  return [
    () => removeEventListener('popstate', onNavigation),
    ...HISTORY_METHODS.map(method => patch(history, method, original => function (this: History, ...args) {
      original.apply(this, args)
      onNavigation()
    })),
  ]
}

function uiBreadcrumbs(record: Record): Uninstall[] {
  function onClick(event: MouseEvent): void {
    record(() => event.target instanceof Element
      ? {
          type: 'ui',
          message: toSelector(event.target),
          data: { event: 'click' },
        }
      : undefined)
  }

  // In the capture phase, so a click the application stops from bubbling is recorded too.
  addEventListener('click', onClick, true)
  return [
    () => removeEventListener('click', onClick, true),
  ]
}

// The tag, id and classes of the element and its closest ancestors: never its text.
function toSelector(target: Element): string {
  const parts: string[] = []
  let element: Element | null = target
  while (element && element !== document.documentElement && parts.length < SELECTOR_DEPTH) {
    const id = element.id
      ? `#${element.id}`
      : ''
    const classes = [...element.classList].slice(0, SELECTOR_CLASSES).map(name => `.${name}`).join('')
    parts.unshift(element.localName + id + classes)
    element = element.parentElement
  }
  return parts.join(' > ')
}

function show(arg: unknown): string {
  try {
    return typeof arg === 'object' && arg !== null && !(arg instanceof Error)
      ? JSON.stringify(arg)
      : String(arg)
  }
  catch {
    return Object.prototype.toString.call(arg)
  }
}

// Puts the original back only if nobody wrapped the function after the SDK did.
function patch<T extends object, K extends keyof T>(target: T, name: K, wrap: (original: T[K]) => T[K]): Uninstall {
  const original = target[name]
  const patched = wrap(original)
  target[name] = patched
  return () => {
    if (target[name] === patched)
      target[name] = original
  }
}
