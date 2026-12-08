const SCRIPT_ERROR = /^Script error\.?$/

export type UnhandledMechanism = 'onerror' | 'unhandledrejection'

export interface ErrorHandlersOptions {
  capture: (error: unknown, mechanism: UnhandledMechanism) => void
  ignoreScriptErrors: boolean | undefined
}

// addEventListener, never window.onerror: the application's own handlers stay in place.
export function installErrorHandlers({ capture, ignoreScriptErrors }: ErrorHandlersOptions): () => void {
  function onError(event: ErrorEvent): void {
    // A script of another origin served without CORS: the browser hides everything about its error.
    const muted = event.error == null && SCRIPT_ERROR.test(event.message)
    if (!muted || ignoreScriptErrors === false)
      capture(event.error ?? event.message, 'onerror')
  }

  function onRejection(event: PromiseRejectionEvent): void {
    capture(event.reason, 'unhandledrejection')
  }

  addEventListener('error', onError)
  addEventListener('unhandledrejection', onRejection)
  return () => {
    removeEventListener('error', onError)
    removeEventListener('unhandledrejection', onRejection)
  }
}
