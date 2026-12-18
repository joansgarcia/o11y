<script lang='ts'>
  import type { HTMLButtonAttributes } from 'svelte/elements'
  import { Button } from 'bits-ui'

  type Variant = 'primary' | 'secondary' | 'danger' | 'danger-outline'

  type Size = 'default' | 'icon'

  type Props = HTMLButtonAttributes & {
    ref?: HTMLButtonElement | null
    variant?: Variant
    size?: Size
  }

  const sizes: Record<Size, string> = {
    default: 'px-4',
    icon: 'w-control',
  }

  const variants: Record<Variant, string> = {
    'primary': 'border-ink bg-ink text-ink-inverse hover:enabled:opacity-90',
    'secondary': 'border-ink bg-panel text-ink hover:enabled:bg-sunken',
    'danger': 'border-error bg-error text-on-error hover:enabled:opacity-90',
    'danger-outline': 'border-error bg-panel text-error-text hover:enabled:bg-error-wash',
  }

  let { ref = $bindable(null), variant = 'secondary', size = 'default', type = 'button', class: className, ...rest }: Props = $props()
</script>

<Button.Root
  bind:ref
  {type}
  class={[
    'inline-flex h-control cursor-pointer items-center justify-center gap-2 rounded-control border-2 text-sm font-semibold transition-colors active:enabled:translate-x-0.5 active:enabled:translate-y-0.5 active:enabled:transition-none disabled:cursor-not-allowed disabled:opacity-50 motion-reduce:active:enabled:translate-none',
    variants[variant],
    sizes[size],
    className,
  ]}
  {...rest}
/>
