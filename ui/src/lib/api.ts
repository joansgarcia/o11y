export type IssueStatus = 'open' | 'resolved' | 'ignored'

export type IssueSort = 'last_seen' | 'first_seen' | 'events' | 'users'

export interface IssueItem {
  id: string
  project_id: string
  status: IssueStatus
  title: string
  culprit: string
  level: 'fatal' | 'error' | 'warning'
  event_count: number
  user_count: number
  first_seen: string
  last_seen: string
  status_changed_at: string
  regressed_at: string | null
}

export interface Frame {
  function?: string
  filename?: string
  // lineno and colno count from 1; absent means unknown.
  lineno?: number
  colno?: number
  in_app?: boolean
}

export interface ExceptionItem {
  type: string
  message?: string
  frames: Frame[] | null
  raw_stack?: string
}

export interface Breadcrumb {
  timestamp: string
  type: string
  message?: string
  data?: Record<string, unknown>
}

export interface EventPayload {
  event_id: string
  // timestamp is by the clock of the host application, not of the server.
  timestamp: string
  // breadcrumbs go from the oldest to the newest.
  breadcrumbs?: Breadcrumb[]
  // exceptions go from the outermost one to its last cause.
  exceptions: ExceptionItem[]
  environment: string
  release?: string
  // handled is absent if the SDK did not tell.
  handled?: boolean
  mechanism?: string
  request?: { url?: string, method?: string }
  user?: { id: string }
  contexts?: Partial<Record<'runtime' | 'browser' | 'os', Record<string, string>>>
  sdk: { name: string, version: string }
  tags?: Record<string, string>
  extra?: Record<string, unknown>
}

export interface EventItem {
  id: string
  received_at: string
  grouping_version: number
  group_components: string[] | null
  // previous_id is the next older Event of the Issue, and next_id the next
  // newer one.
  previous_id: string | null
  next_id: string | null
  payload: EventPayload
}

export interface IssuePage {
  issues: IssueItem[]
  counts: Record<IssueStatus | 'all', number>
  // next_cursor is null on the last page.
  next_cursor: string | null
}

export interface ProjectItem {
  id: string
  name: string
  slug: string
  redaction_terms: string[]
  // rate_limit is the override in Events/s, or null for the default.
  rate_limit: number | null
}

export interface KeyItem {
  id: string
  label: string
  // key comes only in the response that creates the key.
  key?: string
  last_digits: string
  created_at: string
  last_used_at: string | null
}

export interface AdminItem {
  id: string
  email: string
  name: string
  created_at: string
  temporary_password: boolean
}

export interface FieldError {
  field: string
  code: string
}

export class APIError extends Error {
  constructor(readonly status: number, readonly code: string, readonly details: FieldError[] = []) {
    super(code)
  }
}

export function isRegressed(issue: IssueItem): boolean {
  // A later change of status by hand moves status_changed_at.
  return issue.status === 'open' && issue.regressed_at === issue.status_changed_at
}

export async function request<T = undefined>(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, {
      method,
      credentials: 'same-origin',
      signal: signal ?? null,
      ...(body === undefined
        ? {}
        : {
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(body),
          }),
    })
  }
  catch {
    throw new APIError(0, 'network')
  }

  const content = await readJSON(response)
  if (!response.ok)
    throw toAPIError(response.status, content)
  return content as T
}

function toAPIError(status: number, content: unknown): APIError {
  const error = (content as { error?: unknown } | undefined)?.error
  if (typeof error === 'string')
    return new APIError(status, error)
  if (error && typeof error === 'object' && 'code' in error && typeof error.code === 'string') {
    const details = 'details' in error && Array.isArray(error.details)
      ? error.details as FieldError[]
      : []
    return new APIError(status, error.code, details)
  }
  return new APIError(status, `http_${status}`)
}

async function readJSON(response: Response): Promise<unknown> {
  const text = await response.text()
  if (!text)
    return undefined
  try {
    return JSON.parse(text)
  }
  catch {
    return undefined
  }
}
