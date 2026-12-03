import { cleanup } from '@solidjs/testing-library'
import { afterEach, beforeEach, vi } from 'vitest'

// Every test starts with no saved language and an English browser, so a
// test that needs another one says so.
beforeEach(() => {
  localStorage.clear()
  vi.spyOn(navigator, 'languages', 'get').mockReturnValue(['en-US'])
})

afterEach(() => {
  cleanup()
  vi.useRealTimers()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})
