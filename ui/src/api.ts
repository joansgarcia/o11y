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
  // regressed_at is the time of the last Regression, or null if none.
  regressed_at: string | null
}

export interface IssuePage {
  issues: IssueItem[]
  counts: Record<IssueStatus | 'all', number>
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

export async function request<T = undefined>(method: string, path: string, body?: unknown): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, {
      method,
      credentials: 'same-origin',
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
