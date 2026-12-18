import { cleanup } from '@testing-library/svelte'
import { afterEach, vi } from 'vitest'

vi.mock('$app/navigation', () => ({ goto: vi.fn() }))
vi.mock('$app/paths', () => ({ resolve: (path: string) => path }))

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})
