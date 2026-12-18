import type { Enabled } from '@geto11y/core'
import type { BrowserClientOptions } from './client.ts'
import { defineO11y } from '@geto11y/core'
import { O11yClient } from './client.ts'

export type InitOptions = BrowserClientOptions & Enabled

export const o11y = /* @__PURE__ */ defineO11y(
  (options: BrowserClientOptions) => new O11yClient(options),
)

export { O11yClient } from './client.ts'
export type { BrowserClientOptions } from './client.ts'
export type {
  BeforeSend,
  BreadcrumbInput,
  CaptureContext,
  Context,
  ContextName,
  EventHint,
  Level,
  O11yEvent,
  RequestInput,
  User,
} from '@geto11y/core'
