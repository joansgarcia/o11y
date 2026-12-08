import type { O11YEvent } from './event.generated.ts'
import type { InAppRules } from './stack.ts'
import { stringify } from './json.ts'
import { parseStack } from './stack.ts'

type Exception = O11YEvent['exceptions'][number]

export const MAX_EXCEPTIONS = 5
export const MAX_MESSAGE = 8192

export function truncateCodePoints(text: string, max: number): string {
  if (text.length <= max)
    return text
  return Array.from(text).slice(0, max).join('')
}

export function toExceptions(value: unknown, inApp: InAppRules): O11YEvent['exceptions'] {
  const exceptions: Exception[] = []
  const seen = new Set<unknown>()
  let current = value

  while (exceptions.length < MAX_EXCEPTIONS && !seen.has(current)) {
    seen.add(current)
    exceptions.push(toException(current, inApp))
    if (!(current instanceof Error) || current.cause === undefined)
      break
    current = current.cause
  }

  return exceptions as O11YEvent['exceptions']
}

function toException(value: unknown, inApp: InAppRules): Exception {
  if (!(value instanceof Error)) {
    return {
      type: 'Error',
      message: truncateCodePoints(describe(value), MAX_MESSAGE),
    }
  }

  const exception: Exception = {
    type: typeof value.name === 'string' && value.name !== ''
      ? value.name
      : 'Error',
    message: truncateCodePoints(describe(value.message), MAX_MESSAGE),
  }
  if (typeof value.stack === 'string' && value.stack !== '') {
    exception.raw_stack = value.stack
    const frames = parseStack(value.stack, typeof value.message === 'string'
      ? value.message
      : '', inApp)
    if (frames.length > 0)
      exception.frames = frames
  }
  return exception
}

function describe(value: unknown): string {
  if (typeof value === 'string')
    return value
  try {
    return typeof value === 'object' && value !== null
      ? stringify(value) ?? String(value)
      : String(value)
  }
  catch {
    return Object.prototype.toString.call(value)
  }
}
