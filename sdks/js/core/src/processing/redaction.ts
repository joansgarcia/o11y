import type { O11YEvent } from '../event/event.generated.ts'

const MARKER = '[redacted]'
const DEFAULT_TERMS: readonly string[] = [
  'password',
  'passwd',
  'pwd',
  'secret',
  'token',
  'apikey',
  'auth',
  'authorization',
  'cookie',
  'session',
  'csrf',
  'xsrf',
  'credential',
  'privatekey',
  'card',
  'cvv',
  'ssn',
]

const JWT_CANDIDATE = /[\w.-]+/g
const JWT_START = /\beyJ[\w-]/
// The whitespace classes are spelled out because the server matches ASCII
// whitespace only, and \s here would also match Unicode spaces.
const BEARER = /\b(bearer)[\t\n\f\r ]+[\w\-.~+/]+=*/gi
// The scheme is a lookbehind so the scan starts at each "://": matching it
// forward from every word boundary is quadratic on dotted text such as a
// minified stack.
const USERINFO = /(?<=\b[A-Z][A-Z0-9+.-]*):\/\/[^\t\n\f\r /?#@:]+:[^\t\n\f\r /?#@]*@/gi
const CARD = /\b\d(?:[ -]?\d){12,18}\b/g
const CARD_SEPARATORS = /[ -]/g
const URL_SCHEME = /^[A-Z][A-Z0-9+.-]*:\/\//i
const KEY_SEPARATORS = /[-_]/g
const KEYED_CONTEXTS = ['runtime', 'os', 'browser'] as const

type RedactText = (text: string) => string

export type RedactionTerms = readonly string[]

export function toRedactionTerms(redactKeys: unknown): RedactionTerms {
  const own = Array.isArray(redactKeys)
    ? redactKeys.filter(key => typeof key === 'string')
    : []
  return [
    ...DEFAULT_TERMS,
    ...own,
  ].map(normalizeKey).filter(term => term !== '')
}

export function redactEvent(event: O11YEvent, terms: RedactionTerms): O11YEvent {
  const redacted: O11YEvent = {
    ...event,
    exceptions: event.exceptions.map((exception) => {
      const copy = { ...exception }
      if (exception.message !== undefined)
        copy.message = redactText(exception.message)
      if (exception.raw_stack !== undefined)
        copy.raw_stack = redactText(exception.raw_stack)
      return copy
    }) as O11YEvent['exceptions'],
  }

  if (event.tags)
    redacted.tags = redactMap(event.tags, terms)
  if (event.contexts) {
    redacted.contexts = { ...event.contexts }
    for (const name of KEYED_CONTEXTS) {
      const context = event.contexts[name]
      if (context)
        redacted.contexts[name] = redactMap(context, terms)
    }
  }
  if (event.request?.url !== undefined) {
    redacted.request = {
      ...event.request,
      url: redactUrl(event.request.url, terms),
    }
  }
  if (event.extra)
    redacted.extra = redactValue(event.extra, terms, text => redactExtraText(text, terms)) as NonNullable<O11YEvent['extra']>
  if (event.breadcrumbs) {
    redacted.breadcrumbs = event.breadcrumbs.map((breadcrumb) => {
      const copy = { ...breadcrumb }
      if (breadcrumb.message !== undefined)
        copy.message = redactText(breadcrumb.message)
      if (breadcrumb.data)
        copy.data = redactValue(breadcrumb.data, terms, text => redactDataText(text, terms)) as NonNullable<typeof breadcrumb.data>
      return copy
    })
  }

  return redacted
}

function redactMap<T extends Record<string, unknown>>(map: T, terms: RedactionTerms): T {
  return Object.fromEntries(Object.entries(map).map(([key, value]) => [
    key,
    isSensitive(key, terms)
      ? MARKER
      : value,
  ])) as T
}

function redactValue(value: unknown, terms: RedactionTerms, text: RedactText): unknown {
  if (typeof value === 'string')
    return text(value)
  if (Array.isArray(value))
    return value.map(child => redactValue(child, terms, text))
  if (typeof value !== 'object' || value === null)
    return value
  return Object.fromEntries(Object.entries(value).map(([key, child]) => [
    key,
    isSensitive(key, terms)
      ? MARKER
      : redactValue(child, terms, text),
  ]))
}

function redactExtraText(text: string, terms: RedactionTerms): string {
  return URL_SCHEME.test(text)
    ? redactUrl(text, terms)
    : redactText(text)
}

function redactDataText(text: string, terms: RedactionTerms): string {
  return URL_SCHEME.test(text)
    ? redactUrl(text, terms)
    : text
}

function redactUrl(url: string, terms: RedactionTerms): string {
  const clean = redactText(url)
  const start = clean.indexOf('?')
  if (start < 0)
    return clean
  const hash = clean.indexOf('#', start)
  const end = hash < 0
    ? clean.length
    : hash

  const params = clean.slice(start + 1, end).split('&').map((param) => {
    const equals = param.indexOf('=')
    if (equals < 0)
      return param
    const name = param.slice(0, equals)
    return isSensitive(decodeQueryKey(name), terms)
      ? `${name}=${MARKER}`
      : param
  })
  return clean.slice(0, start + 1) + params.join('&') + clean.slice(end)
}

function redactText(text: string): string {
  return redactJwts(text)
    .replace(BEARER, `$1 ${MARKER}`)
    .replace(USERINFO, `://${MARKER}@`)
    .replace(CARD, digits => isCard(digits)
      ? MARKER
      : digits)
}

// A JWT is the server's \beyJ[\w-]+\.[\w-]+\.[\w-]*, matched by hand: as a
// regex it is quadratic here on text like "eyJ-eyJ-eyJ-".
function redactJwts(text: string): string {
  if (!text.includes('eyJ'))
    return text
  return text.replace(JWT_CANDIDATE, (candidate) => {
    const parts = candidate.split('.')
    const redacted: string[] = []
    for (let i = 0; i < parts.length; i++) {
      const part = parts[i]!
      const start = i + 2 < parts.length && parts[i + 1] !== ''
        ? part.search(JWT_START)
        : -1
      if (start < 0) {
        redacted.push(part)
        continue
      }
      redacted.push(part.slice(0, start) + MARKER)
      i += 2
    }
    return redacted.join('.')
  })
}

function isCard(grouped: string): boolean {
  const digits = grouped.replace(CARD_SEPARATORS, '')
  let sum = 0
  for (let i = 0; i < digits.length; i++) {
    let digit = Number(digits[digits.length - 1 - i])
    if (i % 2 === 1) {
      digit *= 2
      if (digit > 9)
        digit -= 9
    }
    sum += digit
  }
  return sum % 10 === 0
}

function isSensitive(key: string, terms: RedactionTerms): boolean {
  const normalized = normalizeKey(key)
  return terms.some(term => normalized.includes(term))
}

function decodeQueryKey(key: string): string {
  try {
    return decodeURIComponent(key.replace(/\+/g, ' '))
  }
  catch {
    return key
  }
}

function normalizeKey(key: string): string {
  return key.toLowerCase().replace(KEY_SEPARATORS, '')
}
