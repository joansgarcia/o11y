import type { IssueItem, IssuePage, IssueSort, IssueStatus } from './api'
import type { SignalKind } from './realtime'
import { createSignal, createStore, reconcile } from 'solid-js'
import { request } from './api'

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

interface Signal {
  kind: SignalKind
  issue: IssueItem
}

// The list is a store written by plain async loads and by Signals, never by a
// createMemo(async): see ADR 0003.
export function createIssueList(fail: (err: unknown) => void, clearError: () => void) {
  const [view, setView] = createSignal<View>(initialView)
  const [list, setList] = createStore<{ issues: IssueItem[] }>({ issues: [] })
  const [counts, setCounts] = createSignal<IssuePage['counts']>()
  const [flashes, setFlashes] = createStore<Record<string, number>>({})
  // current is the view of the latest load, which view() shows only after a
  // flush.
  let current = initialView
  // latest drops the response of a load that a newer one replaced.
  let latest = 0
  // held keeps the Signals that arrive during a load, whose answer may be
  // older than them. It is undefined while nothing loads.
  let held: Signal[] | undefined
  // outdated is set while the rows may be of another view, after a failed
  // load.
  let outdated = false

  // apply writes a Signal into the list and tells whether the counts of the
  // tabs may have changed with it, which only a load can tell.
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
      if (shown)
        Object.assign(shown, issue)
      else
        draft.issues.unshift(issue)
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
        // The list applies them all before one load, if any asks for it.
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
    // counts is undefined until the first load.
    counts,
    countFlashes: (id: string) => flashes[id] ?? 0,
    load,
    show: (change: Partial<View>) => {
      current = {
        ...current,
        ...change,
      }
      setView(current)
      // A row mounted again must not flash for a Signal of another view.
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
