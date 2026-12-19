<script lang='ts'>
  import type { APIError, IssueSort, ProjectItem } from '#lib/api.ts'
  import type { Tab } from '#lib/stores/issues.svelte.ts'
  import { page } from '$app/state'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import Band from '#lib/components/Band.svelte'
  import IssueRow from '#lib/components/IssueRow.svelte'
  import { Alert, EmptyState, Input, Pagination, Select, StatusDot, Table, Tabs } from '#lib/components/ui/index.ts'
  import { formatNumber } from '#lib/format.ts'
  import { errorMessage, t, tp } from '#lib/i18n/locale.svelte.ts'
  import { subscribe } from '#lib/realtime.ts'
  import { failWith, leave } from '#lib/session.ts'
  import { createIssuesStore, pageSize } from '#lib/stores/issues.svelte.ts'

  const searchIcon = '/assets/icons/search.svg'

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
  let live = $state<boolean>()
  let pendingSearch: ReturnType<typeof setTimeout> | undefined

  const projectItems = $derived([
    {
      value: '',
      label: t('issues.all_projects'),
    },
    ...projects.map(project => ({ value: project.id, label: project.name })),
  ])
  const sortItems = $derived(sorts.map(sort => ({
    value: sort,
    label: t(`issues.sort.${sort}`),
  })))

  const fail = failWith(err => error = err)
  const store = createIssuesStore(fail, () => error = undefined, { project: page.url.searchParams.get('project') ?? '' })
  const paged = $derived(store.hasPrevious || store.hasNext)
  const projectNames = $derived(new Map(projects.map(project => [project.id, project.name])))

  function loadProjects() {
    request<{ projects: ProjectItem[] }>('GET', '/api/projects')
      .then(answer => projects = answer.projects)
      .catch(fail)
  }

  function search(typed: string) {
    clearTimeout(pendingSearch)
    pendingSearch = setTimeout(() => {
      const text = typed.trim()
      if (text !== store.view.search)
        store.show({ search: text })
    }, searchDelayMs)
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

<Band>
  <div class='flex items-center gap-3'>
    <h1>{t('issues.title')}</h1>
    <StatusDot state={live === undefined
      ? undefined
      : live
      ? 'success'
      : 'warning'}>{live === undefined
      ? ''
      : t(live ? 'issues.live' : 'issues.reconnecting')}</StatusDot>
  </div>
</Band>
{#if error}
  <Band><Alert class='w-full'>{errorMessage(error.code)}</Alert></Band>
{/if}
<Tabs.Root value={store.view.tab} onValueChange={value => store.show({ tab: value as Tab })}>
  {#if store.counts}
    <Band inner='py-0'>
      <Tabs.List>
        {#each tabs as tab (tab)}
          <Tabs.Trigger value={tab} count={formatNumber(store.counts[tab])}>
            {t(`issues.status.${tab}`)}
          </Tabs.Trigger>
        {/each}
      </Tabs.List>
    </Band>
  {/if}
  <Band tone='canvas'>
    <div class='filters flex w-full flex-wrap items-center gap-3 sm:w-auto'>
      <label class='flex w-full min-w-0 items-center gap-2 whitespace-nowrap sm:w-auto'>
        {t('issues.search')}
        <span class='relative flex min-w-0 flex-1'>
          <span aria-hidden='true' class='icon pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2 text-ink-muted' style:--icon={`url(${searchIcon})`}></span>
          <Input type='search' class='min-w-0 flex-1 pl-11' oninput={event => search(event.currentTarget.value)} />
        </span>
      </label>
    </div>
    <div class='flex w-full flex-wrap items-center gap-3 sm:w-auto'>
      <label class='flex w-full min-w-0 items-center gap-2 whitespace-nowrap text-ink-muted sm:w-auto'>
        {t('issues.project')}
        <Select class='min-w-0 flex-1' value={store.view.project} items={projectItems} onValueChange={value => store.show({ project: value })} />
      </label>
      <label class='flex w-full min-w-0 items-center gap-2 whitespace-nowrap text-ink-muted sm:w-auto'>
        {t('issues.sort.label')}
        <Select class='min-w-0 flex-1' value={store.view.sort} items={sortItems} onValueChange={value => store.show({ sort: value as IssueSort })} />
      </label>
    </div>
  </Band>
  {#if store.counts}
    <Tabs.Content value={store.view.tab} class='mx-auto flex max-w-page flex-col gap-3 px-6 py-4'>
      {#if !paged}
        <p class='text-sm text-ink-muted'>{tp('issues.count', store.issues.length)}</p>
      {/if}
      {#if store.issues.length > 0}
        <Table class={['issues transition-opacity duration-200', store.loading && 'opacity-60']} aria-busy={store.loading}>
          <thead>
            <tr>
              <th scope='col' class='w-28'>{t('issues.column.level')}</th>
              <th scope='col'>{t('issues.column.issue')}</th>
              <th scope='col'>{t('issues.column.project')}</th>
              <th scope='col' class='text-right'>{t('issues.column.events')}</th>
              <th scope='col' class='text-right'>{t('issues.column.users')}</th>
              <th scope='col'>{t('issues.column.last_seen')}</th>
              <th scope='col'>{t('issues.column.first_seen')}</th>
            </tr>
          </thead>
          <tbody>
            {#each store.issues as issue (issue.id)}
              <IssueRow {issue} project={projectNames.get(issue.project_id) ?? ''} flashes={store.countFlashes(issue.id)} />
            {/each}
          </tbody>
        </Table>
      {:else}
        <EmptyState title={t('issues.empty')} />
      {/if}
      {#if paged}
        <Pagination
          class='justify-between'
          aria-label={t('issues.pagination')}
          previousLabel={t('issues.previous')}
          nextLabel={t('issues.next')}
          hasPrevious={store.hasPrevious && !store.loading}
          hasNext={store.hasNext && !store.loading}
          onprevious={store.previous}
          onnext={store.next}
        >
          <p class='text-sm text-ink-muted'>{t('issues.range', {
            from: formatNumber((store.page - 1) * pageSize + 1),
            to: formatNumber((store.page - 1) * pageSize + store.issues.length),
            total: formatNumber(store.counts[store.view.tab]),
          })}</p>
        </Pagination>
      {/if}
    </Tabs.Content>
  {/if}
</Tabs.Root>
