import type { BreadcrumbInput } from './breadcrumbs.ts'
import type { ContextName, User } from './context.ts'
import type { Context, O11YEvent } from './event.generated.ts'
import type { RedactionTerms } from './redaction.ts'
import type { InAppPattern, InAppRules } from './stack.ts'
import type { Transport } from './transport.ts'
import { v7 as uuidV7 } from 'uuid'
import { MAX_BREADCRUMB_MESSAGE, toBreadcrumb, toMaxBreadcrumbs } from './breadcrumbs.ts'
import { MAX_EXTRA_BYTES, toExtra, toTags, toUser } from './context.ts'
import { MAX_MESSAGE, toExceptions, truncateCodePoints } from './exceptions.ts'
import { asRecord, byteLength } from './json.ts'
import { EventQueue } from './queue.ts'
import { redactEvent, toRedactionTerms } from './redaction.ts'
import { Scope } from './scope.ts'
import { toInAppRules } from './stack.ts'

const MAX_EVENT_BYTES = 128 * 1024
const DEFAULT_FLUSH_TIMEOUT_MS = 2000
export const LOG_PREFIX = '[o11y]'
const LEVELS: readonly string[] = ['fatal', 'error', 'warning']

export type Level = NonNullable<O11YEvent['level']>
export type Mechanism = NonNullable<O11YEvent['mechanism']>

export interface CaptureContext {
  tags?: Record<string, string>
  extra?: Record<string, unknown>
  user?: User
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
  maxBreadcrumbs?: number
  maxQueueSize?: number
}

interface Origin {
  handled: boolean
  mechanism: Mechanism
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
  private readonly maxBreadcrumbs: number
  private readonly queue: EventQueue
  private readonly globalScope = new Scope()
  private closed = false

  protected constructor(options: ClientOptions, runtime: Runtime, transport: Transport) {
    this.options = options
    this.runtime = runtime
    this.queue = new EventQueue(transport, {
      maxQueueSize: options.maxQueueSize,
      debug: (message, err) => this.debug(message, err),
    })
    this.inApp = toInAppRules(options.inAppExclude)
    this.redactionTerms = toRedactionTerms(options.redactKeys)
    this.maxBreadcrumbs = toMaxBreadcrumbs(options.maxBreadcrumbs)
  }

  captureException(error: unknown, context: CaptureContext = {}): string | undefined {
    return this.capture(error, context, { handled: true, mechanism: 'manual' })
  }

  setUser(user: User | null): void {
    this.changeScope('setUser', scope => scope.setUser(user))
  }

  setTag(key: string, value: string): void {
    this.changeScope('setTag', scope => scope.setTag(key, value))
  }

  setTags(tags: Record<string, string>): void {
    this.changeScope('setTags', scope => scope.setTags(tags))
  }

  setExtra(key: string, value: unknown): void {
    this.changeScope('setExtra', scope => scope.setExtra(key, value))
  }

  setContext(name: ContextName, context: Context | null): void {
    this.changeScope('setContext', scope => scope.setContext(name, context))
  }

  addBreadcrumb(breadcrumb: BreadcrumbInput): void {
    this.changeScope('addBreadcrumb', scope => scope.addBreadcrumb(toBreadcrumb(breadcrumb), this.maxBreadcrumbs))
  }

  flush(timeoutMs: number = DEFAULT_FLUSH_TIMEOUT_MS): Promise<boolean> {
    return this.queue.flush(timeoutMs)
  }

  async close(timeoutMs: number = DEFAULT_FLUSH_TIMEOUT_MS): Promise<boolean> {
    this.closed = true
    const drained = await this.flush(timeoutMs)
    this.queue.stop()
    return drained
  }

  protected captureUnhandled(error: unknown, mechanism: Mechanism, level: Level): string | undefined {
    return this.capture(error, { level }, { handled: false, mechanism })
  }

  protected currentScope(): Scope {
    return this.globalScope
  }

  protected debug(message: string, err?: unknown): void {
    if (this.options.debug)
      console.warn(`${LOG_PREFIX} ${message}`, err ?? '')
  }

  private capture(error: unknown, context: CaptureContext, origin: Origin): string | undefined {
    try {
      if (this.closed)
        return undefined
      const event = this.buildEvent(error, context, origin)
      return this.queue.add(event)
        ? event.event_id
        : undefined
    }
    catch (err) {
      this.debug('capture failed', err)
      return undefined
    }
  }

  private changeScope(action: string, change: (scope: Scope) => void): void {
    try {
      change(this.currentScope())
    }
    catch (err) {
      this.debug(`${action} failed`, err)
    }
  }

  private buildEvent(error: unknown, context: CaptureContext, origin: Origin): O11YEvent {
    const event: O11YEvent = {
      event_id: uuidV7(),
      timestamp: new Date().toISOString(),
      platform: this.runtime.platform,
      sdk: this.runtime.sdk,
      level: LEVELS.includes(context.level as string)
        ? context.level!
        : 'error',
      handled: origin.handled,
      mechanism: origin.mechanism,
      exceptions: toExceptions(error, this.inApp),
    }

    const scope = this.currentScope()

    const contexts = {
      ...this.runtime.contexts,
      ...scope.contexts,
    }
    if (Object.keys(contexts).length > 0)
      event.contexts = contexts
    if (this.options.environment)
      event.environment = this.options.environment
    if (this.options.release)
      event.release = this.options.release

    // The tag limit keeps the first keys, so the ones of this call go first.
    const callTags = asRecord(context.tags)
    const tags = toTags({
      ...callTags,
      ...scope.tags,
      ...callTags,
    })
    if (tags)
      event.tags = tags

    const user = toUser(context.user) ?? toUser(scope.user)
    if (user)
      event.user = user

    const extra = toExtra({
      ...scope.extra,
      ...asRecord(context.extra),
    })
    if (extra)
      event.extra = extra

    if (scope.breadcrumbs.length > 0)
      event.breadcrumbs = scope.breadcrumbs

    return fitSize(fitFields(redactEvent(event, this.redactionTerms)))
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
  for (const breadcrumb of event.breadcrumbs ?? []) {
    if (breadcrumb.message !== undefined)
      breadcrumb.message = truncateCodePoints(breadcrumb.message, MAX_BREADCRUMB_MESSAGE)
  }
  return event
}

function fitSize(event: O11YEvent): O11YEvent {
  if (fits(event))
    return event
  for (const exception of event.exceptions) delete exception.raw_stack
  delete event.extra
  if (fits(event))
    return event
  delete event.breadcrumbs
  if (fits(event))
    return event
  for (const exception of event.exceptions) delete exception.frames
  return event
}

function fits(event: O11YEvent): boolean {
  return byteLength(JSON.stringify(event)) <= MAX_EVENT_BYTES
}
