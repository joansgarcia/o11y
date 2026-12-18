<script lang='ts'>
  import type { IssueItem } from '../api'
  import { resolve } from '$app/paths'
  import { isRegressed } from '../api'
  import { now } from '../clock'
  import { formatNumber } from '../format'
  import { t } from '../i18n/locale.svelte'
  import Time from './Time.svelte'
  import { Chip, ChipLevel } from './ui/index.ts'

  interface Props {
    issue: IssueItem
    project: string
    flashes: number
  }

  const newForMs = 3600 * 1000

  const { issue, project, flashes }: Props = $props()

  const isNew = $derived(now() - new Date(issue.first_seen).getTime() < newForMs)

  // Reads flashes so the animation runs again on every Signal.
  function flash(row: HTMLTableRowElement): void {
    if (!flashes)
      return
    row.classList.remove('flash')
    // Reading the layout restarts the animation of a row already flashed.
    row.getBoundingClientRect()
    row.classList.add('flash')
  }
</script>

<tr class='hover:bg-sunken max-md:flex max-md:flex-wrap max-md:items-baseline max-md:gap-x-3 max-md:gap-y-1 max-md:border-b max-md:border-line max-md:px-3 max-md:py-2.5 max-md:[&>td]:border-0 max-md:[&>td]:p-0' {@attach flash} onanimationend={event => event.currentTarget.classList.remove('flash')}>
  <td class='level {issue.level}'>
    <ChipLevel level={issue.level} />
  </td>
  <td class='w-full max-md:order-first max-md:basis-full md:max-w-0 md:min-w-80'>
    <div class='flex flex-wrap items-center gap-x-2 gap-y-1'>
      <a class='title font-medium text-ink no-underline hover:underline' href={resolve('/(app)/issues/[id]', { id: issue.id })}>{issue.title}</a>
      {#if isRegressed(issue)}
        <Chip variant='regression' class='mark regression'>{t('issues.regression')}</Chip>
      {/if}
      {#if isNew}
        <Chip variant='new' class='mark new'>{t('issues.new')}</Chip>
      {/if}
    </div>
    {#if issue.culprit}
      <div class='culprit mt-1 truncate font-mono text-sm text-ink-muted' title={issue.culprit}>{issue.culprit}</div>
    {/if}
  </td>
  <td class='whitespace-nowrap text-ink-muted'>{project}</td>
  <td class='text-right font-mono text-sm max-md:text-ink-muted'><span>{formatNumber(issue.event_count)}</span><span class='ms-1 font-sans md:hidden'> {t('issues.column.events')}</span></td>
  <td class='text-right font-mono text-sm max-md:hidden'>{formatNumber(issue.user_count)}</td>
  <td class='whitespace-nowrap text-sm text-ink-muted'><Time value={issue.last_seen} /></td>
  <td class='whitespace-nowrap text-sm text-ink-muted max-md:hidden'><Time value={issue.first_seen} /></td>
</tr>
