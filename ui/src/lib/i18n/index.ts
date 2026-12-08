import en from './en.json'
import es from './es.json'

const storageKey = 'o11y.locale'

export type Locale = 'en' | 'es'

type Catalog = typeof en

// Paths is the path of every message of a catalog, its keys joined by dots.
type Paths<T> = {
  [K in keyof T & string]: T[K] extends string ? K : `${K}.${Paths<T[K]>}`
}[keyof T & string]

export type Key = Paths<Catalog>

export type PluralKey<K = Key> = K extends `${infer Base}_other` ? Base : never

type Params = Record<string, string | number>

type Dictionary = Record<string, string>

export interface Translator {
  t: (key: Key, params?: Params) => string
  // tp picks the plural form of key for count by the rules of the locale, so
  // "issues.count" reads "issues.count_one" or "issues.count_other".
  tp: (key: PluralKey, count: number) => string
  // errorMessage translates the code of an API error, or names the code in
  // errors.unknown when the catalog does not have it.
  errorMessage: (code: string) => string
  fieldErrorMessage: (code: string) => string
}

export const locales: Record<Locale, string> = { en: 'English', es: 'Español' }

// Assigning es to Catalog makes the type check fail on a key en.json has and
// es.json lacks; the parity test catches the rest.
const spanish: Catalog = es

// A message missing from es falls back to its en version.
const dictionaries: Record<Locale, Dictionary> = {
  en: flatten(en),
  es: {
    ...flatten(en),
    ...flatten(spanish),
  },
}

// createTranslator translates into the locale readLocale answers at each
// call. The module knows no UI framework: whoever holds the locale decides
// how the markup follows it.
export function createTranslator(readLocale: () => Locale): Translator {
  const lookup = (key: string, params: Params = {}): string | undefined =>
    dictionaries[readLocale()][key]?.replace(/\{\{\s*(\w+)\s*\}\}/g, (placeholder, name: string) => String(params[name] ?? placeholder))

  const t = (key: Key, params?: Params): string => lookup(key, params) ?? reportMissing(key)

  return {
    t,
    tp: (key, count) => {
      const locale = readLocale()
      const form = new Intl.PluralRules(locale).select(count)
      const formatted = new Intl.NumberFormat(locale).format(count)
      return lookup(`${key}_${form}`, { count: formatted }) ?? t(`${key}_other` as Key, { count: formatted })
    },
    errorMessage: code => lookup(`errors.${code}`) ?? t('errors.unknown', { code }),
    fieldErrorMessage: code => lookup(`errors.field.${code}`) ?? t('errors.unknown', { code }),
  }
}

// detectLocale picks the saved choice, else the first browser language
// o11y has (es-MX → es), else en.
export function detectLocale(): Locale {
  return readSaved() ?? readBrowser() ?? 'en'
}

export function saveLocale(locale: Locale): void {
  localStorage.setItem(storageKey, locale)
}

// flatten keeps the messages of a catalog under their paths, so
// { issues: { title } } reads "issues.title".
export function flatten(catalog: object, prefix = ''): Dictionary {
  const messages: Dictionary = {}
  for (const [name, value] of Object.entries(catalog)) {
    if (typeof value === 'string')
      messages[prefix + name] = value
    else
      Object.assign(messages, flatten(value as object, `${prefix}${name}.`))
  }
  return messages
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
