<script lang='ts'>
  import type { Snippet } from 'svelte'
  import { AlertDialog } from 'bits-ui'
  import Button from './Button.svelte'

  interface Props {
    open?: boolean
    title: string
    description: string
    confirmLabel: string
    cancelLabel: string
    busy?: boolean
    confirmDisabled?: boolean
    onconfirm: () => unknown
    children?: Snippet
  }

  let {
    open = $bindable(false),
    title,
    description,
    confirmLabel,
    cancelLabel,
    busy = false,
    confirmDisabled = false,
    onconfirm,
    children,
  }: Props = $props()

  async function confirm() {
    if (busy || confirmDisabled)
      return
    try {
      await onconfirm()
    }
    finally {
      open = false
    }
  }
</script>

<AlertDialog.Root bind:open>
  <AlertDialog.Portal>
    <AlertDialog.Overlay class='fixed inset-0 z-40 bg-ink/60 transition-opacity duration-150 data-ending-style:opacity-0 data-starting-style:opacity-0 motion-reduce:transition-none' />
    <AlertDialog.Content class='fixed top-1/2 left-1/2 z-50 flex w-[calc(100vw-3rem)] max-w-md -translate-1/2 flex-col gap-4 rounded-panel border border-line bg-panel p-6 text-ink transition-[opacity,scale] duration-150 data-ending-style:scale-95 data-ending-style:opacity-0 data-starting-style:scale-95 data-starting-style:opacity-0 motion-reduce:transition-none'>
      <AlertDialog.Title class='text-base font-semibold'>{title}</AlertDialog.Title>
      <AlertDialog.Description class='text-sm text-ink-muted'>{description}</AlertDialog.Description>
      {@render children?.()}
      <div class='flex justify-end gap-2'>
        <AlertDialog.Cancel>
          {#snippet child({ props })}
            <Button {...props}>{cancelLabel}</Button>
          {/snippet}
        </AlertDialog.Cancel>
        <Button variant='danger' disabled={busy || confirmDisabled} onclick={confirm}>{confirmLabel}</Button>
      </div>
    </AlertDialog.Content>
  </AlertDialog.Portal>
</AlertDialog.Root>
