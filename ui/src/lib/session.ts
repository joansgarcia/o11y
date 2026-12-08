import { goto } from '$app/navigation'
import { resolve } from '$app/paths'
import { APIError } from './api'

// isSignedOut reports whether err says the session is gone.
export function isSignedOut(err: unknown): boolean {
  return err instanceof APIError && err.status === 401
}

export function leave(): Promise<void> {
  return goto(resolve('/(auth)/login'), { replace: true })
}

// failWith returns the handler of a failed request: it sends an Admin
// without a session to the login, and passes any other error to setError.
export function failWith(setError: (err: APIError) => void): (err: unknown) => void {
  return (err) => {
    if (isSignedOut(err)) {
      leave()
      return
    }
    setError(err as APIError)
  }
}
