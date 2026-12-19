<script lang='ts'>
  import type { HTMLAttributes } from 'svelte/elements'

  type State = 'success' | 'warning'

  type Props = HTMLAttributes<HTMLParagraphElement> & {
    state?: State | undefined
  }

  const states: Record<State, string> = {
    success: 'bg-success',
    warning: 'bg-warning',
  }

  const { state, class: className, children, ...rest }: Props = $props()
</script>

<p role='status' class={['flex items-center gap-1.5 text-sm text-ink-muted', className]} {...rest}>
  {#if state}<span aria-hidden='true' class={['size-dot animate-pulse rounded-full motion-reduce:animate-none', states[state]]}></span>{/if}{@render children?.()}
</p>
