import type { KeyItem } from './api'

let keyInMemory: KeyItem | undefined
let signInInMemory: SignIn | undefined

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

export function handOverSignIn(attempt: SignIn): void {
  signInInMemory = attempt
}

export function takeSignIn(): SignIn | undefined {
  const attempt = signInInMemory
  signInInMemory = undefined
  return attempt
}
