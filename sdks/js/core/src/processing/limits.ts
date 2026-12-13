import type { EventRequest, O11YEvent } from '../event/schema.ts'
import { MAX_BREADCRUMB_MESSAGE, PROTOCOL_MAX_BREADCRUMBS } from '../event/breadcrumbs.ts'
import { MAX_EXTRA_BYTES, toRequest, toTags, toUser } from '../event/context.ts'
import { MAX_EXCEPTIONS, MAX_MESSAGE } from '../event/exceptions.ts'
import { dropMiddle } from '../event/stack.ts'
import { asRecord, byteLength, isRecord } from '../utils/json.ts'
import { truncateCodePoints } from '../utils/text.ts'

const MAX_EVENT_BYTES = 128 * 1024
// The protocol sets no limit for these, but the server rejects the whole batch
// of an Event over MAX_EVENT_BYTES.
const MAX_REQUEST_URL = 2048
const MAX_REQUEST_METHOD = 32

// Runs again after Redaction and after beforeSend: both can lengthen a value
// that was within its limit when the Event was built.
export function fitFields(event: O11YEvent): O11YEvent {
  event.exceptions = event.exceptions.slice(0, MAX_EXCEPTIONS) as O11YEvent['exceptions']
  for (const exception of event.exceptions) {
    if (exception.message !== undefined)
      exception.message = truncateCodePoints(exception.message, MAX_MESSAGE)
    if (exception.frames)
      exception.frames = dropMiddle(exception.frames)
  }

  if (event.tags !== undefined)
    assign(event, 'tags', toTags(asRecord(event.tags)))
  if (event.user !== undefined)
    assign(event, 'user', toUser(event.user))
  if (event.request !== undefined)
    assign(event, 'request', fitRequest(event.request))
  if (event.extra !== undefined && (!isRecord(event.extra) || byteLength(JSON.stringify(event.extra)) > MAX_EXTRA_BYTES))
    delete event.extra

  if (event.breadcrumbs) {
    // The newest Breadcrumbs are the ones closest to the error.
    event.breadcrumbs = event.breadcrumbs.slice(-PROTOCOL_MAX_BREADCRUMBS)
    for (const breadcrumb of event.breadcrumbs) {
      if (breadcrumb.message !== undefined)
        breadcrumb.message = truncateCodePoints(breadcrumb.message, MAX_BREADCRUMB_MESSAGE)
    }
  }
  return event
}

export function fitSize(event: O11YEvent): O11YEvent {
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

// Not done when the request is set: cutting a secret in two before Redaction
// would keep it from being recognized.
function fitRequest(value: unknown): EventRequest | undefined {
  const request = toRequest(value)
  if (request?.url !== undefined)
    request.url = truncateCodePoints(request.url, MAX_REQUEST_URL)
  if (request?.method !== undefined)
    request.method = truncateCodePoints(request.method, MAX_REQUEST_METHOD)
  return request
}

function assign<K extends 'tags' | 'user' | 'request'>(event: O11YEvent, field: K, value: O11YEvent[K]): void {
  if (value === undefined)
    delete event[field]
  else
    event[field] = value
}

function fits(event: O11YEvent): boolean {
  return byteLength(JSON.stringify(event)) <= MAX_EVENT_BYTES
}
