<script lang='ts'>
  import type { APIError, IssueSort, ProjectItem } from '#lib/api.ts'
  import type { Tab } from '#lib/stores/issues.svelte.ts'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import IssueRow from '#lib/components/IssueRow.svelte'
  import { Input } from '#lib/components/ui/input/index.ts'
  import * as Tabs from '#lib/components/ui/tabs/index.ts'
  import { formatNumber } from '#lib/format.ts'
  import { errorMessage, t, tp } from '#lib/i18n/locale.svelte.ts'
  import { subscribe } from '#lib/realtime.ts'
  import { failWith, leave } from '#lib/session.ts'
  import { createIssuesStore } from '#lib/stores/issues.svelte.ts'

  // A pause in the typing, so each key does not ask the server.
  const searchDelayMs = 250
  const tabs: Tab[] = ['open', 'resolved', 'ignored', 'all']
  const sorts: IssueSort[] = [
    'last_seen',
    'first_seen',
    'events',
    'users',
  ]

  let projects = $state.raw<ProjectItem[]>([])
  let error = $state.raw<APIError>()
  // live is undefined until the stream connects or fails.
  let live = $state<boolean>()

  const fail = failWith(err => error = err)
  const store = createIssuesStore(fail, () => error = undefined)

  function loadProjects() {
    request<{ projects: ProjectItem[] }>('GET', '/api/projects')
      .then(answer => projects = answer.projects)
      .catch(fail)
  }

  let pendingSearch: ReturnType<typeof setTimeout> | undefined

  function search(typed: string) {
    clearTimeout(pendingSearch)
    pendingSearch = setTimeout(() => {
      const text = typed.trim()
      if (text !== store.view.search)
        store.show({ search: text })
    }, searchDelayMs)
  }

  function nameProject(id: string): string {
    return projects.find(p => p.id === id)?.name ?? ''
  }

  onMount(() => {
    loadProjects()
    store.load()
    const unsubscribe = subscribe({
      receive: (kind, issue) => {
        if (!projects.some(p => p.id === issue.project_id))
          loadProjects()
        store.receive(kind, issue)
      },
      reload: () => {
        loadProjects()
        store.load()
      },
      setLive: value => live = value,
      leave,
    })
    return () => {
      clearTimeout(pendingSearch)
      unsubscribe()
    }
  })
</script>

<div class='mb-5 flex items-center gap-3'>
  <h1>{t('issues.title')}</h1>
  <p role='status' class='connection flex items-center gap-1.5 text-sm text-ink-muted'>{#if live !== undefined}<span aria-hidden='true' class={[
    'size-1.5 rounded-full',
    live ? 'bg-brand' : 'bg-warning',
  ]}></span>{/if}{live === undefined
    ? ''
    : t(live ? 'issues.live' : 'issues.reconnecting')}</p>
</div>
{#if error}
  <p role='alert' class='mb-4'>{errorMessage(error.code)}</p>
{/if}
<Tabs.Root value={store.view.tab} onValueChange={value => store.show({ tab: value as Tab })}>
  <div class='mb-3 flex flex-wrap items-end justify-between gap-x-6 gap-y-3 border-b border-line'>
    {#if store.counts}
      <Tabs.List>
        {#each tabs as tab (tab)}
          <Tabs.Trigger value={tab} count={formatNumber(store.counts[tab])}>
            {t(`issues.status.${tab}`)}
          </Tabs.Trigger>
        {/each}
      </Tabs.List>
    {/if}
    <div class='filters mb-2 flex w-full flex-wrap items-center gap-3 sm:ml-auto sm:w-auto sm:flex-nowrap'>
      <label class='flex w-full min-w-0 items-center gap-2 whitespace-nowrap sm:w-auto'>
        {t('issues.search')}
        <Input type='search' class='min-w-0 flex-1' oninput={event => search(event.currentTarget.value)} />
      </label>
      <label class='flex w-full min-w-0 items-center gap-2 whitespace-nowrap sm:w-auto'>
        {t('issues.project')}
        <select class='min-w-0 flex-1' value={store.view.project} onchange={event => store.show({ project: event.currentTarget.value })}>
          <option value="">{t('issues.all_projects')}</option>
          {#each projects as project (project.id)}
            <option value={project.id}>{project.name}</option>
          {/each}
        </select>
      </label>
      <label class='flex w-full min-w-0 items-center gap-2 whitespace-nowrap sm:w-auto'>
        {t('issues.sort.label')}
        <select class='min-w-0 flex-1' value={store.view.sort} onchange={event => store.show({ sort: event.currentTarget.value as IssueSort })}>
          {#each sorts as sort (sort)}
            <option value={sort}>{t(`issues.sort.${sort}`)}</option>
          {/each}
        </select>
      </label>
    </div>
  </div>
  {#if store.counts}
    <Tabs.Content value={store.view.tab}>
      <p class='mb-3 text-sm text-ink-muted'>{store.hasMore
        ? t('issues.count_of', {
          shown: formatNumber(store.issues.length),
          total: formatNumber(store.counts[store.view.tab]),
        })
        : tp('issues.count', store.issues.length)}</p>
      {#if store.issues.length > 0}
        <div class='overflow-x-auto rounded-panel border border-line bg-panel'>
          <table class='issues max-md:block'>
            <thead class='max-md:hidden'>
              <tr>
                <th scope='col' class='w-24'>{t('issues.column.level')}</th>
                <th scope='col'>{t('issues.column.issue')}</th>
                <th scope='col'>{t('issues.column.project')}</th>
                <th scope='col' class='text-right'>{t('issues.column.events')}</th>
                <th scope='col' class='text-right'>{t('issues.column.users')}</th>
                <th scope='col'>{t('issues.column.last_seen')}</th>
                <th scope='col'>{t('issues.column.first_seen')}</th>
              </tr>
            </thead>
            <tbody class='max-md:block [&>tr:last-child>td]:border-b-0 max-md:[&>tr:last-child]:border-b-0'>
              {#each store.issues as issue (issue.id)}
                <IssueRow {issue} project={nameProject(issue.project_id)} flashes={store.countFlashes(issue.id)} />
              {/each}
            </tbody>
          </table>
        </div>
      {:else}
        <p class='empty rounded-panel border border-dashed border-line px-6 py-12 text-center text-ink-muted'>{t('issues.empty')}</p>
      {/if}
      {#if store.hasMore}
        <div class='mt-3 flex justify-center'>
          <button type='button' disabled={store.loading} onclick={store.loadMore}>{t('issues.load_more')}</button>
        </div>
      {/if}
    </Tabs.Content>
  {/if}
</Tabs.Root>
