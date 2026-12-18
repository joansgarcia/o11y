<script lang='ts'>
  import type { HTMLAttributes } from 'svelte/elements'
  import { t } from '#lib/i18n/locale.svelte.ts'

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
    <svg viewBox='0 0 12 12' class='size-3' fill='none' stroke='currentColor' stroke-width='1.5' stroke-linecap='round' aria-hidden='true'>
      <path d='m3 3 6 6m0-6-6 6' />
    </svg>
  </button>
</span>
