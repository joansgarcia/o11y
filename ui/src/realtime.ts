import type { IssueItem } from './api'
import { APIError, request } from './api'

// retryDelay is how long to wait to open the stream again once the browser
// gives up, in ms: the retry of the server.
const retryDelay = 3000
const issueKinds = ['issue.created', 'issue.updated', 'issue.regressed'] as const

export type SignalKind = typeof issueKinds[number]

export interface Listener {
  receive: (kind: SignalKind, issue: IssueItem) => void
  // reload asks to load again what is shown: some changes may have been missed.
  reload: () => void
  setLive: (live: boolean) => void
  leave: () => void
}

const listeners = new Set<Listener>()
let source: EventSource | undefined
let retry: ReturnType<typeof setTimeout> | undefined

// The UI has one Realtime stream, open while it has listeners.
export function subscribe(listener: Listener): () => void {
  if (listeners.size === 0) {
    window.addEventListener('pagehide', pause)
    window.addEventListener('pageshow', resume)
    open()
  }
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
    if (listeners.size > 0)
      return
    window.removeEventListener('pagehide', pause)
    window.removeEventListener('pageshow', resume)
    close()
  }
}

function open(): void {
  const opened = new EventSource('/api/realtime')
  source = opened
  source.addEventListener('ready', () => {
    notify(l => l.setLive(true))
  })
  for (const kind of ['ready', 'resync']) {
    source.addEventListener(kind, () => {
      notify(l => l.reload())
    })
  }
  source.addEventListener('error', () => {
    notify(l => l.setLive(false))
    // The browser retries a lost connection by itself, but gives up on an
    // error status, which it does not tell.
    if (opened.readyState === EventSource.CLOSED)
      recover(opened)
  })
  for (const kind of issueKinds) {
    source.addEventListener(kind, (event) => {
      const issue = JSON.parse((event as MessageEvent<string>).data) as IssueItem
      notify(l => l.receive(kind, issue))
    })
  }
}

function notify(call: (listener: Listener) => void): void {
  for (const listener of listeners)
    call(listener)
}

function close(): void {
  clearTimeout(retry)
  source?.close()
  source = undefined
}

async function recover(refused: EventSource): Promise<void> {
  let signedOut = false
  try {
    await request('GET', '/api/session')
  }
  catch (err) {
    signedOut = err instanceof APIError && err.status === 401
  }
  if (source !== refused)
    return
  if (signedOut) {
    notify(l => l.leave())
    return
  }
  retry = setTimeout(open, retryDelay)
}

// A page kept in the back/forward cache must not hold the stream: it would
// come back showing it as live, with nothing arriving.
function pause(): void {
  close()
  notify(l => l.setLive(false))
}

function resume(event: PageTransitionEvent): void {
  if (!event.persisted)
    return
  close()
  open()
  notify(l => l.reload())
}
