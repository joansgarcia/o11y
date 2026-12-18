<script lang='ts'>
  import type { AdminItem } from '../api'
  import { Button, Chip, Dialog, Input, PasswordInput } from '#lib/components/ui/index.ts'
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

  type Mode = 'view' | 'edit' | 'reset'

  const { admin, self, busy, fieldError, onupdate, onresetpassword, ondelete }: Props = $props()

  let mode = $state<Mode>('view')
  let deleting = $state(false)

  async function update(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    if (await onupdate(String(form.get('email') ?? ''), String(form.get('name') ?? '')))
      mode = 'view'
  }

  async function reset(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault()
    if (await onresetpassword(String(new FormData(event.currentTarget).get('password') ?? '')))
      mode = 'view'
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
    {#if mode === 'view'}
      <div class='flex flex-wrap gap-2'>
        <Button disabled={busy} onclick={() => mode = 'edit'} aria-label={t('admins.edit_label', { email: admin.email })}>
          {t('admins.edit')}
        </Button>
        {#if !self}
          <Button disabled={busy} onclick={() => mode = 'reset'} aria-label={t('admins.reset_label', { email: admin.email })}>
            {t('admins.reset')}
          </Button>
        {/if}
        <Button variant='danger-outline' disabled={busy} onclick={() => deleting = true} aria-label={t('admins.delete_label', { email: admin.email })}>
          {t('admins.delete')}
        </Button>
      </div>
    {:else if mode === 'edit'}
      <form class='flex flex-col gap-3' onsubmit={update} aria-label={t('admins.edit_label', { email: admin.email })} novalidate>
        <Input name='email' label={t('auth.email')} type='email' autocomplete='off' value={admin.email} error={fieldError('email')} required />
        <Input name='name' label={t('admins.name_optional')} type='text' autocomplete='off' value={admin.name} error={fieldError('name')} />
        <div class='flex gap-2'>
          <Button variant='primary' type='submit' disabled={busy}>{t('admins.save')}</Button>
          <Button onclick={() => mode = 'view'}>{t('admins.cancel')}</Button>
        </div>
      </form>
    {:else if mode === 'reset'}
      <form class='flex flex-col gap-3' onsubmit={reset} aria-label={t('admins.reset_label', { email: admin.email })} novalidate>
        <p>{t('admins.reset_warning')}</p>
        <PasswordInput name='password' label={t('admins.new_temporary')} autocomplete='new-password' error={fieldError('password')} required />
        <div class='flex gap-2'>
          <Button variant='primary' type='submit' disabled={busy}>{t('admins.reset_submit')}</Button>
          <Button onclick={() => mode = 'view'}>{t('admins.cancel')}</Button>
        </div>
      </form>
    {/if}
  </td>
</tr>
<Dialog
  bind:open={deleting}
  title={t('admins.delete_label', { email: admin.email })}
  description={t('admins.delete_warning')}
  confirmLabel={t('admins.delete_confirm')}
  cancelLabel={t('admins.cancel')}
  {busy}
  onconfirm={ondelete}
/>
