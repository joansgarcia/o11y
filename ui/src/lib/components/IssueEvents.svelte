<script lang='ts'>
  import type { APIError, EventItem } from '../api'
  import { onMount } from 'svelte'
  import { Alert, Button, Pagination } from '#lib/components/ui/index.ts'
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
  <Alert>
    {errorMessage(error.code)}
    {#snippet action()}
      <Button onclick={() => show('latest')}>{t('event.latest')}</Button>
    {/snippet}
  </Alert>
{:else if event}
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
    <Time value={event.received_at} />
  </Pagination>
  <section>
    <h2>{t('event.exception')}</h2>
    {#each event.payload.exceptions as exception, index (exception)}
      <EventException {exception} isCause={index > 0} />
    {/each}
  </section>
  <EventBreadcrumbs breadcrumbs={event.payload.breadcrumbs ?? []} since={event.payload.timestamp} />
  <EventContext payload={event.payload} />
  <EventGrouping version={event.grouping_version} components={event.group_components ?? []} />
{:else}
  <p>{t('app.loading')}</p>
{/if}
