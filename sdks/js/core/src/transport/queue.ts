import type { O11YEvent } from '../event/event.generated.ts'
import type { Transport, TransportResponse } from './transport.ts'
import { byteLength } from '../utils/json.ts'

const FLUSH_INTERVAL_MS = 1000
const FLUSH_AT = 10
const MAX_BATCH = 100
const BATCH_START = '{"events":['
const BATCH_END = ']}'
const DEFAULT_MAX_QUEUE_SIZE = 100
const MAX_RETRIES = 3
const MIN_BACKOFF_MS = 1000
const MAX_BACKOFF_MS = 30_000
const RETRYABLE_STATUSES: readonly number[] = [429, 503]
const RATE_LIMITED = 429
// A longer delay overflows setTimeout, which then fires at once.
const MAX_TIMER_MS = 2 ** 31 - 1

export type Debug = (message: string, err?: unknown) => void

export interface QueueOptions {
  maxQueueSize?: number | undefined
  debug: Debug
}

interface Batch {
  events: O11YEvent[]
  body: string
}

export class EventQueue {
  private readonly transport: Transport
  private readonly maxQueueSize: number
  private readonly debug: Debug
  private readonly waiters = new Set<(drained: boolean) => void>()
  private pending: O11YEvent[] = []
  private inFlight = 0
  private draining = false
  private due = false
  private stopped = false
  private rateLimited = false
  private timer: ReturnType<typeof setTimeout> | undefined
  private wake: (() => void) | undefined

  constructor(transport: Transport, options: QueueOptions) {
    this.transport = transport
    this.maxQueueSize = toMaxQueueSize(options.maxQueueSize)
    this.debug = options.debug
  }

  add(event: O11YEvent): boolean {
    if (this.pending.length + this.inFlight >= this.maxQueueSize) {
      this.debug('queue is full, Event dropped')
      return false
    }
    this.pending.push(event)
    if (this.pending.length >= FLUSH_AT)
      this.drain()
    else
      this.schedule()
    return true
  }

  flush(timeoutMs: number): Promise<boolean> {
    if (this.stopped || this.isEmpty())
      return Promise.resolve(true)
    return new Promise<boolean>((resolve) => {
      // Not unref'd: the caller is awaiting it, and an awaited promise that
      // can no longer settle makes Node exit with an error.
      const timeout = setTimeout(() => {
        this.waiters.delete(settle)
        resolve(false)
      }, timeoutMs)
      function settle(drained: boolean): void {
        clearTimeout(timeout)
        resolve(drained)
      }
      this.waiters.add(settle)
      this.drain()
    })
  }

  // Gives what is waiting to the transport's beacon. What is already being
  // sent stays with its request.
  beacon(): void {
    const send = this.transport.beacon
    if (!send || this.rateLimited)
      return
    // What the beacon refuses, such as an Event over its quota, must not hold back the rest.
    const refused: O11YEvent[] = []
    try {
      while (this.pending.length > 0) {
        const batch = this.takeBatch()
        if (!send(batch.body))
          refused.push(...batch.events)
      }
    }
    catch (err) {
      this.debug('beacon failed', err)
    }
    this.pending.unshift(...refused)
  }

  stop(): void {
    this.stopped = true
    this.pending = []
    clearTimeout(this.timer)
    this.timer = undefined
    this.wake?.()
    this.settleWaiters(false)
  }

  private isEmpty(): boolean {
    return this.pending.length === 0 && !this.draining
  }

  private schedule(): void {
    if (this.timer !== undefined || this.draining)
      return
    this.timer = unref(setTimeout(() => {
      this.timer = undefined
      this.due = true
      this.drain()
    }, FLUSH_INTERVAL_MS))
  }

  private async drain(): Promise<void> {
    if (this.draining)
      return
    this.draining = true
    clearTimeout(this.timer)
    this.timer = undefined
    try {
      while (this.hasBatchToSend()) {
        this.due = false
        const batch = this.takeBatch()
        this.inFlight = batch.events.length
        await this.sendWithRetry(batch.body)
      }
    }
    catch (err) {
      this.debug('send failed', err)
    }
    this.inFlight = 0
    this.draining = false
    if (this.pending.length > 0) {
      this.schedule()
      return
    }
    this.settleWaiters(true)
  }

  private takeBatch(): Batch {
    const maxBytes = this.transport.maxBodyBytes ?? Infinity
    const events: O11YEvent[] = []
    const parts: string[] = []
    let bytes = BATCH_START.length + BATCH_END.length
    for (const event of this.pending.slice(0, MAX_BATCH)) {
      const part = JSON.stringify(event)
      bytes += byteLength(part) + 1
      if (bytes > maxBytes && events.length > 0)
        break
      events.push(event)
      parts.push(part)
    }
    this.pending.splice(0, events.length)
    return { events, body: BATCH_START + parts.join(',') + BATCH_END }
  }

  private settleWaiters(drained: boolean): void {
    for (const settle of this.waiters) settle(drained)
    this.waiters.clear()
  }

  private hasBatchToSend(): boolean {
    if (this.pending.length >= FLUSH_AT)
      return true
    return this.pending.length > 0 && (this.due || this.waiters.size > 0)
  }

  // One batch at a time: while it waits to be retried nothing else is sent,
  // which is the pause the protocol asks for after a 429.
  private async sendWithRetry(body: string): Promise<void> {
    for (let attempt = 0; ; attempt++) {
      const response = await this.send(body)
      if (response && !RETRYABLE_STATUSES.includes(response.status)) {
        if (response.status >= 300)
          this.debug(`batch rejected with status ${response.status}`)
        return
      }
      const exhausted = attempt === MAX_RETRIES
      if (exhausted)
        this.debug(`batch dropped after ${MAX_RETRIES} retries`)
      this.rateLimited = response?.status === RATE_LIMITED
      if (!exhausted || this.rateLimited)
        await this.sleep(toRetryDelay(attempt, response?.retryAfter))
      this.rateLimited = false
      if (exhausted || this.stopped)
        return
    }
  }

  private sleep(ms: number): Promise<void> {
    return new Promise((resolve) => {
      const timer = unref(setTimeout(resolve, ms))
      this.wake = () => {
        clearTimeout(timer)
        resolve()
      }
    })
  }

  private async send(body: string): Promise<TransportResponse | undefined> {
    try {
      return await this.transport.send(body)
    }
    catch (err) {
      this.debug('request failed', err)
      return undefined
    }
  }
}

function toMaxQueueSize(value: unknown): number {
  return typeof value === 'number' && value >= 1
    ? Math.floor(value)
    : DEFAULT_MAX_QUEUE_SIZE
}

function toRetryDelay(attempt: number, retryAfter: string | undefined): number {
  if (retryAfter !== undefined && /^\d+$/.test(retryAfter))
    return Math.min(MAX_TIMER_MS, Number(retryAfter) * 1000)
  const jittered = MIN_BACKOFF_MS * 2 ** attempt * (1 + Math.random())
  return Math.min(MAX_BACKOFF_MS, jittered)
}

// Node keeps the process alive for a pending timer unless it is unref'd.
function unref<T>(timer: T): T {
  (timer as { unref?: () => void }).unref?.()
  return timer
}
