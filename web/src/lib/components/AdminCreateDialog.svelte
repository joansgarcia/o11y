<script lang='ts'>
  import { Alert, Button, Input, Modal, PasswordInput } from '#lib/components/ui/index.ts'
  import { t } from '#lib/i18n/locale.svelte.ts'

  interface NewAdmin {
    email: string
    name: string
    password: string
  }

  interface Props {
    open?: boolean
    busy: boolean
    message: string | undefined
    fieldError: (field: string) => string | undefined
    oncreate: (admin: NewAdmin) => Promise<boolean>
  }

  let { open = $bindable(false), busy, message, fieldError, oncreate }: Props = $props()

  let email = $state('')
  let name = $state('')
  let password = $state('')

  async function create(event: SubmitEvent) {
    event.preventDefault()
    if (await oncreate({ email, name, password }))
      open = false
  }

  $effect(() => {
    if (!open) {
      email = ''
      name = ''
      password = ''
    }
  })
</script>

<Modal bind:open title={t('admins.new')} description={t('admins.new_description')}>
  <form class='flex flex-col gap-4' onsubmit={create} novalidate>
    <Input name='email' label={t('auth.email')} type='email' autocomplete='off' bind:value={email} error={fieldError('email')} required />
    <Input name='name' label={t('admins.name_optional')} type='text' autocomplete='off' bind:value={name} error={fieldError('name')} />
    <PasswordInput name='password' label={t('admins.temporary_password')} autocomplete='new-password' bind:value={password} error={fieldError('password')} required />
    {#if message}
      <Alert>{message}</Alert>
    {/if}
    <div class='flex justify-end gap-2'>
      <Button onclick={() => open = false}>{t('keys.cancel')}</Button>
      <Button variant='primary' type='submit' disabled={busy}>{t('admins.create')}</Button>
    </div>
  </form>
</Modal>
