import type { BreadcrumbInput, CaptureContext, Context, ContextName, User } from '@geto11y/core'
import type { NodeClientOptions } from './client.ts'
import { LOG_PREFIX } from '@geto11y/core'
import { O11yClient } from './client.ts'

export interface InitOptions extends NodeClientOptions {
  enabled?: boolean
}

let client: O11yClient | undefined

export function init(options: InitOptions): void {
  try {
    client?.close()
    client = options.enabled === false
      ? undefined
      : new O11yClient(options)
  }
  catch (err) {
    client = undefined
    if (options?.debug)
      console.warn(`${LOG_PREFIX} init failed`, err)
  }
}

export function captureException(error: unknown, context?: CaptureContext): string | undefined {
  return client?.captureException(error, context)
}

export function setUser(user: User | null): void {
  client?.setUser(user)
}

export function setTag(key: string, value: string): void {
  client?.setTag(key, value)
}

export function setTags(tags: Record<string, string>): void {
  client?.setTags(tags)
}

export function setExtra(key: string, value: unknown): void {
  client?.setExtra(key, value)
}

export function setContext(name: ContextName, context: Context | null): void {
  client?.setContext(name, context)
}

export function addBreadcrumb(breadcrumb: BreadcrumbInput): void {
  client?.addBreadcrumb(breadcrumb)
}

export function withScope<T>(fn: () => T): T {
  return client
    ? client.withScope(fn)
    : fn()
}

export function flush(timeoutMs?: number): Promise<boolean> {
  return client
    ? client.flush(timeoutMs)
    : Promise.resolve(true)
}

export function close(timeoutMs?: number): Promise<boolean> {
  return client
    ? client.close(timeoutMs)
    : Promise.resolve(true)
}

export { O11yClient } from './client.ts'
export type { NodeClientOptions } from './client.ts'
export type { BeforeSend, BreadcrumbInput, CaptureContext, Context, ContextName, EventHint, Level, O11yEvent, User } from '@geto11y/core'
