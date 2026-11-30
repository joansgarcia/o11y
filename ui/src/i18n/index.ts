import * as i18n from '@solid-primitives/i18n'
import { createSignal } from 'solid-js'
import en from './en.json'
import es from './es.json'

export type Locale = 'en' | 'es'

type Catalog = typeof en
type Dictionary = i18n.Flatten<Catalog>

// Key is a message of the catalog; flatten also keeps every nested object
// under its own key.
export type Key = { [K in keyof Dictionary]: Dictionary[K] extends string ? K : never }[keyof Dictionary]

type PluralKey<K = Key> = K extends `${infer Base}_other` ? Base : never

export const locales: Record<Locale, string> = { en: 'English', es: 'Español' }

const storageKey = 'trace.locale'

// Assigning es to Catalog makes tsc fail on a key en.json has and es.json
// lacks; the parity test catches the rest.
const spanish: Catalog = es

// A message missing from es falls back to its en version.
const dictionaries: Record<Locale, Dictionary> = {
  en: i18n.flatten(en),
  es: {
    ...i18n.flatten(en),
    ...i18n.flatten(spanish),
  },
}

const [locale, setCurrent] = createSignal<Locale>('en')

// translate reads locale() on each call, so the JSX that calls t tracks it.
// eslint-disable-next-line solid/reactivity
const translate = i18n.translator(() => dictionaries[locale()], i18n.resolveTemplate)

export { locale }

// detectLocale picks the saved choice, else the first browser language
// Trace has (es-MX → es), else en.
export function detectLocale(): void {
  applyLocale(readSaved() ?? readBrowser() ?? 'en')
}

export function setLocale(next: Locale): void {
  localStorage.setItem(storageKey, next)
  applyLocale(next)
}

export function t(key: Key, params?: Record<string, string | number>): string {
  const message: unknown = translate(key, params)
  return typeof message === 'string'
    ? message
    : reportMissing(key)
}

// tp picks the plural form of key for count by the rules of the locale, so
// "issues.count" reads "issues.count_one" or "issues.count_other".
export function tp(key: PluralKey, count: number): string {
  const form = new Intl.PluralRules(locale()).select(count)
  const message: unknown = translate(`${key}_${form}` as Key, {
    count: new Intl.NumberFormat(locale()).format(count),
  })
  return typeof message === 'string'
    ? message
    : t(`${key}_other` as Key, { count })
}

// errorMessage translates the code of an API error, or names the code in
// errors.unknown when the catalog does not have it.
export function errorMessage(code: string): string {
  return lookup(`errors.${code}`) ?? t('errors.unknown', { code })
}

export function fieldErrorMessage(code: string): string {
  return lookup(`errors.field.${code}`) ?? t('errors.unknown', { code })
}

function lookup(key: string): string | undefined {
  const message: unknown = dictionaries[locale()][key as keyof Dictionary]
  return typeof message === 'string'
    ? t(key as Key)
    : undefined
}

// applyLocale reads next, not locale(): a signal keeps its old value until
// the write flushes.
function applyLocale(next: Locale): void {
  setCurrent(next)
  document.documentElement.lang = next
  document.title = dictionaries[next]['app.title']
}

function readSaved(): Locale | undefined {
  const saved = localStorage.getItem(storageKey)
  return isLocale(saved)
    ? saved
    : undefined
}

function readBrowser(): Locale | undefined {
  for (const language of navigator.languages) {
    const base = language.split('-')[0]?.toLowerCase()
    if (isLocale(base))
      return base
  }
  return undefined
}

function isLocale(value: unknown): value is Locale {
  return typeof value === 'string' && Object.hasOwn(locales, value)
}

// reportMissing shows the key itself in production, and warns in development so
// the gap is found before release.
function reportMissing(key: string): string {
  if (import.meta.env.DEV)
    console.warn(`missing translation: ${key}`)
  return key
}
