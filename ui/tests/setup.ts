import { afterEach, beforeEach, vi } from 'vitest'
import { fakeRealtime } from './helpers/realtime'

vi.mock('$app/navigation', () => ({
  goto: vi.fn(async () => {}),
}))
vi.mock('$app/state', () => ({
  page: {
    url: new URL('http://localhost/'),
    params: {},
  },
}))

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
