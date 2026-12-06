import type { KeyItem } from '../api'
import { createSignal, Show } from 'solid-js'
import { t } from '../i18n'
import { formatAgo, formatDate } from '../lib/format'

export interface KeyRowProps {
  key: KeyItem
  last: boolean
  busy: boolean
  onRevoke: () => Promise<void>
}

const prefix = 'trace_'
export function KeyRow(props: KeyRowProps) {
  const [confirming, setConfirming] = createSignal(false)

  return (
    <tr>
      <td>{props.key.label}</td>
      <td><code>{`${prefix}****${props.key.last_digits}`}</code></td>
      <td>{formatDate(props.key.created_at, { dateStyle: 'medium' })}</td>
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
