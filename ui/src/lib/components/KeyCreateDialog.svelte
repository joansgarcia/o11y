<script lang='ts'>
  import type { APIError, KeyItem } from '#lib/api.ts'
  import { request } from '#lib/api.ts'
  import { Alert, Button, Input, Modal } from '#lib/components/ui/index.ts'
  import { errorMessage, fieldErrorMessage, t } from '#lib/i18n/locale.svelte.ts'
  import { failWith } from '#lib/session.ts'

  interface Props {
    open?: boolean
    path: string
    oncreated: (key: KeyItem) => void
  }

  let { open = $bindable(false), path, oncreated }: Props = $props()

  let label = $state('')
  let busy = $state(false)
  let error = $state.raw<APIError>()

  const fail = failWith(err => error = err)

  const labelError = $derived.by(() => {
    const found = error?.details.find(detail => detail.field === 'label')
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  })

  async function create(event: SubmitEvent) {
    event.preventDefault()
    busy = true
    error = undefined
    try {
      const created = await request<{ key: KeyItem }>('POST', `${path}/keys`, { label })
      open = false
      oncreated(created.key)
    }
    catch (err) {
      fail(err)
    }
    finally {
      busy = false
    }
  }

  $effect(() => {
    if (!open) {
      label = ''
      error = undefined
    }
  })
</script>

<Modal bind:open title={t('keys.create')} description={t('keys.create_description')}>
  <form class='flex flex-col gap-4' onsubmit={create} novalidate>
    <Input name='label' label={t('keys.label')} type='text' autocomplete='off' bind:value={label} error={labelError} required />
    {#if error && !error.details.length}
      <Alert>{errorMessage(error.code)}</Alert>
    {/if}
    <div class='flex justify-end gap-2'>
      <Button onclick={() => open = false}>{t('keys.cancel')}</Button>
      <Button variant='primary' type='submit' disabled={busy}>{t('keys.create')}</Button>
    </div>
  </form>
</Modal>
