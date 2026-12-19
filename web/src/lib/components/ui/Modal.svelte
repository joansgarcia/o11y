<script lang='ts'>
  import type { Snippet } from 'svelte'
  import { Dialog } from 'bits-ui'

  interface Props {
    open?: boolean
    title: string
    description?: string
    children?: Snippet
  }

  let { open = $bindable(false), title, description, children }: Props = $props()
</script>

<Dialog.Root bind:open>
  <Dialog.Portal>
    <Dialog.Overlay class='fixed inset-0 z-40 bg-ink/60 transition-opacity duration-150 data-ending-style:opacity-0 data-starting-style:opacity-0 motion-reduce:transition-none' />
    <Dialog.Content class='fixed top-1/2 left-1/2 z-50 flex w-[calc(100vw-3rem)] max-w-md -translate-1/2 flex-col gap-4 rounded-panel border border-line bg-panel p-6 text-ink transition-[opacity,scale] duration-150 data-ending-style:scale-95 data-ending-style:opacity-0 data-starting-style:scale-95 data-starting-style:opacity-0 motion-reduce:transition-none'>
      <Dialog.Title class='text-lg font-semibold'>{title}</Dialog.Title>
      {#if description}
        <Dialog.Description class='text-sm text-ink-muted'>{description}</Dialog.Description>
      {/if}
      {@render children?.()}
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>
