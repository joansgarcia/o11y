<script lang='ts'>
  import type { Snippet } from 'svelte'
  import type { HTMLAttributes } from 'svelte/elements'

  type Props = Omit<HTMLAttributes<HTMLDivElement>, 'title'> & {
    title: string
    text?: string
    action?: Snippet
  }

  const { title, text, action, class: className, ...rest }: Props = $props()
</script>

<div class={['flex flex-col items-center gap-2 rounded-panel border border-dashed border-line px-6 py-12 text-center', className]} {...rest}>
  <p class='text-base font-semibold text-ink'>{title}</p>
  {#if text}
    <p class='text-ink-muted'>{text}</p>
  {/if}
  {@render action?.()}
</div>
