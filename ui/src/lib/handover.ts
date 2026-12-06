import type { KeyItem } from '../api'

// The key lives only in memory, so a reload never shows it again: history
// state would survive the reload.
let pending: KeyItem | undefined
let signIn: SignIn | undefined

export interface SignIn {
  email: string
  password: string
}

export function handOverKey(key: KeyItem): void {
  pending = key
}

export function takeKey(): KeyItem | undefined {
  const key = pending
  pending = undefined
  return key
}

// handOverSignIn passes a sign-in with a temporary password to the page
// that changes it, so the Admin does not type it again.
export function handOverSignIn(attempt: SignIn): void {
  signIn = attempt
}

export function takeSignIn(): SignIn | undefined {
  const attempt = signIn
  signIn = undefined
  return attempt
}
