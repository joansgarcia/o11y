<script lang='ts'>
  import type { APIError, EventItem } from '../api'
  import { onMount } from 'svelte'
  import Band from '#lib/components/Band.svelte'
  import { Alert, Button, Pagination, Tabs } from '#lib/components/ui/index.ts'
  import { request } from '../api'
  import { errorMessage, t } from '../i18n/locale.svelte'
  import { isSignedOut, leave } from '../session'
  import EventBreadcrumbs from './EventBreadcrumbs.svelte'
  import EventContext from './EventContext.svelte'
  import EventException from './EventException.svelte'
  import EventGrouping from './EventGrouping.svelte'
  import Time from './Time.svelte'

  const { path }: { path: string } = $props()

  let event = $state.raw<EventItem>()
  let error = $state.raw<APIError>()
  let latest = 0

  async function show(id: string) {
    const load = ++latest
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

{#if error}
  <Band>
    <Alert class='w-full'>
      {errorMessage(error.code)}
      {#snippet action()}
        <Button onclick={() => show('latest')}>{t('event.latest')}</Button>
      {/snippet}
    </Alert>
  </Band>
{:else if event}
  <Tabs.Root value='stack'>
    <Band inner='py-0'>
      <Tabs.List>
        <Tabs.Trigger value='stack'>{t('event.exception')}</Tabs.Trigger>
        <Tabs.Trigger value='breadcrumbs'>{t('event.breadcrumbs')}</Tabs.Trigger>
        <Tabs.Trigger value='context'>{t('event.context')}</Tabs.Trigger>
      </Tabs.List>
    </Band>
    <Tabs.Content value='stack'>
      <section class='border-b border-line'>
        <h2 class='sr-only'>{t('event.exception')}</h2>
        {#each event.payload.exceptions as exception, index (exception)}
          <EventException {exception} isCause={index > 0} />
        {/each}
      </section>
    </Tabs.Content>
    <Tabs.Content value='breadcrumbs'>
      <Band tone='canvas'>
        <EventBreadcrumbs breadcrumbs={event.payload.breadcrumbs ?? []} since={event.payload.timestamp} />
      </Band>
    </Tabs.Content>
    <Tabs.Content value='context'>
      <Band tone='canvas' inner='flex-col items-stretch justify-start'>
        <EventContext payload={event.payload} />
        <EventGrouping version={event.grouping_version} components={event.group_components ?? []} />
      </Band>
    </Tabs.Content>
  </Tabs.Root>
  <Band tone='canvas' inner='py-4'>
    <Time value={event.received_at} />
    <Pagination
      aria-label={t('event.navigation')}
      previousLabel={t('event.older')}
      nextLabel={t('event.newer')}
      hasPrevious={!!event.previous_id}
      hasNext={!!event.next_id}
      onprevious={() => show(event!.previous_id!)}
      onnext={() => show(event!.next_id!)}
    >
      <Button onclick={() => show('latest')}>{t('event.latest')}</Button>
    </Pagination>
  </Band>
{:else}
  <Band><p>{t('app.loading')}</p></Band>
{/if}
