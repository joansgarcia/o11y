import type { Locale } from './index'
import { createTranslator, detectLocale, saveLocale } from './index'

let current = $state<Locale>('en')

export const { t, tp, errorMessage, fieldErrorMessage } = createTranslator(
  () => current,
)

// locale is a function because a module cannot export state it reassigns.
export function locale(): Locale {
  return current
}

export function useDetectedLocale(): void {
  applyLocale(detectLocale())
}

export function setLocale(next: Locale): void {
  saveLocale(next)
  applyLocale(next)
}

function applyLocale(next: Locale): void {
  current = next
  document.documentElement.lang = next
}
