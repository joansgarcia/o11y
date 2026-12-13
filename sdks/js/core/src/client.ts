import type { BreadcrumbInput } from './event/breadcrumbs.ts'
import type { ContextName, RequestInput, User } from './event/context.ts'
import type { Context, O11YEvent } from './event/schema.ts'
import type { InAppPattern, InAppRules } from './event/stack.ts'
import type { RedactionTerms } from './processing/redaction.ts'
import type { Transport } from './transport/transport.ts'
import { toBreadcrumb, toMaxBreadcrumbs } from './event/breadcrumbs.ts'
import { toExtra, toGroupKey, toTags, toUser } from './event/context.ts'
import { toExceptions } from './event/exceptions.ts'
import { Scope } from './event/scope.ts'
import { toInAppRules } from './event/stack.ts'
import { fitFields, fitSize } from './processing/limits.ts'
import { redactEvent, toRedactionTerms } from './processing/redaction.ts'
import { EventQueue } from './transport/queue.ts'
import { asRecord, toJsonRecord } from './utils/json.ts'
import { uuidV7 } from './utils/uuid.ts'

const DEFAULT_FLUSH_TIMEOUT_MS = 2000
const DEFAULT_SAMPLE_RATE = 1
export const LOG_PREFIX = '[o11y]'
const LEVELS: readonly string[] = ['fatal', 'error', 'warning']

export type Level = NonNullable<O11YEvent['level']>
export type Mechanism = NonNullable<O11YEvent['mechanism']>

export interface CaptureContext {
  tags?: Record<string, string>
  extra?: Record<string, unknown>
  user?: User
  level?: Level
  // A Custom Group Key: 1 to 10 strings of 1 to 200 characters.
  groupKey?: string[]
}

export interface EventHint {
  originalException: unknown
}

// Returns the Event to send, or null to drop it.
export type BeforeSend = (event: O11YEvent, hint: EventHint) => O11YEvent | null

export interface ClientOptions {
  endpoint: string
  ingestKey: string
  environment?: string
  release?: string
  debug?: boolean
  // The share of Events to send, from 0 to 1.
  sampleRate?: number
  beforeSend?: BeforeSend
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
  origin?: string
}

export abstract class BaseClient {
  protected readonly options: ClientOptions
  private readonly runtime: Runtime
  private readonly inApp: InAppRules
  private readonly redactionTerms: RedactionTerms
  private readonly maxBreadcrumbs: number
  private readonly sampleRate: number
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
    this.inApp = toInAppRules(options.inAppExclude, runtime.origin)
    this.redactionTerms = toRedactionTerms(options.redactKeys)
    this.maxBreadcrumbs = toMaxBreadcrumbs(options.maxBreadcrumbs)
    this.sampleRate = toSampleRate(options.sampleRate)
  }

  captureException(error: unknown, context: CaptureContext = {}): string | undefined {
    return this.capture(error, context, { handled: true, mechanism: 'manual' })
  }

  setUser(user: User | null): void {
    this.changeScope('setUser', scope => scope.setUser(user))
  }

  // The request being served. In Node, call it inside withScope so it does not
  // reach the Events of other requests.
  setRequest(request: RequestInput | null): void {
    this.changeScope('setRequest', scope => scope.setRequest(request))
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

  protected beacon(): void {
    this.queue.beacon()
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
      const built = this.buildEvent(error, context, origin)
      if (Math.random() >= this.sampleRate) {
        this.debug('Event dropped by sampleRate')
        return undefined
      }
      const redacted = fitSize(fitFields(redactEvent(built, this.redactionTerms)))
      const event = this.applyBeforeSend(redacted, error)
      if (!event) {
        this.debug('Event dropped by beforeSend')
        return undefined
      }
      return this.queue.add(event)
        ? event.event_id
        : undefined
    }
    catch (err) {
      this.debug('capture failed', err)
      return undefined
    }
  }

  private applyBeforeSend(event: O11YEvent, error: unknown): O11YEvent | null {
    const beforeSend = this.options.beforeSend
    if (typeof beforeSend !== 'function')
      return event
    try {
      // The hook gets a copy, so what it changed before throwing is not sent.
      const result = beforeSend(structuredClone(event), { originalException: error })
      if (result === null)
        return null
      const sendable = toSendable(result)
      this.setGroupKey(sendable, sendable.group_key)
      return fitSize(fitFields(sendable))
    }
    catch (err) {
      this.debug('beforeSend failed, the Event is sent as it was', err)
      return event
    }
  }

  private setGroupKey(event: O11YEvent, groupKey: unknown): void {
    delete event.group_key
    if (groupKey === undefined)
      return
    const valid = toGroupKey(groupKey)
    if (valid)
      event.group_key = valid
    else
      this.debug('groupKey is not valid, the Event is sent without it')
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

    if (scope.request)
      event.request = scope.request

    const extra = toExtra({
      ...scope.extra,
      ...asRecord(context.extra),
    })
    if (extra)
      event.extra = extra

    if (scope.breadcrumbs.length > 0)
      event.breadcrumbs = scope.breadcrumbs

    this.setGroupKey(event, context.groupKey)

    return event
  }
}

function toSampleRate(option: unknown): number {
  return typeof option === 'number' && option >= 0 && option <= 1
    ? option
    : DEFAULT_SAMPLE_RATE
}

// What a hook returns goes through the same serialization as the rest, so a
// cycle or a BigInt in it cannot break the batch it is sent in.
function toSendable(event: unknown): O11YEvent {
  const sendable = toJsonRecord(event)
  if (!sendable || !Array.isArray(sendable.exceptions))
    throw new TypeError('beforeSend must return an Event or null')
  return sendable as unknown as O11YEvent
}
