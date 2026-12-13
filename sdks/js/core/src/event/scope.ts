import type { ContextName, RequestInput, User } from './context.ts'
import type { Breadcrumb, Context, EventRequest } from './schema.ts'
import { isRecord } from '../utils/json.ts'
import { isContextName, toContext, toRequest } from './context.ts'

export class Scope {
  user: User | undefined
  request: EventRequest | undefined
  tags: Record<string, unknown> = {}
  extra: Record<string, unknown> = {}
  contexts: Partial<Record<ContextName, Context>> = {}
  breadcrumbs: Breadcrumb[] = []

  setUser(user: User | null): void {
    this.user = user ?? undefined
  }

  setRequest(request: RequestInput | null): void {
    // Cleared first: reading the new one can throw, and the previous one must
    // not stay in its place.
    this.request = undefined
    this.request = toRequest(request)
  }

  setTag(key: string, value: string): void {
    this.tags[key] = value
  }

  setTags(tags: Record<string, string>): void {
    if (isRecord(tags))
      Object.assign(this.tags, tags)
  }

  setExtra(key: string, value: unknown): void {
    this.extra[key] = value
  }

  setContext(name: ContextName, context: Context | null): void {
    if (!isContextName(name))
      return
    if (context === null) {
      delete this.contexts[name]
      return
    }
    const valid = toContext(context)
    if (valid)
      this.contexts[name] = valid
  }

  addBreadcrumb(breadcrumb: Breadcrumb, max: number): void {
    if (max === 0)
      return
    this.breadcrumbs.push(breadcrumb)
    if (this.breadcrumbs.length > max)
      this.breadcrumbs.shift()
  }

  clone(): Scope {
    const copy = new Scope()
    copy.user = this.user
    copy.request = this.request
    copy.tags = { ...this.tags }
    copy.extra = { ...this.extra }
    copy.contexts = { ...this.contexts }
    copy.breadcrumbs = [...this.breadcrumbs]
    return copy
  }
}
