<script lang='ts'>
  import type { EventPayload } from '../api'
  import { t } from '../i18n/locale.svelte'

  type Entry = [name: string, value: string | undefined]

  const { payload }: { payload: EventPayload } = $props()

  const rows = $derived<Entry[]>([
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
  ])

  function listPairs(values: Record<string, string> | undefined): string | undefined {
    return join(Object.entries(values ?? {}).map(([name, value]) => `${name}: ${value}`), ', ')
  }

  function join(parts: (string | undefined)[], separator: string): string | undefined {
    return parts.filter(Boolean).join(separator) || undefined
  }
</script>

{#snippet definitions(entries: Entry[])}
  <dl class='grid grid-cols-[max-content_1fr] gap-x-6 gap-y-2'>
    {#each entries as [name, value] (name)}
      <dt class='font-medium text-ink-muted'>{name}</dt>
      <dd class='font-mono break-all'>{value}</dd>
    {/each}
  </dl>
{/snippet}

<section class='flex w-full flex-col gap-3'>
  <h2>{t('event.context')}</h2>
  {@render definitions(rows.filter(([, value]) => value))}
  {#if payload.tags}
    <h3 class='mt-3'>{t('event.tags')}</h3>
    {@render definitions(Object.entries(payload.tags))}
  {/if}
  {#if payload.extra}
    <h3 class='mt-3'>{t('event.extra')}</h3>
    <pre>{JSON.stringify(payload.extra, null, 2)}</pre>
  {/if}
</section>
