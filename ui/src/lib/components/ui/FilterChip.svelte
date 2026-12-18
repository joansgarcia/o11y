<script lang='ts'>
  import type { HTMLAttributes } from 'svelte/elements'
  import { t } from '#lib/i18n/locale.svelte.ts'

  const closeIcon = '/assets/icons/close.svg'

  type Props = Omit<HTMLAttributes<HTMLSpanElement>, 'children'> & {
    label: string
    onremove: () => void
  }

  const { label, onremove, class: className, ...rest }: Props = $props()
</script>

<span class={['inline-flex h-7 items-center gap-1 rounded-chip border border-line bg-sunken pl-2 text-sm font-medium text-ink', className]} {...rest}>
  {label}
  <button
    type='button'
    class='inline-flex size-7 cursor-pointer items-center justify-center rounded-chip text-ink-muted transition-colors hover:bg-line hover:text-ink'
    aria-label={t('app.remove_filter', { label })}
    onclick={onremove}
  >
    <span aria-hidden='true' class='icon size-4' style:--icon={`url(${closeIcon})`}></span>
  </button>
</span>
