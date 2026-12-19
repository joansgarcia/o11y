<script lang='ts'>
  import type { Snippet } from 'svelte'
  import type { EventPayload } from '../api'
  import type { Key } from '../i18n'
  import { t } from '../i18n/locale.svelte'
  import { Chip, EmptyState } from './ui/index.ts'

  interface Entry {
    label: Key
    value: string | undefined
    bad?: boolean
  }

  interface Group {
    title: Key
    entries: Entry[]
  }

  const { payload }: { payload: EventPayload } = $props()

  const groups = $derived<Group[]>([
    {
      title: 'event.group.event',
      entries: [
        {
          label: 'event.handled',
          value: payload.handled === undefined
            ? undefined
            : t(payload.handled ? 'event.yes' : 'event.no'),
          bad: payload.handled === false,
        },
        { label: 'event.mechanism', value: payload.mechanism },
        { label: 'event.event_id', value: payload.event_id },
      ],
    },
    {
      title: 'event.group.release',
      entries: [
        { label: 'event.environment', value: payload.environment },
        { label: 'event.release', value: payload.release },
      ],
    },
    {
      title: 'event.group.request',
      entries: [
        { label: 'event.request', value: payload.request?.url },
      ],
    },
    {
      title: 'event.group.user',
      entries: [
        { label: 'event.user', value: payload.user?.id },
      ],
    },
    {
      title: 'event.group.platform',
      entries: [
        { label: 'event.runtime', value: listPairs(payload.contexts?.runtime) },
        { label: 'event.browser', value: listPairs(payload.contexts?.browser) },
        { label: 'event.os', value: listPairs(payload.contexts?.os) },
        { label: 'event.sdk', value: join([payload.sdk.name, payload.sdk.version], ' ') },
      ],
    },
  ])
  const shown = $derived(groups
    .map(group => ({ ...group, entries: group.entries.filter(entry => entry.value) }))
    .filter(group => group.entries.length))
  const missing = $derived(groups
    .flatMap(group => group.entries)
    .filter(entry => !entry.value)
    .map(entry => t(entry.label)))
  const tags = $derived(Object.entries(payload.tags ?? {}))
  const hasExtra = $derived(!!payload.extra && Object.keys(payload.extra).length > 0)
  const empty = $derived(!shown.length && !tags.length && !hasExtra)

  function listPairs(values: Record<string, string> | undefined): string | undefined {
    return join(Object.entries(values ?? {}).map(([name, value]) => `${name}: ${value}`), ', ')
  }

  function join(parts: (string | undefined)[], separator: string): string | undefined {
    return parts.filter(Boolean).join(separator) || undefined
  }
</script>

{#snippet group(title: string, body: Snippet)}
  <div class='grid gap-x-8 gap-y-2 border-t border-line py-4 first:border-t-0 first:pt-0 md:grid-cols-[10rem_1fr]'>
    <h3 class='text-ink-muted'>{title}</h3>
    {@render body()}
  </div>
{/snippet}

<section class='flex w-full flex-col'>
  <h2 class='mb-4'>{t('event.context')}</h2>
  {#if empty}
    <EmptyState title={t('event.empty.context_title')} text={t('event.empty.context_text')} />
  {:else}
    {#each shown as item (item.title)}
      {#snippet entries()}
        <dl class='grid grid-cols-[max-content_1fr] gap-x-6 gap-y-1.5'>
          {#each item.entries as entry (entry.label)}
            <dt class='font-medium text-ink-muted'>{t(entry.label)}</dt>
            <dd class={['font-mono break-all', entry.bad && 'font-semibold text-error-text']}>
              {#if entry.label === 'event.request' && payload.request?.method}
                <Chip class='mr-2 font-mono'>{payload.request.method}</Chip>
              {/if}{entry.value}
            </dd>
          {/each}
        </dl>
      {/snippet}
      {@render group(t(item.title), entries)}
    {/each}
    {#if tags.length}
      {#snippet tagList()}
        <ul class='flex flex-wrap gap-2'>
          {#each tags as [name, value] (name)}
            <li><Chip class='font-mono'><span class='text-ink-muted'>{name}</span>&nbsp;{value}</Chip></li>
          {/each}
        </ul>
      {/snippet}
      {@render group(t('event.tags'), tagList)}
    {/if}
    {#if hasExtra}
      {#snippet extra()}
        <pre>{JSON.stringify(payload.extra, null, 2)}</pre>
      {/snippet}
      {@render group(t('event.extra'), extra)}
    {/if}
    {#if missing.length}
      <p class='border-t border-line pt-4 text-ink-muted'>{t('event.not_reported', { fields: missing.join(', ') })}</p>
    {/if}
  {/if}
</section>
