import type { Breadcrumb } from '../api'
import { For, Show } from 'solid-js'
import { t } from '../i18n'
import { formatOffset } from '../lib/format'
import { Time } from './Time'

const timeFormat: Intl.DateTimeFormatOptions = {
  hour: '2-digit',
  minute: '2-digit',
  second: '2-digit',
  fractionalSecondDigits: 3,
}

export function EventBreadcrumbs(props: { breadcrumbs: Breadcrumb[], since: string }) {
  return (
    <Show when={props.breadcrumbs.length}>
      <section>
        <h2 id="breadcrumbs">{t('event.breadcrumbs')}</h2>
        <table aria-labelledby="breadcrumbs">
          <thead>
            <tr>
              <th>{t('event.time')}</th>
              <th>{t('event.offset')}</th>
              <th>{t('event.type')}</th>
              <th>{t('event.message')}</th>
              <th>{t('event.data')}</th>
            </tr>
          </thead>
          <tbody>
            <For each={props.breadcrumbs.toReversed()}>
              {breadcrumb => (
                <tr>
                  <td><Time value={breadcrumb.timestamp} format={timeFormat} /></td>
                  <td>{formatOffset(breadcrumb.timestamp, props.since)}</td>
                  <td>{breadcrumb.type}</td>
                  <td>{breadcrumb.message}</td>
                  <td><code>{breadcrumb.data && JSON.stringify(breadcrumb.data)}</code></td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </section>
    </Show>
  )
}
