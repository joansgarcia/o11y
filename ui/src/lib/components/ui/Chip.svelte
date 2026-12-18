<script lang='ts'>
  import type { HTMLAttributes } from 'svelte/elements'

  type Variant = 'fatal' | 'error' | 'warning' | 'info' | 'success' | 'regression' | 'new' | 'neutral'

  type Props = HTMLAttributes<HTMLSpanElement> & {
    variant?: Variant
  }

  const variants: Record<Variant, string> = {
    fatal: 'border-error bg-error text-on-error font-semibold',
    error: 'border-line bg-error-wash text-error-text',
    warning: 'border-line bg-warning-wash text-warning-text',
    info: 'border-line bg-info-wash text-info-text',
    success: 'border-line bg-success-wash text-success-text',
    regression: 'border-error bg-error-wash text-error-text',
    new: 'border-line bg-panel text-ink-muted',
    neutral: 'border-line bg-sunken text-ink-muted',
  }

  const { variant = 'neutral', class: className, children, ...rest }: Props = $props()
</script>

<span class={['inline-flex items-center rounded-chip border px-1.5 text-sm font-medium', variants[variant], className]} {...rest}>
  {@render children?.()}
</span>
