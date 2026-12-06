import type { IssueItem, IssuePage, IssueSort, IssueStatus } from '../api'
import type { SignalKind } from '../realtime'
import { createSignal, createStore, reconcile } from 'solid-js'
import { request } from '../api'

const initialView: View = { tab: 'open', project: '', sort: 'last_seen' }
// The order of the API for each sort: most first, ties by last_seen.
const ranks: Record<IssueSort, (issue: IssueItem) => number> = {
  last_seen: issue => Date.parse(issue.last_seen),
  first_seen: issue => Date.parse(issue.first_seen),
  events: issue => issue.event_count,
  users: issue => issue.user_count,
}

export type Tab = IssueStatus | 'all'

export interface View {
  tab: Tab
  project: string
  sort: IssueSort
}

export interface IssuesStore {
  view: () => View
  issues: () => IssueItem[]
  counts: () => IssuePage['counts'] | undefined
  countFlashes: (id: string) => number
  load: () => void
  show: (change: Partial<View>) => void
  receive: (kind: SignalKind, issue: IssueItem) => void
}

interface Signal {
  kind: SignalKind
  issue: IssueItem
}

interface Rows {
  issues: IssueItem[]
}

export function createIssuesStore(fail: (err: unknown) => void, clearError: () => void): IssuesStore {
  const [view, setView] = createSignal<View>(initialView)
  const [list, setList] = createStore<Rows>({ issues: [] })
  const [counts, setCounts] = createSignal<IssuePage['counts']>()
  const [flashes, setFlashes] = createStore<Record<string, number>>({})

  let current = initialView
  let latest = 0
  let held: Signal[] | undefined
  let outdated = false

  const apply = ({ kind, issue }: Signal): boolean => {
    if (current.project && issue.project_id !== current.project)
      return false
    const matches = current.tab === 'all' || issue.status === current.tab
    const rank = ranks[current.sort]
    let stale = false
    let moved = false
    setList((draft) => {
      const at = draft.issues.findIndex(i => i.id === issue.id)
      const shown = draft.issues[at]
      if (shown && isOlder(issue, shown)) {
        stale = true
        return
      }
      moved = matches !== (at >= 0)
      if (!matches) {
        if (at >= 0)
          draft.issues.splice(at, 1)
        return
      }
      if (shown) {
        Object.assign(shown, issue)
      }
      else {
        draft.issues.unshift(issue)
      }
      draft.issues.sort((a, b) => rank(b) - rank(a) || Date.parse(b.last_seen) - Date.parse(a.last_seen))
    })
    if (stale)
      return false
    if (matches) {
      setFlashes((draft) => {
        draft[issue.id] = (draft[issue.id] ?? 0) + 1
      })
    }
    return moved || kind !== 'issue.updated'
  }

  const load = () => {
    const id = ++latest
    held = []
    const query = new URLSearchParams({ status: current.tab, sort: current.sort })
    if (current.project)
      query.set('project', current.project)
    request<IssuePage>('GET', `/api/issues?${query}`)
      .then((page) => {
        if (id !== latest)
          return
        setList((draft) => {
          reconcile(page.issues, 'id')(draft.issues)
        })
        setCounts(page.counts)
        clearError()
        const missed = held!
        held = undefined
        outdated = false
        if (missed.map(apply).includes(true))
          load()
      })
      .catch((err) => {
        if (id !== latest)
          return
        held = undefined
        outdated = true
        fail(err)
      })
  }

  return {
    view,
    issues: () => list.issues,
    counts,
    countFlashes: (id: string) => flashes[id] ?? 0,
    load,
    show: (change: Partial<View>) => {
      current = {
        ...current,
        ...change,
      }
      setView(current)
      setFlashes((draft) => {
        for (const id of Object.keys(draft))
          delete draft[id]
      })
      load()
    },
    receive: (kind: SignalKind, issue: IssueItem) => {
      if (held)
        held.push({ kind, issue })
      else if (outdated || apply({ kind, issue }))
        load()
    },
  }
}

function isOlder(issue: IssueItem, than: IssueItem): boolean {
  return issue.event_count < than.event_count
    || Date.parse(issue.status_changed_at) < Date.parse(than.status_changed_at)
}
