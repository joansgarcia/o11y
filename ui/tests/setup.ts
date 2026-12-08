import { afterEach, beforeEach, vi } from 'vitest'
import { fakeRealtime } from './helpers/realtime'

// The router of SvelteKit runs only inside its own app, so a test renders
// one page and checks where the page asks to go.
vi.mock('$app/navigation', () => ({
  goto: vi.fn(async () => {}),
}))
vi.mock('$app/state', () => ({
  page: {
    url: new URL('http://localhost/'),
    params: {},
  },
}))

// Every test starts with no saved language and an English browser, so a
// test that needs another one says so.
beforeEach(() => {
  fakeRealtime()
  localStorage.clear()
  vi.spyOn(navigator, 'languages', 'get').mockReturnValue(['en-US'])
})

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
  vi.clearAllMocks()
})
