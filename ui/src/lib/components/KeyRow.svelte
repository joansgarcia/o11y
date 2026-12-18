<script lang='ts'>
  import type { KeyItem } from '../api'
  import { Button } from '#lib/components/ui/index.ts'
  import { formatAgo, formatDate } from '../format'
  import { t } from '../i18n/locale.svelte'

  interface Props {
    key: KeyItem
    last: boolean
    busy: boolean
    onrevoke: () => Promise<void>
  }

  const prefix = 'o11y_'

  const { key, last, busy, onrevoke }: Props = $props()

  let confirming = $state(false)
</script>

<tr>
  <td>{key.label}</td>
  <td><code>{prefix}****{key.last_digits}</code></td>
  <td>{formatDate(key.created_at, { dateStyle: 'medium' })}</td>
  <td>{key.last_used_at
    ? formatAgo(key.last_used_at)
    : t('keys.never_used')}</td>
  <td>
    {#if confirming}
      <p>{last
        ? t('keys.revoke_last_warning')
        : t('keys.revoke_warning')}</p>
      <Button variant='danger' disabled={busy} onclick={onrevoke}>{t('keys.revoke_confirm')}</Button>
      <Button onclick={() => confirming = false}>{t('keys.cancel')}</Button>
    {:else}
      <Button variant='danger-outline' disabled={busy} onclick={() => confirming = true} aria-label={t('keys.revoke_label', { label: key.label })}>
        {t('keys.revoke')}
      </Button>
    {/if}
  </td>
</tr>
