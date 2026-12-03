import type { AdminItem } from '../api'
import { createSignal, Match, Show, Switch } from 'solid-js'
import { locale, t } from '../i18n'
import { Field } from './Field'

export interface AdminRowProps {
  admin: AdminItem
  // self is true on the row of the signed-in Admin, who changes their own
  // password from the login instead.
  self: boolean
  busy: boolean
  fieldError: (field: string) => string | undefined
  onUpdate: (email: string, name: string) => Promise<boolean>
  onResetPassword: (password: string) => Promise<boolean>
  onDelete: () => Promise<void>
}

type Mode = 'view' | 'edit' | 'reset' | 'delete'

export function AdminRow(props: AdminRowProps) {
  const [mode, setMode] = createSignal<Mode>('view')

  const update = async (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    if (await props.onUpdate(String(form.get('email') ?? ''), String(form.get('name') ?? '')))
      setMode('view')
  }

  const reset = async (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault()
    if (await props.onResetPassword(String(new FormData(event.currentTarget).get('password') ?? '')))
      setMode('view')
  }

  return (
    <tr>
      <td>{props.admin.email}</td>
      <td>{props.admin.name}</td>
      <td>{new Intl.DateTimeFormat(locale(), { dateStyle: 'medium' }).format(new Date(props.admin.created_at))}</td>
      <td>
        {props.admin.temporary_password
          ? t('admins.temporary')
          : ''}
      </td>
      <td>
        <Switch>
          <Match when={mode() === 'view'}>
            <button type="button" disabled={props.busy} onClick={() => setMode('edit')} aria-label={t('admins.edit_label', { email: props.admin.email })}>
              {t('admins.edit')}
            </button>
            <Show when={!props.self}>
              <button type="button" disabled={props.busy} onClick={() => setMode('reset')} aria-label={t('admins.reset_label', { email: props.admin.email })}>
                {t('admins.reset')}
              </button>
            </Show>
            <button type="button" disabled={props.busy} onClick={() => setMode('delete')} aria-label={t('admins.delete_label', { email: props.admin.email })}>
              {t('admins.delete')}
            </button>
          </Match>
          <Match when={mode() === 'edit'}>
            <form onSubmit={update} aria-label={t('admins.edit_label', { email: props.admin.email })} novalidate>
              <Field name="email" label={t('auth.email')} type="email" autocomplete="off" value={props.admin.email} error={props.fieldError('email')} />
              <Field name="name" label={t('admins.name_optional')} type="text" autocomplete="off" value={props.admin.name} optional error={props.fieldError('name')} />
              <button type="submit" disabled={props.busy}>{t('admins.save')}</button>
              <button type="button" onClick={() => setMode('view')}>{t('admins.cancel')}</button>
            </form>
          </Match>
          <Match when={mode() === 'reset'}>
            <form onSubmit={reset} aria-label={t('admins.reset_label', { email: props.admin.email })} novalidate>
              <p class="warning">{t('admins.reset_warning')}</p>
              <Field name="password" label={t('admins.new_temporary')} type="password" autocomplete="new-password" error={props.fieldError('password')} />
              <button type="submit" disabled={props.busy}>{t('admins.reset_submit')}</button>
              <button type="button" onClick={() => setMode('view')}>{t('admins.cancel')}</button>
            </form>
          </Match>
          <Match when={mode() === 'delete'}>
            <p class="warning">{t('admins.delete_warning')}</p>
            <button type="button" disabled={props.busy} onClick={() => props.onDelete()}>{t('admins.delete_confirm')}</button>
            <button type="button" onClick={() => setMode('view')}>{t('admins.cancel')}</button>
          </Match>
        </Switch>
      </td>
    </tr>
  )
}
