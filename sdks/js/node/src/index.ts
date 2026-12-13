import type {
  BeforeSend,
  BreadcrumbInput,
  CaptureContext,
  Context,
  ContextName,
  Enabled,
  EventHint,
  Level,
  O11yEvent,
  RequestInput,
  User,
} from '@geto11y/core'
import type { NodeClientOptions } from './client.ts'
import { defineO11y } from '@geto11y/core'
import { O11yClient } from './client.ts'

export type InitOptions = NodeClientOptions & Enabled

const base = defineO11y((options: NodeClientOptions) => new O11yClient(options))

export const o11y = {
  ...base,
  withScope<T>(fn: () => T): T {
    const client = base.client()
    return client
      ? client.withScope(fn)
      : fn()
  },
}

export { O11yClient }
export type {
  BeforeSend,
  BreadcrumbInput,
  CaptureContext,
  Context,
  ContextName,
  EventHint,
  Level,
  NodeClientOptions,
  O11yEvent,
  RequestInput,
  User,
}
