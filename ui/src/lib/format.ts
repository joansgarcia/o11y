import { locale } from './i18n/locale.svelte'

const units: [Intl.RelativeTimeFormatUnit, number][] = [
  ['year', 365 * 24 * 3600],
  ['month', 30 * 24 * 3600],
  ['day', 24 * 3600],
  ['hour', 3600],
  ['minute', 60],
]

export function formatNumber(value: number): string {
  return new Intl.NumberFormat(locale()).format(value)
}

// formatDate shows time in the locale and time zone of the browser.
export function formatDate(time: string, style: Intl.DateTimeFormatOptions = { dateStyle: 'medium', timeStyle: 'short' }): string {
  return new Intl.DateTimeFormat(locale(), style).format(new Date(time))
}

export function formatAgo(time: string): string {
  const seconds = Math.round((new Date(time).getTime() - Date.now()) / 1000)
  const format = new Intl.RelativeTimeFormat(locale(), { numeric: 'auto' })
  for (const [unit, size] of units) {
    if (Math.abs(seconds) >= size)
      return format.format(Math.trunc(seconds / size), unit)
  }
  return format.format(0, 'minute')
}

export function formatOffset(time: string, since: string): string {
  const seconds = (new Date(time).getTime() - new Date(since).getTime()) / 1000
  return new Intl.NumberFormat(locale(), {
    style: 'unit',
    unit: 'second',
    signDisplay: 'exceptZero',
    maximumFractionDigits: 3,
  }).format(seconds)
}

// formatISO is the unambiguous form of time, in UTC, for a tooltip.
export function formatISO(time: string): string {
  return new Date(time).toISOString()
}
