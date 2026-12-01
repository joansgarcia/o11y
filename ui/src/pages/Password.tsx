import type { APIError } from '../api'
import { useNavigate } from '@solidjs/router'
import { createSignal, Show } from 'solid-js'
import { request } from '../api'
import { Field } from '../components/Field'
import { LocaleSelect } from '../components/LocaleSelect'
import { errorMessage, fieldErrorMessage, t } from '../i18n'

// Password changes the password of an Admin from the login, without a
// session: it asks for the email and the current password, as the login
// does. The server ends every session of the Admin, so a change sends the
// Admin back to the login.
export function Password() {
  const navigate = useNavigate()
  const [error, setError] = createSignal<APIError>()
  const [busy, setBusy] = createSignal(false)

  const fieldError = (field: string) => {
    const found = error()?.details.find(detail => detail.field === field)
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  }

  const submit = async (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    setBusy(true)
    setError(undefined)
    try {
      await request('POST', '/api/password', {
        email: String(form.get('email') ?? ''),
        current_password: String(form.get('current_password') ?? ''),
        password: String(form.get('password') ?? ''),
      })
      navigate('/login', { replace: true })
    }
    catch (err) {
      setError(err as APIError)
    }
    finally {
      setBusy(false)
    }
  }

  return (
    <main class="auth">
      <LocaleSelect />
      <h1>{t('password.title')}</h1>
      <p>{t('password.intro')}</p>
      <form onSubmit={submit} novalidate>
        <Field name="email" label={t('auth.email')} type="email" autocomplete="username" error={fieldError('email')} />
        <Field name="current_password" label={t('password.current')} type="password" autocomplete="current-password" error={fieldError('current_password')} />
        <Field name="password" label={t('password.new')} type="password" autocomplete="new-password" error={fieldError('password')} />
        <Show when={error()}>
          {err => (
            <p role="alert">
              {err().code === 'invalid_credentials'
                ? t('password.invalid_credentials')
                : errorMessage(err().code)}
            </p>
          )}
        </Show>
        <button type="submit" disabled={busy()}>{t('password.submit')}</button>
      </form>
      <a href="/login">{t('password.back')}</a>
    </main>
  )
}
