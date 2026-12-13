import type { BaseClient, CaptureContext, ClientOptions } from './client.ts'
import type { BreadcrumbInput } from './event/breadcrumbs.ts'
import type { ContextName, RequestInput, User } from './event/context.ts'
import type { Context } from './event/schema.ts'
import { LOG_PREFIX } from './client.ts'

export interface Enabled {
  enabled?: boolean
}

export interface O11y<Options, Client> {
  init: (options: Options & Enabled) => void
  // The client of the last init, for what only one runtime has (such as
  // withScope in Node); undefined when init was disabled or failed.
  client: () => Client | undefined
  captureException: (error: unknown, context?: CaptureContext) => string | undefined
  setUser: (user: User | null) => void
  setRequest: (request: RequestInput | null) => void
  setTag: (key: string, value: string) => void
  setTags: (tags: Record<string, string>) => void
  setExtra: (key: string, value: unknown) => void
  setContext: (name: ContextName, context: Context | null) => void
  addBreadcrumb: (breadcrumb: BreadcrumbInput) => void
  flush: (timeoutMs?: number) => Promise<boolean>
  close: (timeoutMs?: number) => Promise<boolean>
}

// The functions a package exports next to its client: they do nothing, and
// never throw, until init has made one.
export function defineO11y<Options extends ClientOptions, Client extends BaseClient>(
  create: (options: Options) => Client,
): O11y<Options, Client> {
  let client: Client | undefined

  return {
    init: (options) => {
      try {
        client?.close()
        client = options.enabled === false
          ? undefined
          : create(options)
      }
      catch (err) {
        client = undefined
        if (options?.debug)
          console.warn(`${LOG_PREFIX} init failed`, err)
      }
    },
    client: () => client,
    captureException: (error, context) => client?.captureException(error, context),
    setUser: user => client?.setUser(user),
    setRequest: request => client?.setRequest(request),
    setTag: (key, value) => client?.setTag(key, value),
    setTags: tags => client?.setTags(tags),
    setExtra: (key, value) => client?.setExtra(key, value),
    setContext: (name, context) => client?.setContext(name, context),
    addBreadcrumb: breadcrumb => client?.addBreadcrumb(breadcrumb),
    flush: timeoutMs => client?.flush(timeoutMs) ?? Promise.resolve(true),
    close: timeoutMs => client?.close(timeoutMs) ?? Promise.resolve(true),
  }
}
