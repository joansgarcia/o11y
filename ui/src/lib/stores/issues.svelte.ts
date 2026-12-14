import type { IssueItem, IssuePage, IssueSort, IssueStatus } from '../api'
import type { SignalKind } from '../realtime'
import { SvelteMap } from 'svelte/reactivity'
import { request } from '../api'

// The page size of the API, and the most it takes in one.
const pageSize = 50
const maxLimit = 500
const initialView = {
  tab: 'open',
  project: '',
  sort: 'last_seen',
  search: '',
} satisfies View
// The order of the API for each sort: most first, ties by last_seen.
const ranks = {
  last_seen: issue => Date.parse(issue.last_seen),
  first_seen: issue => Date.parse(issue.first_seen),
  events: issue => issue.event_count,
  users: issue => issue.user_count,
} satisfies Record<IssueSort, (issue: IssueItem) => number>

export type Tab = IssueStatus | 'all'

export interface View {
  tab: Tab
  project: string
  sort: IssueSort
  // search is the text the title of the Issues must contain, without case.
  search: string
}

export interface IssuesStore {
  readonly view: View
  readonly issues: IssueItem[]
  readonly counts: IssuePage['counts'] | undefined
  readonly hasMore: boolean
  readonly loading: boolean
  countFlashes: (id: string) => number
  load: () => Promise<void>
  loadMore: () => void
  show: (change: Partial<View>) => void
  receive: (kind: SignalKind, issue: IssueItem) => void
}

interface Signal {
  kind: SignalKind
  issue: IssueItem
}

export function createIssuesStore(fail: (err: unknown) => void, clearError: () => void): IssuesStore {
  let view = $state.raw<View>(initialView)
  // Every change replaces the list: the rows are keyed by the id of their
  // Issue, so each keeps its element.
  let issues = $state.raw<IssueItem[]>([])
  let counts = $state.raw<IssuePage['counts']>()
  let nextCursor = $state.raw<string | null>(null)
  const flashes = new SvelteMap<string, number>()

  let latest = 0
  // held keeps the Signals that arrive while a load is on its way.
  let held = $state.raw<Signal[]>()
  let controller: AbortController | undefined
  let outdated = false
  // extended tells that more than the first page of the view was asked for.
  let extended = false

  const compare = (a: IssueItem, b: IssueItem): number => {
    const rank = ranks[view.sort]
    return rank(b) - rank(a) || Date.parse(b.last_seen) - Date.parse(a.last_seen)
  }

  const apply = ({ kind, issue }: Signal): boolean => {
    if (view.project && issue.project_id !== view.project)
      return false
    if (!fold(issue.title).includes(fold(view.search)))
      return false
    const matches = view.tab === 'all' || issue.status === view.tab
    const shown = issues.find(i => i.id === issue.id)
    if (shown && isOlder(issue, shown))
      return false
    // An Issue below the rows loaded belongs to a page still to come.
    const last = issues.at(-1)
    if (!shown && matches && nextCursor && last && compare(issue, last) > 0)
      return kind !== 'issue.updated'
    // moved tells that the Issue entered or left the view, which changes
    // the counts.
    const moved = matches !== (shown !== undefined)
    if (matches) {
      issues = put(issues, shown, issue).sort(compare)
      flashes.set(issue.id, (flashes.get(issue.id) ?? 0) + 1)
    }
    else if (shown) {
      issues = issues.filter(i => i !== shown)
    }
    return moved || kind !== 'issue.updated'
  }

  const fetchPage = (cursor: string | null, limit: number, signal: AbortSignal): Promise<IssuePage> => {
    const query = [`status=${view.tab}`, `sort=${view.sort}`]
    if (view.project)
      query.push(`project=${encodeURIComponent(view.project)}`)
    if (view.search)
      query.push(`q=${encodeURIComponent(view.search)}`)
    if (cursor)
      query.push(`cursor=${encodeURIComponent(cursor)}`)
    if (limit > pageSize)
      query.push(`limit=${Math.min(limit, maxLimit)}`)
    return request<IssuePage>('GET', `/api/issues?${query.join('&')}`, undefined, signal)
  }

  // load asks for the view again, or for its next page if more.
  const load = async (more = false): Promise<void> => {
    const id = ++latest
    controller?.abort()
    controller = new AbortController()
    const { signal } = controller
    held = []
    // After a failure the rows may be stale, so they are all asked for again.
    const cursor = more && !outdated
      ? nextCursor
      : null
    const wanted = !cursor && extended
      ? issues.length + (more ? pageSize : 0)
      : 0
    try {
      let page = await fetchPage(cursor, wanted, signal)
      let rows = cursor
        ? append(issues, page.issues)
        : page.issues
      // More rows than one page takes are asked for in several.
      while (rows.length < wanted && page.next_cursor) {
        page = await fetchPage(page.next_cursor, wanted - rows.length, signal)
        rows = append(rows, page.issues)
      }
      if (id !== latest)
        return
      issues = rows
      nextCursor = page.next_cursor
      counts = page.counts
      clearError()
      const missed = held ?? []
      held = undefined
      outdated = false
      if (missed.map(apply).includes(true))
        load()
    }
    catch (err) {
      if (id !== latest)
        return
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
    get hasMore(): boolean {
      return Boolean(nextCursor)
    },
    get loading(): boolean {
      return held !== undefined
    },
    countFlashes: (id: string): number => flashes.get(id) ?? 0,
    load: () => load(),
    loadMore: (): void => {
      // A load on its way brings the cursor to follow.
      if (held || !nextCursor)
        return
      extended = true
      load(true)
    },
    show: (change: Partial<View>): void => {
      view = {
        ...view,
        ...change,
      }
      flashes.clear()
      extended = false
      // The cursor of the view left is of no use to this one.
      nextCursor = null
      load()
    },
    receive: (kind: SignalKind, issue: IssueItem): void => {
      if (held)
        held.push({ kind, issue })
      else if (outdated || apply({ kind, issue }))
        load()
    },
  }
}

// fold lowers each character on its own, as the server does: lowering the
// whole text would treat the last letter of a Greek word differently.
function fold(text: string): string {
  return Array.from(text, char => char.toLowerCase()).join('')
}

function put(issues: IssueItem[], shown: IssueItem | undefined, issue: IssueItem): IssueItem[] {
  if (!shown)
    return [issue, ...issues]
  return issues.with(issues.indexOf(shown), issue)
}

// An Issue that moved up since the last page came may be in both.
function append(issues: IssueItem[], page: IssueItem[]): IssueItem[] {
  const shown = new Set(issues.map(issue => issue.id))
  return [
    ...issues,
    ...page.filter(issue => !shown.has(issue.id)),
  ]
}

function isOlder(issue: IssueItem, than: IssueItem): boolean {
  return issue.event_count < than.event_count
    || Date.parse(issue.status_changed_at) < Date.parse(than.status_changed_at)
}
