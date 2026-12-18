<script lang='ts'>
  import type { Snippet } from 'svelte'
  import type { APIError, EventItem } from '../api'
  import { onMount } from 'svelte'
  import Band from '#lib/components/Band.svelte'
  import { Alert, Button, Chip, EmptyState, Pagination, Tabs } from '#lib/components/ui/index.ts'
  import { request } from '../api'
  import { errorMessage, t } from '../i18n/locale.svelte'
  import { isSignedOut, leave } from '../session'
  import EventBreadcrumbs from './EventBreadcrumbs.svelte'
  import EventContext from './EventContext.svelte'
  import EventException from './EventException.svelte'
  import EventGrouping from './EventGrouping.svelte'
  import Time from './Time.svelte'

  interface Props {
    path: string
    header: Snippet
    summary: Snippet
  }

  const compactTime: Intl.DateTimeFormatOptions = {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  }

  const { path, header, summary }: Props = $props()

  let event = $state.raw<EventItem>()
  let error = $state.raw<APIError>()
  let requested = $state('latest')
  let latest = 0

  const exceptions = $derived(event?.payload.exceptions ?? [])
  const breadcrumbs = $derived(event?.payload.breadcrumbs ?? [])
  const noEvents = $derived(error?.code === 'not_found' && requested === 'latest')

  async function show(id: string) {
    const load = ++latest
    requested = id
    try {
      const answer = await request<{ event: EventItem }>('GET', `${path}/events/${id}`)
      if (load !== latest)
        return
      event = answer.event
      error = undefined
    }
    catch (err) {
      if (load !== latest)
        return
      if (isSignedOut(err)) {
        await leave()
        return
      }
      event = undefined
      error = err as APIError
    }
  }

  onMount(() => {
    show('latest')
  })
</script>

<Band tone='canvas' inner='py-6'>
  {@render header()}
</Band>
<div class='mx-auto grid max-w-page lg:grid-cols-[minmax(0,1fr)_20rem]'>
  <aside class='order-first border-b border-line bg-panel lg:order-last lg:border-b-0 lg:border-l'>
    <div class='flex flex-col gap-5 px-6 py-5 lg:sticky lg:top-14 lg:max-h-[calc(100dvh-3.5rem)] lg:overflow-y-auto'>
      {@render summary()}
      {#if event}
        <div class='flex flex-col gap-3 border-t border-line pt-5'>
          <h2 class='text-base'>{t('event.navigation')}</h2>
          <Pagination
            aria-label={t('event.navigation')}
            class='grid grid-cols-2'
            previousLabel={t('event.older')}
            nextLabel={t('event.newer')}
            hasPrevious={!!event.previous_id}
            hasNext={!!event.next_id}
            onprevious={() => show(event!.previous_id!)}
            onnext={() => show(event!.next_id!)}
          >
            <Button class='col-span-2 disabled:border-dashed disabled:bg-transparent disabled:text-ink-muted disabled:opacity-60' disabled={!event.next_id} onclick={() => show('latest')}>{t('event.latest')}</Button>
          </Pagination>
        </div>
      {/if}
    </div>
  </aside>
  <div class='min-w-0 border-line'>
    {#if error}
      <div class='px-6 py-8'>
        {#if error.code === 'not_found'}
          <EmptyState
            title={noEvents
              ? t('event.empty.events_title')
              : t('event.empty.event_not_found_title')}
            text={noEvents
              ? t('event.empty.events_text')
              : t('event.empty.event_not_found_text')}
          >
            {#snippet action()}
              {#if !noEvents}
                <Button onclick={() => show('latest')}>{t('event.latest')}</Button>
              {/if}
            {/snippet}
          </EmptyState>
        {:else}
          <Alert class='w-full'>
            {errorMessage(error.code)}
            {#snippet action()}
              <Button onclick={() => show(requested)}>{t('event.retry')}</Button>
            {/snippet}
          </Alert>
        {/if}
      </div>
    {:else if event}
      <Band tone='canvas' inner='py-3' aria-live='polite'>
        <p class='flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1'>
          <span class='font-semibold'>{t('event.viewing')}</span>
          <code class='text-ink-muted'>{event.payload.event_id.slice(0, 8)}</code>
          <Time value={event.received_at} format={compactTime} />
          {#if !event.next_id}<Chip>{t('event.latest')}</Chip>{/if}
          {#if !event.previous_id}<Chip>{t('event.oldest')}</Chip>{/if}
        </p>
      </Band>
      <Tabs.Root value='stack'>
        <Band inner='py-0'>
          <Tabs.List>
            <Tabs.Trigger value='stack'>{t('event.exception')}</Tabs.Trigger>
            <Tabs.Trigger value='breadcrumbs'>{t('event.breadcrumbs')}</Tabs.Trigger>
            <Tabs.Trigger value='context'>{t('event.context')}</Tabs.Trigger>
          </Tabs.List>
        </Band>
        {#key event.id}
          <Tabs.Content value='stack' class='reveal'>
            <section class='border-b border-line'>
              <h2 class='sr-only'>{t('event.exception')}</h2>
              {#each exceptions as exception, index (exception)}
                <EventException {exception} isCause={index > 0} />
              {:else}
                <div class='px-6 py-8'>
                  <EmptyState title={t('event.empty.exception_title')} text={t('event.empty.exception_text')} />
                </div>
              {/each}
            </section>
          </Tabs.Content>
          <Tabs.Content value='breadcrumbs' class='reveal'>
            <Band tone='canvas'>
              <EventBreadcrumbs {breadcrumbs} since={event.payload.timestamp} />
            </Band>
          </Tabs.Content>
          <Tabs.Content value='context' class='reveal'>
            <Band tone='canvas' inner='flex-col items-stretch justify-start'>
              <EventContext payload={event.payload} />
              <EventGrouping version={event.grouping_version} components={event.group_components ?? []} />
            </Band>
          </Tabs.Content>
        {/key}
      </Tabs.Root>
    {:else}
      <Band tone='canvas'><p>{t('app.loading')}</p></Band>
    {/if}
  </div>
</div>
