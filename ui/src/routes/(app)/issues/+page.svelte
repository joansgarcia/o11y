<script lang='ts'>
  import type { APIError, IssueSort, ProjectItem } from '#lib/api.ts'
  import type { Tab } from '#lib/stores/issues.svelte.ts'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import IssueRow from '#lib/components/IssueRow.svelte'
  import { formatNumber } from '#lib/format.ts'
  import { errorMessage, t, tp } from '#lib/i18n/locale.svelte.ts'
  import { subscribe } from '#lib/realtime.ts'
  import { failWith, leave } from '#lib/session.ts'
  import { createIssuesStore } from '#lib/stores/issues.svelte.ts'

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

  function nameProject(id: string): string {
    return projects.find(p => p.id === id)?.name ?? ''
  }

  onMount(() => {
    loadProjects()
    store.load()
    return subscribe({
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
  })
</script>

<h1>{t('issues.title')}</h1>
<p role='status' class='connection'>{live === undefined
  ? ''
  : t(live ? 'issues.live' : 'issues.reconnecting')}</p>
{#if error}
  <p role='alert'>{errorMessage(error.code)}</p>
{/if}
<div class='filters'>
  <label>
    {t('issues.project')}
    <select value={store.view.project} onchange={event => store.show({ project: event.currentTarget.value })}>
      <option value="">{t('issues.all_projects')}</option>
      {#each projects as project (project.id)}
        <option value={project.id}>{project.name}</option>
      {/each}
    </select>
  </label>
  <label>
    {t('issues.sort.label')}
    <select value={store.view.sort} onchange={event => store.show({ sort: event.currentTarget.value as IssueSort })}>
      {#each sorts as sort (sort)}
        <option value={sort}>{t(`issues.sort.${sort}`)}</option>
      {/each}
    </select>
  </label>
</div>
{#if store.counts}
  <div role='tablist' class='tabs'>
    {#each tabs as tab (tab)}
      <button type='button' role='tab' aria-selected={store.view.tab === tab} onclick={() => store.show({ tab })}>
        {t(`issues.status.${tab}`)}
        <span class='count'>{formatNumber(store.counts[tab])}</span>
      </button>
    {/each}
  </div>
  <p>{tp('issues.count', store.issues.length)}</p>
  {#if store.issues.length > 0}
    <table class='issues'>
      <thead>
        <tr>
          <th scope='col'>{t('issues.column.level')}</th>
          <th scope='col'>{t('issues.column.issue')}</th>
          <th scope='col'>{t('issues.column.project')}</th>
          <th scope='col'>{t('issues.column.events')}</th>
          <th scope='col'>{t('issues.column.users')}</th>
          <th scope='col'>{t('issues.column.last_seen')}</th>
          <th scope='col'>{t('issues.column.first_seen')}</th>
        </tr>
      </thead>
      <tbody>
        {#each store.issues as issue (issue.id)}
          <IssueRow {issue} project={nameProject(issue.project_id)} flashes={store.countFlashes(issue.id)} />
        {/each}
      </tbody>
    </table>
  {:else}
    <p class='empty'>{t('issues.empty')}</p>
  {/if}
{/if}
