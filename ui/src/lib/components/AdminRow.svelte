<script lang='ts'>
  import type { AdminItem } from '../api'
  import { formatDate } from '../format'
  import { t } from '../i18n/locale.svelte'
  import Field from './Field.svelte'

  interface Props {
    admin: AdminItem
    // self is true on the row of the signed-in Admin, who changes their own
    // password from the login instead.
    self: boolean
    busy: boolean
    fieldError: (field: string) => string | undefined
    onupdate: (email: string, name: string) => Promise<boolean>
    onresetpassword: (password: string) => Promise<boolean>
    ondelete: () => Promise<void>
  }

  type Mode = 'view' | 'edit' | 'reset' | 'delete'

  const { admin, self, busy, fieldError, onupdate, onresetpassword, ondelete }: Props = $props()

  let mode = $state<Mode>('view')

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
  <td>{admin.email}</td>
  <td>{admin.name}</td>
  <td>{formatDate(admin.created_at, { dateStyle: 'medium' })}</td>
  <td>{admin.temporary_password
    ? t('admins.temporary')
    : ''}</td>
  <td>
    {#if mode === 'view'}
      <button type='button' disabled={busy} onclick={() => mode = 'edit'} aria-label={t('admins.edit_label', { email: admin.email })}>
        {t('admins.edit')}
      </button>
      {#if !self}
        <button type='button' disabled={busy} onclick={() => mode = 'reset'} aria-label={t('admins.reset_label', { email: admin.email })}>
          {t('admins.reset')}
        </button>
      {/if}
      <button type='button' disabled={busy} onclick={() => mode = 'delete'} aria-label={t('admins.delete_label', { email: admin.email })}>
        {t('admins.delete')}
      </button>
    {:else if mode === 'edit'}
      <form onsubmit={update} aria-label={t('admins.edit_label', { email: admin.email })} novalidate>
        <Field name='email' label={t('auth.email')} type='email' autocomplete='off' value={admin.email} error={fieldError('email')} />
        <Field name='name' label={t('admins.name_optional')} type='text' autocomplete='off' value={admin.name} optional error={fieldError('name')} />
        <button type='submit' disabled={busy}>{t('admins.save')}</button>
        <button type='button' onclick={() => mode = 'view'}>{t('admins.cancel')}</button>
      </form>
    {:else if mode === 'reset'}
      <form onsubmit={reset} aria-label={t('admins.reset_label', { email: admin.email })} novalidate>
        <p class='warning'>{t('admins.reset_warning')}</p>
        <Field name='password' label={t('admins.new_temporary')} type='password' autocomplete='new-password' error={fieldError('password')} />
        <button type='submit' disabled={busy}>{t('admins.reset_submit')}</button>
        <button type='button' onclick={() => mode = 'view'}>{t('admins.cancel')}</button>
      </form>
    {:else}
      <p class='warning'>{t('admins.delete_warning')}</p>
      <button type='button' disabled={busy} onclick={ondelete}>{t('admins.delete_confirm')}</button>
      <button type='button' onclick={() => mode = 'view'}>{t('admins.cancel')}</button>
    {/if}
  </td>
</tr>
