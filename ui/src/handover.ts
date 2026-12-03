import type { KeyItem } from './api'

// The key lives only in memory, so a reload never shows it again: history
// state would survive the reload.
let pending: KeyItem | undefined

export function handOverKey(key: KeyItem): void {
  pending = key
}

export function takeKey(): KeyItem | undefined {
  const key = pending
  pending = undefined
  return key
}
