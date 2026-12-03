import { useNavigate } from '@solidjs/router'
import { APIError } from './api'

export function useFail(setError: (err: APIError) => void): (err: unknown) => void {
  const navigate = useNavigate()
  return (err) => {
    if (err instanceof APIError && err.status === 401) {
      navigate('/login', { replace: true })
      return
    }
    setError(err as APIError)
  }
}
