export type Theme = 'light' | 'dark'

const storageKey = 'o11y.theme'

let current = $state<Theme>('light')

export function theme(): Theme {
  return current
}

export function useDetectedTheme(): void {
  const stored = localStorage.getItem(storageKey)
  applyTheme(stored === 'light' || stored === 'dark'
    ? stored
    : systemTheme())
}

export function toggleTheme(): void {
  const next = current === 'dark'
    ? 'light'
    : 'dark'
  localStorage.setItem(storageKey, next)
  applyTheme(next)
}

function systemTheme(): Theme {
  return window.matchMedia('(prefers-color-scheme: dark)').matches
    ? 'dark'
    : 'light'
}

function applyTheme(next: Theme): void {
  current = next
  document.documentElement.dataset.theme = next
}
