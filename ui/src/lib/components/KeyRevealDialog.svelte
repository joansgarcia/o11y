<script lang='ts'>
  import type { KeyItem } from '#lib/api.ts'
  import { Button, Modal } from '#lib/components/ui/index.ts'
  import { t } from '#lib/i18n/locale.svelte.ts'

  interface Props {
    open?: boolean
    key: KeyItem | undefined
  }

  let { open = $bindable(false), key }: Props = $props()

  const checkIcon = '/assets/icons/check.svg'

  let copied = $state(false)

  async function copy() {
    if (!key?.key)
      return
    try {
      await navigator.clipboard.writeText(key.key)
      copied = true
    }
    catch {
      copied = false
    }
  }

  $effect(() => {
    if (!open)
      copied = false
  })
</script>

<Modal bind:open title={t('keys.new_title')} description={t('keys.new_key', { label: key?.label ?? '' })}>
  <div class='new-key flex flex-col gap-3 rounded-control border border-line bg-sunken p-3'>
    <code class='text-sm font-semibold break-all'>{key?.key}</code>
  </div>
  <div class='flex justify-end gap-2'>
    <Button variant='primary' onclick={copy}>
      {#if copied}
        <span aria-hidden='true' class='icon size-5' style:--icon={`url(${checkIcon})`}></span>
      {/if}
      {copied
        ? t('keys.copied')
        : t('keys.copy')}
    </Button>
    <Button onclick={() => open = false}>{t('keys.done')}</Button>
  </div>
</Modal>
