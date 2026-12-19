<script lang='ts'>
  import type { HTMLAttributes } from 'svelte/elements'

  const { class: className, children, ...rest }: HTMLAttributes<HTMLElement> = $props()
</script>

<nav class={['flex items-center gap-2 overflow-x-auto', className]} {...rest}>
  {@render children?.()}
</nav>
