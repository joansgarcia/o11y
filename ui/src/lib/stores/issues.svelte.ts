import type { IssueItem, IssuePage, IssueSort, IssueStatus } from '../api'
import type { SignalKind } from '../realtime'
import { SvelteMap } from 'svelte/reactivity'
import { request } from '../api'

const initialView = {
  tab: 'open',
  project: '',
  sort: 'last_seen',
  search: '',
} satisfies View
const ranks = {
  last_seen: (issue) => Date.parse(issue.last_seen),
  first_seen: (issue) => Date.parse(issue.first_seen),
  events: (issue) => issue.event_count,
  users: (issue) => issue.user_count,
} satisfies Record<IssueSort, (issue: IssueItem) => number>

export type Tab = IssueStatus | 'all'

export interface View {
  tab: Tab
  project: string
  sort: IssueSort
  search: string
}

export const pageSize = 50

export interface IssuesStore {
  readonly view: View
  readonly issues: IssueItem[]
  readonly counts: IssuePage['counts'] | undefined
  readonly page: number
  readonly hasPrevious: boolean
  readonly hasNext: boolean
  readonly loading: boolean
  countFlashes: (id: string) => number
  load: () => Promise<void>
  previous: () => void
  next: () => void
  show: (change: Partial<View>) => void
  receive: (kind: SignalKind, issue: IssueItem) => void
}

interface Position {
  cursors: (string | null)[]
  index: number
}

interface Signal {
  kind: SignalKind
  issue: IssueItem
}

export function createIssuesStore(
  fail: (err: unknown) => void,
  clearError: () => void,
  initial: Partial<View> = {},
): IssuesStore {
  let view = $state.raw<View>({ ...initialView, ...initial })
  let issues = $state.raw<IssueItem[]>([])
  let counts = $state.raw<IssuePage['counts']>()
  let nextCursor = $state.raw<string | null>(null)
  let cursors = $state.raw<(string | null)[]>([null])
  let index = $state.raw(0)
  const flashes = new SvelteMap<string, number>()

  let latest = 0
  let held = $state.raw<Signal[]>()
  let controller: AbortController | undefined
  let outdated = false

  const compare = (a: IssueItem, b: IssueItem): number => {
    const rank = ranks[view.sort]
    return (
      rank(b) - rank(a) || Date.parse(b.last_seen) - Date.parse(a.last_seen)
    )
  }

  const apply = ({ kind, issue }: Signal): boolean => {
    if (view.project && issue.project_id !== view.project) return false
    if (!fold(issue.title).includes(fold(view.search))) return false
    const matches = view.tab === 'all' || issue.status === view.tab
    const shown = issues.find((i) => i.id === issue.id)
    if (shown && isOlder(issue, shown)) return false
    const last = issues.at(-1)
    if (!shown && index > 0) return false
    if (!shown && matches && nextCursor && last && compare(issue, last) > 0)
      return kind !== 'issue.updated'
    const moved = matches !== (shown !== undefined)
    if (matches) {
      issues = put(issues, shown, issue).sort(compare)
      flashes.set(issue.id, (flashes.get(issue.id) ?? 0) + 1)
    } else if (shown) {
      issues = issues.filter((i) => i !== shown)
    }
    return moved || kind !== 'issue.updated'
  }

  const fetchPage = (
    cursor: string | null,
    signal: AbortSignal,
  ): Promise<IssuePage> => {
    const query = [`status=${view.tab}`, `sort=${view.sort}`]
    if (view.project) query.push(`project=${encodeURIComponent(view.project)}`)
    if (view.search) query.push(`q=${encodeURIComponent(view.search)}`)
    if (cursor) query.push(`cursor=${encodeURIComponent(cursor)}`)
    return request<IssuePage>(
      'GET',
      `/api/issues?${query.join('&')}`,
      undefined,
      signal,
    )
  }

  const load = async (at: Position = { cursors, index }): Promise<void> => {
    const id = ++latest
    controller?.abort()
    controller = new AbortController()
    const { signal } = controller
    held = []

    try {
      const page = await fetchPage(at.cursors[at.index] ?? null, signal)
      if (id !== latest) return
      issues = page.issues
      cursors = at.cursors
      index = at.index
      nextCursor = page.next_cursor
      counts = page.counts
      clearError()
      const missed = held ?? []
      held = undefined
      outdated = false
      if (missed.map(apply).includes(true)) load()
    } catch (err) {
      if (id !== latest) return
      held = undefined
      outdated = true
      fail(err)
    }
  }

  return {
    get view(): View {
      return view
    },
    get issues(): IssueItem[] {
      return issues
    },
    get counts(): IssuePage['counts'] | undefined {
      return counts
    },
    get page(): number {
      return index + 1
    },
    get hasPrevious(): boolean {
      return index > 0
    },
    get hasNext(): boolean {
      return Boolean(nextCursor)
    },
    get loading(): boolean {
      return held !== undefined
    },
    countFlashes: (id: string): number => flashes.get(id) ?? 0,
    load: () => load(),
    previous: (): void => {
      if (held || index === 0) return
      load({ cursors, index: index - 1 })
    },
    next: (): void => {
      if (held || !nextCursor) return
      load({
        cursors: [...cursors.slice(0, index + 1), nextCursor],
        index: index + 1,
      })
    },
    show: (change: Partial<View>): void => {
      view = {
        ...view,
        ...change,
      }
      flashes.clear()
      cursors = [null]
      index = 0
      nextCursor = null
      load()
    },
    receive: (kind: SignalKind, issue: IssueItem): void => {
      if (held) held.push({ kind, issue })
      else if (outdated || apply({ kind, issue })) load()
    },
  }
}

function fold(text: string): string {
  return Array.from(text, (char) => char.toLowerCase()).join('')
}

function put(
  issues: IssueItem[],
  shown: IssueItem | undefined,
  issue: IssueItem,
): IssueItem[] {
  if (!shown) return [issue, ...issues]
  return issues.with(issues.indexOf(shown), issue)
}

function isOlder(issue: IssueItem, than: IssueItem): boolean {
  return (
    issue.event_count < than.event_count ||
    Date.parse(issue.status_changed_at) < Date.parse(than.status_changed_at)
  )
}
