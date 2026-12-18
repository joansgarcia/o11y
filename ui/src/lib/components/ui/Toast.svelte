<script lang='ts'>
  import { t } from '#lib/i18n/locale.svelte.ts'
  import Button from './Button.svelte'

  const closeIcon = '/assets/icons/close.svg'

  interface Props {
    message: string
    closeToast?: () => void
  }

  const { message, closeToast }: Props = $props()
</script>

<div role='status' class='flex w-80 max-w-[calc(100vw-3rem)] items-start gap-3 rounded-panel border border-ink bg-ink px-4 py-3 text-sm text-ink-inverse'>
  <p class='flex-1'>{message}</p>
  <Button size='icon' class='size-6 h-6 border-ink-inverse bg-transparent text-ink-inverse hover:enabled:bg-ink-muted' aria-label={t('app.dismiss')} onclick={() => closeToast?.()}>
    <span aria-hidden='true' class='icon size-4' style:--icon={`url(${closeIcon})`}></span>
  </Button>
</div>
