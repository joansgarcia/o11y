import type { Context, EventRequest, O11YEvent } from './schema.ts'
import { byteLength, isRecord, toJsonRecord } from '../utils/json.ts'
import { truncateCodePoints } from '../utils/text.ts'

const MAX_TAGS = 50
const MAX_TAG_VALUE = 200
const MAX_USER_ID = 200
export const MAX_EXTRA_BYTES = 16384
const MAX_GROUP_KEY_ENTRIES = 10
const MAX_GROUP_KEY_ENTRY = 200
const CONTEXT_NAMES = Object.keys({
  runtime: true,
  os: true,
  browser: true,
} satisfies Record<ContextName, true>)

export type ContextName = keyof NonNullable<O11YEvent['contexts']>

export type GroupKey = NonNullable<O11YEvent['group_key']>

export interface User {
  id: string
}

// Takes undefined so the IncomingMessage of Node fits as it is.
export interface RequestInput {
  url?: string | undefined
  method?: string | undefined
}

export function isContextName(name: unknown): name is ContextName {
  return CONTEXT_NAMES.includes(name as string)
}

export function toContext(context: unknown): Context | undefined {
  if (!isRecord(context))
    return undefined
  const strings = Object.entries(context).filter(([, value]) => typeof value === 'string')
  return strings.length > 0
    ? Object.fromEntries(strings) as Context
    : undefined
}

export function toTags(tags: Record<string, unknown>): Record<string, string> | undefined {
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

export function toUser(user: unknown): User | undefined {
  const id = isRecord(user)
    ? user.id
    : undefined
  if (typeof id !== 'string' || id === '')
    return undefined
  return {
    id: truncateCodePoints(id, MAX_USER_ID),
  }
}

export function toRequest(request: unknown): EventRequest | undefined {
  if (!isRecord(request))
    return undefined
  const { url, method } = request
  const result: EventRequest = {}
  if (typeof url === 'string')
    result.url = url
  if (typeof method === 'string')
    result.method = method
  return Object.keys(result).length > 0
    ? result
    : undefined
}

// A Custom Group Key is never trimmed to fit: a shorter one would group the
// Event with others it does not belong to.
export function toGroupKey(groupKey: unknown): GroupKey | undefined {
  if (!Array.isArray(groupKey) || groupKey.length < 1 || groupKey.length > MAX_GROUP_KEY_ENTRIES)
    return undefined
  const valid = groupKey.every(entry => typeof entry === 'string'
    && entry !== ''
    && (entry.length <= MAX_GROUP_KEY_ENTRY || Array.from(entry).length <= MAX_GROUP_KEY_ENTRY))
  return valid
    ? [...groupKey] as GroupKey
    : undefined
}

export function toExtra(extra: Record<string, unknown>): Record<string, unknown> | undefined {
  const result: Record<string, unknown> = {}
  for (const [key, value] of Object.entries(extra))
    Object.assign(result, toJsonRecord({ [key]: value }))

  const size = Object.keys(result).length
  return size > 0 && byteLength(JSON.stringify(result)) <= MAX_EXTRA_BYTES
    ? result
    : undefined
}
