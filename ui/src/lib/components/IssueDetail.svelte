<script lang='ts'>
  import type { APIError, IssueItem, IssueStatus, ProjectItem } from '../api'
  import { onMount } from 'svelte'
  import Band from '#lib/components/Band.svelte'
  import { Alert, Button, Chip, ChipLevel } from '#lib/components/ui/index.ts'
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

{#snippet meta(label: string, value: string, strong = false)}
  <div class='flex items-baseline gap-2'>
    <dt class='font-medium text-ink-muted'>{label}</dt>
    <dd class={['font-mono tabular-nums', strong && 'font-semibold']}>{value}</dd>
  </div>
{/snippet}

{#if error}
  <Band><Alert class='w-full'>{errorMessage(error.code)}</Alert></Band>
{/if}
{#if issue}
  <Band>
    <div class='flex min-w-0 flex-col gap-2'>
      <div class='flex flex-wrap items-center gap-x-3 gap-y-2'>
        <ChipLevel level={issue.level} />
        <h1 class='min-w-0 break-words'>{issue.title}</h1>
        {#if isRegressed(issue)}
          <Chip variant='regression'>{t('issues.regression')}</Chip>
        {/if}
      </div>
      {#if issue.culprit}
        <p class='font-mono text-sm break-all text-ink-muted'>{issue.culprit}</p>
      {/if}
    </div>
    <div class='flex flex-wrap items-center gap-3'>
      {#each statuses.filter(status => status !== issue?.status) as status (status)}
        <Button variant={status === 'resolved'
          ? 'primary'
          : 'secondary'} disabled={busy} onclick={() => setStatus(status)}>{t(actions[status])}</Button>
      {/each}
    </div>
  </Band>
  <Band tone='canvas' inner='py-3'>
    <dl class='flex flex-wrap items-center gap-x-6 gap-y-2'>
      {@render meta(t('issue.status'), t(`issues.status.${issue.status}`))}
      {@render meta(t('issues.column.project'), project)}
      {@render meta(t('issues.column.events'), formatNumber(issue.event_count), true)}
      {@render meta(t('issues.column.users'), formatNumber(issue.user_count), true)}
      <div class='flex items-baseline gap-2'>
        <dt class='font-medium text-ink-muted'>{t('issues.column.first_seen')}</dt>
        <dd><Time value={issue.first_seen} /></dd>
      </div>
      <div class='flex items-baseline gap-2'>
        <dt class='font-medium text-ink-muted'>{t('issues.column.last_seen')}</dt>
        <dd><Time value={issue.last_seen} /></dd>
      </div>
    </dl>
  </Band>
  <IssueEvents {path} />
{:else if !error}
  <Band><p>{t('app.loading')}</p></Band>
{/if}
