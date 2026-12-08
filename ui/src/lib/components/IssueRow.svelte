<script lang='ts'>
  import type { IssueItem } from '../api'
  import { resolve } from '$app/paths'
  import { isRegressed } from '../api'
  import { now } from '../clock'
  import { formatNumber } from '../format'
  import { t } from '../i18n/locale.svelte'
  import Time from './Time.svelte'

  interface Props {
    issue: IssueItem
    // project is the name of the Project of the Issue.
    project: string
    // flashes counts the Signals that changed the row since the view loaded.
    flashes: number
  }

  const newForMs = 3600 * 1000

  const { issue, project, flashes }: Props = $props()

  const isNew = $derived(now() - new Date(issue.first_seen).getTime() < newForMs)

  // flash runs again on every Signal, as it reads flashes.
  function flash(row: HTMLTableRowElement): void {
    if (!flashes)
      return
    row.classList.remove('flash')
    // Reading the layout restarts the animation of a row already flashed.
    row.getBoundingClientRect()
    row.classList.add('flash')
  }
</script>

<tr {@attach flash} onanimationend={event => event.currentTarget.classList.remove('flash')}>
  <td class='level {issue.level}'>{issue.level}</td>
  <td>
    <a class='title' href={resolve('/(app)/issues/[id]', { id: issue.id })}>{issue.title}</a>
    {#if isRegressed(issue)}
      <span class='mark regression'>{t('issues.regression')}</span>
    {/if}
    {#if isNew}
      <span class='mark new'>{t('issues.new')}</span>
    {/if}
    {#if issue.culprit}
      <div class='culprit'>{issue.culprit}</div>
    {/if}
  </td>
  <td>{project}</td>
  <td>{formatNumber(issue.event_count)}</td>
  <td>{formatNumber(issue.user_count)}</td>
  <td><Time value={issue.last_seen} /></td>
  <td><Time value={issue.first_seen} /></td>
</tr>
