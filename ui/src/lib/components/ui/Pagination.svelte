<script lang='ts'>
  import type { Snippet } from 'svelte'
  import type { HTMLAttributes } from 'svelte/elements'
  import Button from './Button.svelte'

  type Props = Omit<HTMLAttributes<HTMLElement>, 'children'> & {
    previousLabel: string
    nextLabel: string
    hasPrevious: boolean
    hasNext: boolean
    onprevious: () => void
    onnext: () => void
    children?: Snippet
  }

  const stepClass = 'disabled:border-dashed disabled:bg-transparent disabled:text-ink-muted disabled:opacity-60'

  const { previousLabel, nextLabel, hasPrevious, hasNext, onprevious, onnext, class: className, children, ...rest }: Props = $props()
</script>

<nav class={['flex flex-wrap items-center gap-3', className]} {...rest}>
  <Button class={stepClass} disabled={!hasPrevious} onclick={onprevious}>{previousLabel}</Button>
  <Button class={stepClass} disabled={!hasNext} onclick={onnext}>{nextLabel}</Button>
  {@render children?.()}
</nav>
