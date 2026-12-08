<script lang='ts'>
  import type { APIError, EventItem } from '../api'
  import { onMount } from 'svelte'
  import { request } from '../api'
  import { errorMessage, t } from '../i18n/locale.svelte'
  import { isSignedOut, leave } from '../session'
  import EventBreadcrumbs from './EventBreadcrumbs.svelte'
  import EventContext from './EventContext.svelte'
  import EventException from './EventException.svelte'
  import EventGrouping from './EventGrouping.svelte'
  import Time from './Time.svelte'

  // path is the API path of the Issue.
  const { path }: { path: string } = $props()

  let event = $state.raw<EventItem>()
  let error = $state.raw<APIError>()
  // latest numbers the loads, so a slow answer never replaces a newer one.
  let latest = 0

  // show loads the Event with id, or the newest one of the Issue for
  // "latest", and keeps the Event on screen until the answer arrives.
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
  <p role='alert'>{errorMessage(error.code)}</p>
  <button type='button' onclick={() => show('latest')}>{t('event.latest')}</button>
{:else if event}
  <nav aria-label={t('event.navigation')}>
    <button type='button' disabled={!event.previous_id} onclick={() => show(event!.previous_id!)}>{t('event.older')}</button>
    <button type='button' disabled={!event.next_id} onclick={() => show(event!.next_id!)}>{t('event.newer')}</button>
    <button type='button' onclick={() => show('latest')}>{t('event.latest')}</button>
    <Time value={event.received_at} />
  </nav>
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
