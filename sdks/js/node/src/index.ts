import type { CaptureContext } from '@geto11y/core'
import type { NodeClientOptions } from './client.ts'
import { O11yClient } from './client.ts'

export interface InitOptions extends NodeClientOptions {
  enabled?: boolean
}

let client: O11yClient | undefined

export function init(options: InitOptions): void {
  try {
    client = options.enabled === false
      ? undefined
      : new O11yClient(options)
  }
  catch (err) {
    client = undefined
    if (options?.debug)
      console.warn('[o11y] init failed', err)
  }
}

export function captureException(error: unknown, context?: CaptureContext): string | undefined {
  return client?.captureException(error, context)
}

export { O11yClient } from './client.ts'
export type { NodeClientOptions } from './client.ts'
export type { CaptureContext, Level, O11yEvent } from '@geto11y/core'
