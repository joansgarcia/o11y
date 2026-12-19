<script lang='ts'>
  import type { HTMLAnchorAttributes } from 'svelte/elements'

  const { class: className, children, ...rest }: HTMLAnchorAttributes = $props()
</script>

<a class={['underline decoration-ink-muted underline-offset-[3px] transition-colors hover:decoration-ink', className]} {...rest}>
  {@render children?.()}
</a>
