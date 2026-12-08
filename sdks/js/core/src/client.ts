import type { O11YEvent } from './event.generated.ts'
import type { RedactionTerms } from './redaction.ts'
import type { InAppPattern, InAppRules } from './stack.ts'
import { v7 as uuidV7 } from 'uuid'
import { MAX_MESSAGE, toExceptions, truncateCodePoints } from './exceptions.ts'
import { redactEvent, toRedactionTerms } from './redaction.ts'
import { toInAppRules } from './stack.ts'

const MAX_TAGS = 50
const MAX_TAG_VALUE = 200
const MAX_USER_ID = 200
const MAX_EXTRA_BYTES = 16384
const MAX_EVENT_BYTES = 128 * 1024
const LEVELS: readonly string[] = ['fatal', 'error', 'warning']

export type Level = NonNullable<O11YEvent['level']>

export interface CaptureContext {
  tags?: Record<string, string>
  extra?: Record<string, unknown>
  user?: { id: string }
  level?: Level
}

export interface ClientOptions {
  endpoint: string
  ingestKey: string
  environment?: string
  release?: string
  debug?: boolean
  inAppExclude?: InAppPattern[]
  redactKeys?: string[]
}

export interface Runtime {
  platform: string
  sdk: { name: string, version: string }
  contexts?: O11YEvent['contexts']
}

export abstract class BaseClient {
  protected readonly options: ClientOptions
  private readonly runtime: Runtime
  private readonly inApp: InAppRules
  private readonly redactionTerms: RedactionTerms
  private readonly inflight = new Set<Promise<void>>()

  protected constructor(options: ClientOptions, runtime: Runtime) {
    this.options = options
    this.runtime = runtime
    this.inApp = toInAppRules(options.inAppExclude)
    this.redactionTerms = toRedactionTerms(options.redactKeys)
  }

  captureException(error: unknown, context: CaptureContext = {}): string | undefined {
    try {
      const event = this.buildEvent(error, context)
      this.dispatch(event)
      return event.event_id
    }
    catch (err) {
      this.debug('captureException failed', err)
      return undefined
    }
  }

  async flush(): Promise<void> {
    await Promise.allSettled([...this.inflight])
  }

  protected abstract send(event: O11YEvent): Promise<void>

  protected debug(message: string, err?: unknown): void {
    if (this.options.debug)
      console.warn(`[o11y] ${message}`, err ?? '')
  }

  private dispatch(event: O11YEvent): void {
    let sending: Promise<void>
    try {
      sending = this.send(event)
    }
    catch (err) {
      this.debug('send failed', err)
      return
    }
    const tracked = sending.catch(err => this.debug('send failed', err)).finally(() => this.inflight.delete(tracked))
    this.inflight.add(tracked)
  }

  private buildEvent(error: unknown, context: CaptureContext): O11YEvent {
    const event: O11YEvent = {
      event_id: uuidV7(),
      timestamp: new Date().toISOString(),
      platform: this.runtime.platform,
      sdk: this.runtime.sdk,
      level: LEVELS.includes(context.level as string)
        ? context.level!
        : 'error',
      handled: true,
      mechanism: 'manual',
      exceptions: toExceptions(error, this.inApp),
    }

    if (this.runtime.contexts)
      event.contexts = this.runtime.contexts
    if (this.options.environment)
      event.environment = this.options.environment
    if (this.options.release)
      event.release = this.options.release

    const tags = toTags(context.tags)
    if (tags)
      event.tags = tags

    const user = toUser(context.user)
    if (user)
      event.user = user

    const extra = toExtra(context.extra)
    if (extra)
      event.extra = extra

    return fitSize(fitFields(redactEvent(event, this.redactionTerms)))
  }
}

function toTags(tags: CaptureContext['tags']): Record<string, string> | undefined {
  if (!tags || typeof tags !== 'object' || Array.isArray(tags))
    return undefined
  const result: Record<string, string> = {}
  for (const [key, value] of Object.entries(tags)) {
    if (Object.keys(result).length >= MAX_TAGS)
      break
    if (typeof value !== 'string')
      continue
    result[key] = truncateCodePoints(value, MAX_TAG_VALUE)
  }
  return Object.keys(result).length > 0
    ? result
    : undefined
}

function toUser(user: CaptureContext['user']): { id: string } | undefined {
  if (typeof user?.id !== 'string' || user.id === '')
    return undefined
  return {
    id: truncateCodePoints(user.id, MAX_USER_ID),
  }
}

function toExtra(extra: CaptureContext['extra']): Record<string, unknown> | undefined {
  if (!extra || typeof extra !== 'object' || Array.isArray(extra))
    return undefined
  try {
    const json = JSON.stringify(extra)
    if (json === undefined || byteLength(json) > MAX_EXTRA_BYTES)
      return undefined
    const parsed: unknown = JSON.parse(json)
    return typeof parsed === 'object' && parsed !== null && !Array.isArray(parsed)
      ? parsed as Record<string, unknown>
      : undefined
  }
  catch {
    return undefined
  }
}

// Redaction can lengthen a value, so the limits it may break apply again.
function fitFields(event: O11YEvent): O11YEvent {
  for (const exception of event.exceptions) {
    if (exception.message !== undefined)
      exception.message = truncateCodePoints(exception.message, MAX_MESSAGE)
  }
  if (event.extra && byteLength(JSON.stringify(event.extra)) > MAX_EXTRA_BYTES)
    delete event.extra
  return event
}

function fitSize(event: O11YEvent): O11YEvent {
  if (fits(event))
    return event
  for (const exception of event.exceptions) delete exception.raw_stack
  delete event.extra
  if (fits(event))
    return event
  for (const exception of event.exceptions) delete exception.frames
  return event
}

function fits(event: O11YEvent): boolean {
  return byteLength(JSON.stringify(event)) <= MAX_EVENT_BYTES
}

function byteLength(text: string): number {
  return new TextEncoder().encode(text).length
}
