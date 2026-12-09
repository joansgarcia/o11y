import type { Breadcrumb } from './event.generated.ts'
import { toJsonRecord } from '../utils/json.ts'

const DEFAULT_MAX_BREADCRUMBS = 50
export const PROTOCOL_MAX_BREADCRUMBS = 100
const DEFAULT_TYPE = 'custom'
export const MAX_BREADCRUMB_MESSAGE = 1024

export interface BreadcrumbInput {
  type?: string
  message?: string
  data?: Record<string, unknown>
}

export function toMaxBreadcrumbs(option: unknown): number {
  return typeof option === 'number' && Number.isInteger(option) && option >= 0
    ? Math.min(option, PROTOCOL_MAX_BREADCRUMBS)
    : DEFAULT_MAX_BREADCRUMBS
}

// The message keeps its full length here: trimming it before Redaction could
// cut a secret into a shape the patterns no longer match.
export function toBreadcrumb(input: BreadcrumbInput): Breadcrumb {
  const breadcrumb: Breadcrumb = {
    timestamp: new Date().toISOString(),
    type: typeof input?.type === 'string' && input.type !== ''
      ? input.type
      : DEFAULT_TYPE,
  }
  if (typeof input?.message === 'string')
    breadcrumb.message = input.message

  const data = toJsonRecord(input?.data)
  if (data)
    breadcrumb.data = data
  return breadcrumb
}
