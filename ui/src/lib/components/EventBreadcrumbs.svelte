<script lang='ts'>
  import type { Breadcrumb } from '../api'
  import { formatOffset } from '../format'
  import { t } from '../i18n/locale.svelte'
  import Time from './Time.svelte'

  interface Props {
    breadcrumbs: Breadcrumb[]
    // since is the time of the Event the Breadcrumbs led to.
    since: string
  }

  const timeFormat: Intl.DateTimeFormatOptions = {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    fractionalSecondDigits: 3,
  }

  const { breadcrumbs, since }: Props = $props()
</script>

{#if breadcrumbs.length}
  <section>
    <h2 id='breadcrumbs'>{t('event.breadcrumbs')}</h2>
    <table aria-labelledby='breadcrumbs'>
      <thead>
        <tr>
          <th>{t('event.time')}</th>
          <th>{t('event.offset')}</th>
          <th>{t('event.type')}</th>
          <th>{t('event.message')}</th>
          <th>{t('event.data')}</th>
        </tr>
      </thead>
      <tbody>
        {#each breadcrumbs.toReversed() as breadcrumb (breadcrumb)}
          <tr>
            <td><Time value={breadcrumb.timestamp} format={timeFormat} /></td>
            <td>{formatOffset(breadcrumb.timestamp, since)}</td>
            <td>{breadcrumb.type}</td>
            <td>{breadcrumb.message}</td>
            <td><code>{breadcrumb.data
              ? JSON.stringify(breadcrumb.data)
              : ''}</code></td>
          </tr>
        {/each}
      </tbody>
    </table>
  </section>
{/if}
