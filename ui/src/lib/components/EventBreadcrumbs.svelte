<script lang="ts">
  import type { Breadcrumb } from '../api'
  import { formatOffset } from '../format'
  import { t } from '../i18n/locale.svelte'
  import Time from './Time.svelte'
  import { EmptyState, Table } from './ui/index.ts'

  interface Props {
    breadcrumbs: Breadcrumb[]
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
  <section class="w-full">
    <h2 id="breadcrumbs" class="mb-3">{t('event.breadcrumbs')}</h2>
    <Table aria-labelledby="breadcrumbs">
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
            <td class="font-mono">
              {formatOffset(breadcrumb.timestamp, since)}
            </td>
            <td class="font-mono">{breadcrumb.type}</td>
            <td>{breadcrumb.message}</td>
            <td>
              <code>
                {breadcrumb.data ? JSON.stringify(breadcrumb.data) : ''}
              </code>
            </td>
          </tr>
        {/each}
      </tbody>
    </Table>
  </section>
{:else}
  <EmptyState
    class="w-full"
    title={t('event.empty.breadcrumbs_title')}
    text={t('event.empty.breadcrumbs_text')}
  />
{/if}
