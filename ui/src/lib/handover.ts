import type { KeyItem } from './api'

let keyInMemory: KeyItem | undefined

export interface SignIn {
  email: string
  password: string
}

export function handOverKey(key: KeyItem): void {
  keyInMemory = key
}

export function takeKey(): KeyItem | undefined {
  const key = keyInMemory
  keyInMemory = undefined
  return key
}
