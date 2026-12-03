import type { KeyItem } from '../api'
import { createSignal, Show } from 'solid-js'
import { locale, t } from '../i18n'

export interface KeyRowProps {
  key: KeyItem
  last: boolean
  busy: boolean
  onRevoke: () => Promise<void>
}

const prefix = 'trace_'
const units: [Intl.RelativeTimeFormatUnit, number][] = [
  ['year', 365 * 24 * 3600],
  ['month', 30 * 24 * 3600],
  ['day', 24 * 3600],
  ['hour', 3600],
  ['minute', 60],
]

export function KeyRow(props: KeyRowProps) {
  const [confirming, setConfirming] = createSignal(false)

  return (
    <tr>
      <td>{props.key.label}</td>
      <td><code>{`${prefix}****${props.key.last_digits}`}</code></td>
      <td>{new Intl.DateTimeFormat(locale(), { dateStyle: 'medium' }).format(new Date(props.key.created_at))}</td>
      <td>
        {props.key.last_used_at
          ? formatAgo(props.key.last_used_at)
          : t('keys.never_used')}
      </td>
      <td>
        <Show
          when={confirming()}
          fallback={(
            <button type="button" disabled={props.busy} onClick={() => setConfirming(true)} aria-label={t('keys.revoke_label', { label: props.key.label })}>
              {t('keys.revoke')}
            </button>
          )}
        >
          <p class="warning">
            {props.last
              ? t('keys.revoke_last_warning')
              : t('keys.revoke_warning')}
          </p>
          <button type="button" disabled={props.busy} onClick={() => props.onRevoke()}>{t('keys.revoke_confirm')}</button>
          <button type="button" onClick={() => setConfirming(false)}>{t('keys.cancel')}</button>
        </Show>
      </td>
    </tr>
  )
}

function formatAgo(time: string): string {
  const seconds = Math.round((new Date(time).getTime() - Date.now()) / 1000)
  const format = new Intl.RelativeTimeFormat(locale(), { numeric: 'auto' })
  for (const [unit, size] of units) {
    if (Math.abs(seconds) >= size)
      return format.format(Math.trunc(seconds / size), unit)
  }
  return format.format(0, 'minute')
}
