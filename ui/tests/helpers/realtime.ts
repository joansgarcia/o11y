import { flush } from 'solid-js'
import { vi } from 'vitest'

// FakeEventSource replaces EventSource, the boundary of the UI with the
// Realtime stream. A test plays the server through its methods.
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
    flush()
  }

  // drop loses the connection: the browser retries by itself.
  drop() {
    this.readyState = FakeEventSource.CONNECTING
    this.dispatchEvent(new Event('error'))
    flush()
  }

  // refuse answers a connection with an error status, after which the
  // browser gives up.
  refuse() {
    this.readyState = FakeEventSource.CLOSED
    this.dispatchEvent(new Event('error'))
    flush()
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
