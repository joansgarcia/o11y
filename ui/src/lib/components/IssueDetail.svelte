<script lang='ts'>
  import type { APIError, IssueItem, IssueStatus, ProjectItem } from '../api'
  import { onMount } from 'svelte'
  import { isRegressed, request } from '../api'
  import { formatNumber } from '../format'
  import { errorMessage, t } from '../i18n/locale.svelte'
  import { failWith } from '../session'
  import IssueEvents from './IssueEvents.svelte'
  import Time from './Time.svelte'

  const actions: Record<IssueStatus, 'issue.reopen' | 'issue.resolve' | 'issue.ignore'> = {
    open: 'issue.reopen',
    resolved: 'issue.resolve',
    ignored: 'issue.ignore',
  }
  const statuses = Object.keys(actions) as IssueStatus[]

  // path is the API path of the Issue.
  const { path }: { path: string } = $props()

  let issue = $state.raw<IssueItem>()
  let projects = $state.raw<ProjectItem[]>([])
  let error = $state.raw<APIError>()
  let busy = $state(false)

  const fail = failWith(err => error = err)
  const project = $derived(projects.find(p => p.id === issue?.project_id)?.name ?? '')

  async function setStatus(status: IssueStatus) {
    busy = true
    error = undefined
    try {
      // A change of status writes its answer over the loaded Issue.
      const updated = await request<{ issue: IssueItem }>('PUT', `${path}/status`, { status })
      issue = updated.issue
    }
    catch (err) {
      fail(err)
    }
    finally {
      busy = false
    }
  }

  onMount(() => {
    Promise.all([
      request<{ issue: IssueItem }>('GET', path),
      request<{ projects: ProjectItem[] }>('GET', '/api/projects'),
    ])
      .then(([found, list]) => {
        issue = found.issue
        projects = list.projects
      })
      .catch(fail)
  })
</script>

{#if error}
  <p role='alert'>{errorMessage(error.code)}</p>
{/if}
{#if issue}
  <h1>{issue.title}</h1>
  {#if isRegressed(issue)}
    <span class='mark regression'>{t('issues.regression')}</span>
  {/if}
  {#if issue.culprit}
    <p class='culprit'>{issue.culprit}</p>
  {/if}
  <dl>
    <dt>{t('issue.status')}</dt>
    <dd>{t(`issues.status.${issue.status}`)}</dd>
    <dt>{t('issues.column.level')}</dt>
    <dd class='level {issue.level}'>{issue.level}</dd>
    <dt>{t('issues.column.project')}</dt>
    <dd>{project}</dd>
    <dt>{t('issues.column.events')}</dt>
    <dd>{formatNumber(issue.event_count)}</dd>
    <dt>{t('issues.column.users')}</dt>
    <dd>{formatNumber(issue.user_count)}</dd>
    <dt>{t('issues.column.first_seen')}</dt>
    <dd><Time value={issue.first_seen} /></dd>
    <dt>{t('issues.column.last_seen')}</dt>
    <dd><Time value={issue.last_seen} /></dd>
  </dl>
  <div class='actions'>
    {#each statuses.filter(status => status !== issue?.status) as status (status)}
      <button type='button' disabled={busy} onclick={() => setStatus(status)}>{t(actions[status])}</button>
    {/each}
  </div>
  <IssueEvents {path} />
{:else if !error}
  <p>{t('app.loading')}</p>
{/if}
