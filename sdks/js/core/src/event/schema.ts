import * as v from 'valibot'

const MAX_EVENTS = 100
const MAX_EXCEPTIONS = 5
const MAX_FRAMES = 100
const MAX_EXCEPTION_MESSAGE_LENGTH = 8192
const MAX_TAGS = 50
const MAX_TAG_VALUE_LENGTH = 200
const MAX_USER_ID_LENGTH = 200
const MAX_EXTRA_SIZE = 16 << 10
const MAX_BREADCRUMBS = 100
const MAX_BREADCRUMB_MESSAGE_LENGTH = 1024
const MAX_GROUP_KEY_PARTS = 10
const MAX_GROUP_KEY_PART_LENGTH = 200

const encoder = new TextEncoder()

const NotArray = v.custom<unknown>(
  (value) => !Array.isArray(value),
  'Invalid type: Expected Object but received Array',
)

const RequiredString = v.pipe(v.string(), v.nonEmpty())

const LineNumber = v.pipe(v.number(), v.integer(), v.minValue(0))

const JsonObject = recordOf(v.unknown())

const TimestampSchema = v.pipe(
  v.string(),
  v.regex(
    /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3,9}(?:Z|\+00:00)$/,
    'Invalid timestamp: Expected UTC with milliseconds',
  ),
  v.check(
    isExistingDate,
    'Invalid timestamp: Expected an existing date and time',
  ),
)

const FrameSchema = objectOf({
  function: v.exactOptional(v.string()),
  filename: v.exactOptional(v.string()),
  lineno: v.exactOptional(LineNumber),
  colno: v.exactOptional(LineNumber),
  in_app: v.exactOptional(v.boolean()),
})

const ExceptionSchema = objectOf({
  type: RequiredString,
  message: v.exactOptional(
    v.pipe(v.string(), maxCodePoints(MAX_EXCEPTION_MESSAGE_LENGTH)),
  ),
  frames: v.exactOptional(
    v.pipe(v.array(FrameSchema), v.maxLength(MAX_FRAMES)),
  ),
  raw_stack: v.exactOptional(v.string()),
})

const ContextSchema = recordOf(v.string())

const BreadcrumbSchema = objectOf({
  timestamp: TimestampSchema,
  type: RequiredString,
  message: v.exactOptional(
    v.pipe(v.string(), maxCodePoints(MAX_BREADCRUMB_MESSAGE_LENGTH)),
  ),
  data: v.exactOptional(JsonObject),
})

const GroupKeyPart = v.pipe(
  RequiredString,
  maxCodePoints(MAX_GROUP_KEY_PART_LENGTH),
)

const RequestSchema = objectOf({
  url: v.exactOptional(v.string()),
  method: v.exactOptional(v.string()),
})

const EventSchema = objectOf({
  event_id: v.pipe(v.string(), v.uuid()),
  timestamp: TimestampSchema,
  platform: RequiredString,
  sdk: objectOf({
    name: RequiredString,
    version: RequiredString,
  }),
  level: v.exactOptional(v.picklist(['fatal', 'error', 'warning'])),
  handled: v.exactOptional(v.boolean()),
  mechanism: v.exactOptional(
    v.picklist([
      'onerror',
      'unhandledrejection',
      'uncaughtException',
      'manual',
    ]),
  ),
  exceptions: v.pipe(
    v.tupleWithRest([ExceptionSchema], ExceptionSchema),
    v.maxLength(MAX_EXCEPTIONS),
  ),
  environment: v.exactOptional(v.string()),
  release: v.exactOptional(v.string()),
  tags: v.exactOptional(
    v.pipe(
      recordOf(v.pipe(v.string(), maxCodePoints(MAX_TAG_VALUE_LENGTH))),
      v.maxEntries(MAX_TAGS),
    ),
  ),
  contexts: v.exactOptional(
    objectOf({
      runtime: v.exactOptional(ContextSchema),
      os: v.exactOptional(ContextSchema),
      browser: v.exactOptional(ContextSchema),
    }),
  ),
  request: v.exactOptional(RequestSchema),
  user: v.exactOptional(
    objectOf({
      id: v.pipe(RequiredString, maxCodePoints(MAX_USER_ID_LENGTH)),
    }),
  ),
  extra: v.exactOptional(
    v.pipe(
      JsonObject,
      v.check(
        (extra) =>
          encoder.encode(JSON.stringify(extra)).length <= MAX_EXTRA_SIZE,
        `Invalid size: Expected <=${MAX_EXTRA_SIZE} bytes serialized`,
      ),
    ),
  ),
  breadcrumbs: v.exactOptional(
    v.pipe(v.array(BreadcrumbSchema), v.maxLength(MAX_BREADCRUMBS)),
  ),
  group_key: v.exactOptional(
    v.pipe(
      v.tupleWithRest([GroupKeyPart], GroupKeyPart),
      v.maxLength(MAX_GROUP_KEY_PARTS),
    ),
  ),
})

const BatchSchema = objectOf({
  events: v.pipe(v.array(EventSchema), v.nonEmpty(), v.maxLength(MAX_EVENTS)),
})

export type Frame = v.InferOutput<typeof FrameSchema>
export type Context = v.InferOutput<typeof ContextSchema>
export type Breadcrumb = v.InferOutput<typeof BreadcrumbSchema>
export type EventRequest = v.InferOutput<typeof RequestSchema>
export type O11YEvent = v.InferOutput<typeof EventSchema>

export function batchIssues(body: unknown): string[] {
  const result = v.safeParse(BatchSchema, body)
  if (result.success) return []
  return result.issues.map((issue) =>
    `${v.getDotPath(issue) ?? ''} ${issue.message}`.trim(),
  )
}

function objectOf<const TEntries extends v.ObjectEntries>(entries: TEntries) {
  return v.pipe(NotArray, v.object(entries))
}

function recordOf<const TValue extends v.GenericSchema>(value: TValue) {
  return v.pipe(NotArray, v.record(v.string(), value))
}

function maxCodePoints(max: number) {
  return v.check<string, string>(
    (value) => [...value].length <= max,
    `Invalid length: Expected <=${max} code points`,
  )
}

function isExistingDate(timestamp: string): boolean {
  const time = Date.parse(timestamp)
  return (
    !Number.isNaN(time) &&
    new Date(time).toISOString().startsWith(timestamp.slice(0, 10))
  )
}
