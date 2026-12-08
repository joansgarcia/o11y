import type { Enabled } from '@geto11y/core'
import type { NodeClientOptions } from './client.ts'
import { createModuleApi } from '@geto11y/core'
import { O11yClient } from './client.ts'

export type InitOptions = NodeClientOptions & Enabled

const api = /* @__PURE__ */ createModuleApi((options: NodeClientOptions) => new O11yClient(options))

export const {
  init,
  captureException,
  setUser,
  setTag,
  setTags,
  setExtra,
  setContext,
  addBreadcrumb,
  flush,
  close,
} = api

export function withScope<T>(fn: () => T): T {
  const client = api.client()
  return client
    ? client.withScope(fn)
    : fn()
}

export { O11yClient } from './client.ts'
export type { NodeClientOptions } from './client.ts'
export type { BeforeSend, BreadcrumbInput, CaptureContext, Context, ContextName, EventHint, Level, O11yEvent, User } from '@geto11y/core'
