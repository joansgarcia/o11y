import { goto } from '$app/navigation'
import { resolve } from '$app/paths'
import { APIError } from './api'

export function isSignedOut(err: unknown): boolean {
  return err instanceof APIError && err.status === 401
}

export function leave(): Promise<void> {
  return goto(resolve('/(auth)/login'), { replace: true })
}

export function failWith(
  setError: (err: APIError) => void,
): (err: unknown) => void {
  return (err) => {
    if (isSignedOut(err)) {
      leave()
      return
    }
    setError(err as APIError)
  }
}
