import process from 'node:process'
import { inspect } from 'node:util'

const FATAL_EXIT_CODE = 1
const REJECTIONS_FLAG = /^--unhandled-rejections(?:=(.+))?$/
const DEFAULT_REJECTIONS_MODE = 'throw'
// The typed overloads of process leave out the origin argument of these events.
const emitter: NodeJS.EventEmitter = process
// Every client shares one listener per event: a listener each would look like
// the application's own to the others, and none would end the process.
const targets = new Set<FatalTarget>()

export type FatalMechanism = 'uncaughtException' | 'unhandledrejection'

export type OnFatalError = (error: unknown) => void

export interface FatalTarget {
  capture: (error: unknown, mechanism: FatalMechanism) => void
  flush: () => Promise<boolean>
  onFatalError: OnFatalError | undefined
  debug: (message: string, err: unknown) => void
}

export function installFatalHandlers(target: FatalTarget): () => void {
  targets.add(target)
  if (targets.size === 1) {
    process.on('uncaughtException', onUncaughtException)
    process.on('unhandledRejection', onUnhandledRejection)
  }

  return () => {
    targets.delete(target)
    if (targets.size === 0) {
      process.off('uncaughtException', onUncaughtException)
      process.off('unhandledRejection', onUnhandledRejection)
    }
  }
}

function onUncaughtException(error: unknown, origin: NodeJS.UncaughtExceptionOrigin): void {
  const exits = !hasOwnListeners('uncaughtException', onUncaughtException)
    && ![...targets].some(target => target.onFatalError)
  if (exits)
    printLikeNode(error)

  const reported = [...targets].map(async (target) => {
    await report(target, error, origin === 'unhandledRejection'
      ? 'unhandledrejection'
      : 'uncaughtException')
    callOnFatalError(target, error)
  })
  if (exits)
    void Promise.all(reported).then(() => process.exit(FATAL_EXIT_CODE))
}

// A listener of this event stops Node from applying --unhandled-rejections,
// so what each mode does when nobody listens is done here.
function onUnhandledRejection(reason: unknown): void {
  const mode = rejectionsMode()
  // Node already raised it as an uncaught exception, which reported it.
  if (mode === 'strict')
    return

  const unhandled = !hasOwnListeners('unhandledRejection', onUnhandledRejection)
  if (unhandled && mode === 'throw') {
    const error = toUncaughtError(reason)
    emitter.emit('uncaughtExceptionMonitor', error, 'unhandledRejection')
    emitter.emit('uncaughtException', error, 'unhandledRejection')
    return
  }

  for (const target of targets) void report(target, reason, 'unhandledrejection')
  if (unhandled && mode === 'warn-with-error-code') {
    process.emitWarning(inspect(reason), 'UnhandledPromiseRejectionWarning')
    process.exitCode = FATAL_EXIT_CODE
  }
}

// Node raises a reason without a stack wrapped in this error.
function toUncaughtError(reason: unknown): unknown {
  if (typeof reason === 'object' && reason !== null && 'stack' in reason)
    return reason
  const shown = typeof reason === 'string'
    ? reason
    : inspect(reason)
  const error = new Error(`This error originated either by throwing inside of an async function without a catch block, or by rejecting a promise which was not handled with .catch(). The promise rejected with the reason "${shown}".`)
  return Object.assign(error, { name: 'UnhandledPromiseRejection', code: 'ERR_UNHANDLED_REJECTION' })
}

function rejectionsMode(): string {
  const args = [
    ...(process.env.NODE_OPTIONS ?? '').split(/\s+/),
    ...process.execArgv,
  ]
  let mode = DEFAULT_REJECTIONS_MODE
  args.forEach((arg, index) => {
    const flag = REJECTIONS_FLAG.exec(arg)
    if (flag)
      mode = flag[1] ?? args[index + 1] ?? mode
  })
  return mode
}

function hasOwnListeners(event: 'uncaughtException' | 'unhandledRejection', sdkListener: unknown): boolean {
  return emitter.listeners(event).some(listener => listener !== sdkListener)
}

// Neither call throws nor rejects: the client reports its own failures.
async function report(target: FatalTarget, error: unknown, mechanism: FatalMechanism): Promise<void> {
  target.capture(error, mechanism)
  await target.flush()
}

function callOnFatalError(target: FatalTarget, error: unknown): void {
  try {
    target.onFatalError?.(error)
  }
  catch (err) {
    target.debug('onFatalError failed', err)
  }
}

function printLikeNode(error: unknown): void {
  try {
    const shown = error instanceof Error
      ? inspect(error)
      : `Uncaught ${inspect(error)}`
    process.stderr.write(`${shown}\n\nNode.js ${process.version}\n`)
  }
  catch (err) {
    for (const target of targets) target.debug('could not print the fatal error', err)
  }
}
