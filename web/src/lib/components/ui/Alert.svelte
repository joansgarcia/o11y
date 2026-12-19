<script lang='ts'>
  import type { Snippet } from 'svelte'
  import type { HTMLAttributes } from 'svelte/elements'

  type Variant = 'error' | 'warning'

  type Props = Omit<HTMLAttributes<HTMLDivElement>, 'role'> & {
    variant?: Variant
    action?: Snippet
  }

  const variants: Record<Variant, string> = {
    error: 'border-error bg-error-wash text-error-text',
    warning: 'border-warning bg-warning-wash text-warning-text',
  }

  const { variant = 'error', action, class: className, children, ...rest }: Props = $props()
</script>

<div
  role={variant === 'error'
    ? 'alert'
    : 'status'}
  class={['flex flex-wrap items-center justify-between gap-x-4 gap-y-2 rounded-control border px-3 py-2 text-sm', variants[variant], className]}
  {...rest}
>
  <p>{@render children?.()}</p>{@render action?.()}
</div>
