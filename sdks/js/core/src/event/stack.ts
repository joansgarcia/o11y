import type { Frame } from './event.generated.ts'

const MAX_FRAMES = 100
const V8_FRAME = /^\s*at (.*)$/
const V8_NAMED = /^(.*?) \((.*)\)$/
const V8_ASYNC = /^async /
const V8_NEW = /^new /
const V8_METHOD_ALIAS = / \[as [^\]]*\]$/
const V8_EVAL = 'eval at '
const V8_EVAL_POSITION = /^(.+?:\d+:\d+)\)/
const AT_SIGN_FRAME = /^([^@]*)@(.*)$/
const AT_SIGN_ASYNC = /^(?:.*\*|async )/
const GECKO_EVAL = /^(.*?) line (\d+) > (?:eval|Function)/
const JSC_CODE_MARKER = /^(?:global|eval|module) code$/
const NO_FILE = /^(?:<anonymous>|native|unknown location|index \d+|\[native code\])$/
const LOCATION = /^(.+?)(?::(\d+))?(?::(\d+))?$/
const DEPENDENCY = /(?:^|[\\/])node_modules[\\/]/
const WEB_URL = /^https?:\/\//

export type InAppPattern = string | RegExp

export interface InAppRules {
  exclude: readonly InAppPattern[]
  // The origin of the page: a script served from another one is not the application's.
  origin: string | undefined
}

// The RegExps are copies: matching writes lastIndex, and the host application's may be frozen or in use.
export function toInAppRules(exclude: unknown, origin?: string): InAppRules {
  const patterns: InAppPattern[] = []
  for (const pattern of Array.isArray(exclude)
    ? exclude
    : []) {
    if (pattern instanceof RegExp)
      patterns.push(new RegExp(pattern.source, pattern.flags))
    else if (typeof pattern === 'string' && pattern !== '')
      patterns.push(pattern)
  }
  return { exclude: patterns, origin }
}

export function parseStack(stack: string, message: string, rules: InAppRules): Frame[] {
  const lines = withoutHeader(stack, message).split('\n')
  const v8 = lines.flatMap(line => V8_FRAME.exec(line)?.[1] ?? [])
  if (v8.length > 0)
    return dropMiddle(v8).map(call => parseV8(call.trim(), rules))
  const atSign = lines.flatMap((line) => {
    const frame = AT_SIGN_FRAME.exec(line.trim())
    return frame
      ? [frame]
      : []
  })
  return dropMiddle(atSign).map(frame => parseAtSign(frame[1]!, frame[2]!, rules))
}

export function dropMiddle<T>(frames: T[]): T[] {
  if (frames.length <= MAX_FRAMES)
    return frames
  const half = MAX_FRAMES / 2
  return [
    ...frames.slice(0, half),
    ...frames.slice(-half),
  ]
}

// V8 prints "Name: message" before the frames, and a line of the message can look like one.
function withoutHeader(stack: string, message: string): string {
  const start = message === ''
    ? -1
    : stack.indexOf(message)
  if (start < 0)
    return stack
  const name = stack.slice(0, start)
  const rest = stack.slice(start + message.length)
  const isHeader = (name === '' || (!name.includes('\n') && name.endsWith(': ')))
    && (rest === '' || rest.startsWith('\n'))
  return isHeader
    ? rest
    : stack
}

function parseV8(line: string, rules: InAppRules): Frame {
  const call = line.replace(V8_ASYNC, '')
  const named = V8_NAMED.exec(call)
  if (!named)
    return toFrame('', call, rules)

  const name = named[1]!.replace(V8_NEW, '').replace(V8_METHOD_ALIAS, '')
  const location = named[2]!
  return toFrame(name, location.startsWith(V8_EVAL)
    ? evalCallSite(location)
    : location, rules)
}

function evalCallSite(location: string): string {
  const innermost = location.slice(location.lastIndexOf(V8_EVAL))
  const open = innermost.indexOf(' (')
  return open < 0
    ? ''
    : V8_EVAL_POSITION.exec(innermost.slice(open + 2))?.[1] ?? ''
}

function parseAtSign(name: string, location: string, rules: InAppRules): Frame {
  const evaluated = GECKO_EVAL.exec(location)
  return toFrame(name.replace(AT_SIGN_ASYNC, ''), evaluated
    ? `${evaluated[1]}:${evaluated[2]}`
    : location, rules)
}

function toFrame(name: string, location: string, rules: InAppRules): Frame {
  const frame: Frame = {}
  if (name !== '' && name !== '<anonymous>' && !JSC_CODE_MARKER.test(name))
    frame.function = name

  const [, filename, lineno, colno] = LOCATION.exec(location) ?? []
  if (filename !== undefined && !NO_FILE.test(filename)) {
    frame.filename = filename
    if (lineno !== undefined)
      frame.lineno = Number(lineno)
    if (colno !== undefined)
      frame.colno = Number(colno)
  }

  frame.in_app = isInApp(frame.filename, rules)
  return frame
}

function isInApp(filename: string | undefined, rules: InAppRules): boolean {
  if (filename === undefined || filename.startsWith('node:') || DEPENDENCY.test(filename))
    return false
  if (rules.origin !== undefined && WEB_URL.test(filename) && !filename.startsWith(`${rules.origin}/`))
    return false
  return !rules.exclude.some(pattern => matches(pattern, filename))
}

function matches(pattern: InAppPattern, filename: string): boolean {
  if (typeof pattern === 'string')
    return filename.includes(pattern)
  // A global or sticky RegExp resumes from where its last match ended.
  pattern.lastIndex = 0
  return pattern.test(filename)
}
