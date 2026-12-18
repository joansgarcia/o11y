<script lang='ts'>
  import type { HTMLAnchorAttributes } from 'svelte/elements'

  type Props = HTMLAnchorAttributes & {
    current?: boolean
  }

  const { class: className, current = false, children, ...rest }: Props = $props()
</script>

<a
  aria-current={current ? 'page' : undefined}
  class={[
    'inline-flex h-control items-center rounded-control px-3 text-sm font-medium text-ink-muted no-underline hover:bg-sunken hover:text-ink aria-[current=page]:bg-ink aria-[current=page]:text-ink-inverse',
    className,
  ]}
  {...rest}
>
  {@render children?.()}
</a>
