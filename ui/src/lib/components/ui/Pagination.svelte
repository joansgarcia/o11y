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

  const { previousLabel, nextLabel, hasPrevious, hasNext, onprevious, onnext, class: className, children, ...rest }: Props = $props()
</script>

<nav class={['flex flex-wrap items-center gap-3', className]} {...rest}>
  <Button disabled={!hasPrevious} onclick={onprevious}>{previousLabel}</Button>
  <Button disabled={!hasNext} onclick={onnext}>{nextLabel}</Button>
  {@render children?.()}
</nav>
