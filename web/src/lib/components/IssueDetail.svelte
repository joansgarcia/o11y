<script lang='ts'>
  import type { APIError, IssueItem, IssueStatus, ProjectItem } from '../api'
  import { resolve } from '$app/paths'
  import { onMount } from 'svelte'
  import Band from '#lib/components/Band.svelte'
  import { Alert, Button, Chip, ChipLevel, EmptyState, Link } from '#lib/components/ui/index.ts'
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

  const statusVariants = {
    open: 'warning',
    resolved: 'success',
    ignored: 'neutral',
  } as const

  const compactTime: Intl.DateTimeFormatOptions = {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  }

  const { path }: { path: string } = $props()

  let issue = $state.raw<IssueItem>()
  let projects = $state.raw<ProjectItem[]>([])
  let error = $state.raw<APIError>()
  let busy = $state(false)

  const fail = failWith(err => error = err)
  const project = $derived(projects.find(p => p.id === issue?.project_id)?.name ?? '')
  const missing = $derived(error?.code === 'not_found')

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

<svelte:head>
  {#if issue}
    <title>{issue.title} · o11y</title>
  {/if}
</svelte:head>

{#snippet row(label: string, value?: string, strong = false, time?: string)}
  <div class='flex items-baseline justify-between gap-4 border-b border-line py-2'>
    <dt class='text-ink-muted'>{label}</dt>
    <dd class={['text-right', value !== undefined && strong && 'font-mono font-semibold tabular-nums', value !== undefined && !strong && 'text-ink-muted']}>
      {#if time}<Time value={time} format={compactTime} />{:else}{value}{/if}
    </dd>
  </div>
{/snippet}

<Band class='sticky top-0 z-10' inner='py-2 min-h-14'>
  <nav class='min-w-0 flex-1' aria-label={t('issue.location')}>
    <ol class='flex min-w-0 items-center gap-2'>
      <li class='shrink-0'><Link href={resolve('/(app)/issues')}>{t('issues.title')}</Link></li>
      {#if issue && project}
        <li class='flex min-w-0 shrink-0 items-center gap-2 max-sm:hidden'>
          <span class='text-ink-muted' aria-hidden='true'>/</span>
          <span class='text-ink-muted'>{project}</span>
        </li>
      {/if}
      {#if issue}
        <li class='flex min-w-0 items-center gap-2' aria-current='page'>
          <span class='text-ink-muted' aria-hidden='true'>/</span>
          <span class='truncate font-semibold'>{issue.title}</span>
        </li>
      {/if}
    </ol>
  </nav>
  {#if issue}
    <div class='flex flex-wrap items-center gap-3'>
      {#each statuses.filter(status => status !== issue?.status) as status (status)}
        <Button variant={status === 'resolved'
          ? 'primary'
          : 'secondary'} disabled={busy} onclick={() => setStatus(status)}>{t(actions[status])}</Button>
      {/each}
    </div>
  {/if}
</Band>

{#if error && !issue}
  <Band tone='canvas' inner='py-10'>
    {#if missing}
      <EmptyState class='w-full' title={t('issue.not_found_title')} text={t('issue.not_found_text')}>
        {#snippet action()}
          <Link href={resolve('/(app)/issues')}>{t('issue.back')}</Link>
        {/snippet}
      </EmptyState>
    {:else}
      <Alert class='w-full'>{errorMessage(error.code)}</Alert>
    {/if}
  </Band>
{:else if issue}
  {@const current = issue}
  {#if error}
    <Band><Alert class='w-full'>{errorMessage(error.code)}</Alert></Band>
  {/if}
  <IssueEvents {path}>
    {#snippet header()}
      <div class='flex min-w-0 flex-col gap-2'>
        <div class='flex flex-wrap items-center gap-x-3 gap-y-2'>
          <ChipLevel level={current.level} />
          {#if isRegressed(current)}
            <Chip variant='regression'>{t('issues.regression')}</Chip>
          {/if}
        </div>
        <h1 class='min-w-0 wrap-break-word'>{current.title}</h1>
        {#if current.culprit}
          <p class='font-mono break-all text-ink-muted'>{current.culprit}</p>
        {/if}
      </div>
    {/snippet}
    {#snippet summary()}
      <h2 class='sr-only'>{t('issue.summary')}</h2>
      <div class='flex flex-col items-start gap-2'>
        <Chip variant={statusVariants[current.status]}>{t(`issues.status.${current.status}`)}</Chip>
        <p class='text-ink-muted'>{t(`issue.state.${current.status}`)}</p>
      </div>
      <dl class='flex flex-col border-t border-line'>
        {@render row(t('issues.column.events'), formatNumber(current.event_count), true)}
        {@render row(t('issues.column.users'), current.user_count
          ? formatNumber(current.user_count)
          : t('issue.users_none'), !!current.user_count)}
        {@render row(t('issues.column.first_seen'), undefined, false, current.first_seen)}
        {@render row(t('issues.column.last_seen'), undefined, false, current.last_seen)}
      </dl>
    {/snippet}
  </IssueEvents>
{:else}
  <Band tone='canvas'><p>{t('app.loading')}</p></Band>
{/if}
