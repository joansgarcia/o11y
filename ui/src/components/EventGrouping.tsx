import { For } from 'solid-js'
import { t } from '../i18n'

export function EventGrouping(props: { version: number, components: string[] }) {
  return (
    <section>
      <h2>{t('event.grouping')}</h2>
      <dl>
        <dt>grouping_version</dt>
        <dd>{props.version}</dd>
      </dl>
      <h3>{t('event.components')}</h3>
      <ol>
        <For each={props.components}>
          {component => <li><code>{component}</code></li>}
        </For>
      </ol>
    </section>
  )
}
