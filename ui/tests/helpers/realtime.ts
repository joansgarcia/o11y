import { flushSync } from 'svelte'
import { vi } from 'vitest'

export class FakeEventSource extends EventTarget {
  static readonly CONNECTING = 0
  static readonly OPEN = 1
  static readonly CLOSED = 2
  static opened: FakeEventSource[] = []

  readyState = FakeEventSource.CONNECTING

  constructor(readonly url: string) {
    super()
    FakeEventSource.opened.push(this)
  }

  close() {
    this.readyState = FakeEventSource.CLOSED
  }

  send(kind: string, data: unknown = {}) {
    this.readyState = FakeEventSource.OPEN
    this.dispatchEvent(new MessageEvent(kind, {
      data: JSON.stringify(data),
    }))
    flushSync()
  }

  // The browser retries by itself.
  drop() {
    this.readyState = FakeEventSource.CONNECTING
    this.dispatchEvent(new Event('error'))
    flushSync()
  }

  // After an error status the browser gives up.
  refuse() {
    this.readyState = FakeEventSource.CLOSED
    this.dispatchEvent(new Event('error'))
    flushSync()
  }
}

export function fakeRealtime(): void {
  FakeEventSource.opened = []
  vi.stubGlobal('EventSource', FakeEventSource)
}

export function stream(): FakeEventSource {
  const latest = FakeEventSource.opened.at(-1)
  if (!latest)
    throw new Error('no Realtime stream is open')
  return latest
}
