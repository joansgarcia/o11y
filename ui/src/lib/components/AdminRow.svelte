<script lang='ts'>
  import type { AdminItem } from '../api'
  import { Button, Chip, Dialog, Input, Modal, PasswordInput } from '#lib/components/ui/index.ts'
  import { formatDate } from '../format'
  import { t } from '../i18n/locale.svelte'

  interface Props {
    admin: AdminItem
    self: boolean
    busy: boolean
    fieldError: (field: string) => string | undefined
    onupdate: (email: string, name: string) => Promise<boolean>
    onresetpassword: (password: string) => Promise<boolean>
    ondelete: () => Promise<void>
  }

  const { admin, self, busy, fieldError, onupdate, onresetpassword, ondelete }: Props = $props()

  let editing = $state(false)
  let resetting = $state(false)
  let deleting = $state(false)

  async function update(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    if (await onupdate(String(form.get('email') ?? ''), String(form.get('name') ?? '')))
      editing = false
  }

  async function reset(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault()
    if (await onresetpassword(String(new FormData(event.currentTarget).get('password') ?? '')))
      resetting = false
  }
</script>

<tr>
  <td>
    <div class='flex flex-wrap items-center gap-2'>
      <span class='font-mono font-semibold'>{admin.email}</span>
      {#if self}<Chip>{t('admins.you')}</Chip>{/if}
    </div>
  </td>
  <td>{admin.name}</td>
  <td data-secondary>{formatDate(admin.created_at, { dateStyle: 'medium' })}</td>
  <td data-secondary>{admin.temporary_password
    ? t('admins.temporary')
    : ''}</td>
  <td>
    <div class='flex flex-wrap gap-2'>
      <Button disabled={busy} onclick={() => editing = true} aria-label={t('admins.edit_label', { email: admin.email })}>
        {t('admins.edit')}
      </Button>
      {#if !self}
        <Button disabled={busy} onclick={() => resetting = true} aria-label={t('admins.reset_label', { email: admin.email })}>
          {t('admins.reset')}
        </Button>
      {/if}
      <Button variant='danger-outline' disabled={busy} onclick={() => deleting = true} aria-label={t('admins.delete_label', { email: admin.email })}>
        {t('admins.delete')}
      </Button>
    </div>
  </td>
</tr>
<Modal bind:open={editing} title={t('admins.edit_label', { email: admin.email })}>
  <form class='flex flex-col gap-4' onsubmit={update} novalidate>
    <Input name='email' label={t('auth.email')} type='email' autocomplete='off' value={admin.email} error={fieldError('email')} required />
    <Input name='name' label={t('admins.name_optional')} type='text' autocomplete='off' value={admin.name} error={fieldError('name')} />
    <div class='flex justify-end gap-2'>
      <Button onclick={() => editing = false}>{t('admins.cancel')}</Button>
      <Button variant='primary' type='submit' disabled={busy}>{t('admins.save')}</Button>
    </div>
  </form>
</Modal>
<Modal bind:open={resetting} title={t('admins.reset_label', { email: admin.email })} description={t('admins.reset_warning')}>
  <form class='flex flex-col gap-4' onsubmit={reset} novalidate>
    <PasswordInput name='password' label={t('admins.new_temporary')} autocomplete='new-password' error={fieldError('password')} required />
    <div class='flex justify-end gap-2'>
      <Button onclick={() => resetting = false}>{t('admins.cancel')}</Button>
      <Button variant='primary' type='submit' disabled={busy}>{t('admins.reset_submit')}</Button>
    </div>
  </form>
</Modal>
<Dialog
  bind:open={deleting}
  title={t('admins.delete_label', { email: admin.email })}
  description={t('admins.delete_warning')}
  confirmLabel={t('admins.delete_confirm')}
  cancelLabel={t('admins.cancel')}
  {busy}
  onconfirm={ondelete}
/>
