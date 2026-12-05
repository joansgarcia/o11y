import type { EventPayload } from '../api'
import { For, Show } from 'solid-js'
import { t } from '../i18n'

export function EventContext(props: { payload: EventPayload }) {
  const rows = (): [string, string | undefined][] => {
    const { payload } = props
    return [
      [
        t('event.environment'),
        payload.environment,
      ],
      [
        t('event.release'),
        payload.release,
      ],
      [
        t('event.handled'),
        payload.handled === undefined
          ? undefined
          : t(payload.handled ? 'event.yes' : 'event.no'),
      ],
      [
        t('event.mechanism'),
        payload.mechanism,
      ],
      [
        t('event.request'),
        join([payload.request?.method, payload.request?.url], ' '),
      ],
      [
        t('event.user'),
        payload.user?.id,
      ],
      [
        t('event.runtime'),
        listPairs(payload.contexts?.runtime),
      ],
      [
        t('event.browser'),
        listPairs(payload.contexts?.browser),
      ],
      [
        t('event.os'),
        listPairs(payload.contexts?.os),
      ],
      [
        t('event.sdk'),
        join([payload.sdk.name, payload.sdk.version], ' '),
      ],
      [
        t('event.event_id'),
        payload.event_id,
      ],
    ]
  }

  return (
    <section>
      <h2>{t('event.context')}</h2>
      <Definitions entries={rows().filter(([, value]) => value)} />
      <Show when={props.payload.tags}>
        {tags => (
          <>
            <h3>{t('event.tags')}</h3>
            <Definitions entries={Object.entries(tags())} />
          </>
        )}
      </Show>
      <Show when={props.payload.extra}>
        {extra => (
          <>
            <h3>{t('event.extra')}</h3>
            <pre>{JSON.stringify(extra(), null, 2)}</pre>
          </>
        )}
      </Show>
    </section>
  )
}

function Definitions(props: { entries: [string, string | undefined][] }) {
  return (
    <dl>
      <For each={props.entries} keyed={([name]) => name}>
        {entry => (
          <>
            <dt>{entry()[0]}</dt>
            <dd>{entry()[1]}</dd>
          </>
        )}
      </For>
    </dl>
  )
}

function listPairs(values: Record<string, string> | undefined): string | undefined {
  return join(Object.entries(values ?? {}).map(([name, value]) => `${name}: ${value}`), ', ')
}

function join(parts: (string | undefined)[], separator: string): string | undefined {
  return parts.filter(Boolean).join(separator) || undefined
}
