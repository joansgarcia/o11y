import type { Enabled } from '@geto11y/core'
import type { BrowserClientOptions } from './client.ts'
import { createModuleApi } from '@geto11y/core'
import { O11yClient } from './client.ts'

export type InitOptions = BrowserClientOptions & Enabled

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
} = /* @__PURE__ */ createModuleApi((options: BrowserClientOptions) => new O11yClient(options))

export { O11yClient } from './client.ts'
export type { BrowserClientOptions } from './client.ts'
export type { BeforeSend, BreadcrumbInput, CaptureContext, Context, ContextName, EventHint, Level, O11yEvent, User } from '@geto11y/core'
