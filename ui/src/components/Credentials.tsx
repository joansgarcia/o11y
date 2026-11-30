import type { APIError } from '../api'
import { createSignal, Show } from 'solid-js'
import { errorMessage, fieldErrorMessage, t } from '../i18n'
import { Field } from './Field'

export interface CredentialsProps {
  submit: string
  // passwordAutocomplete is "current-password" to sign in, "new-password"
  // to create an Admin.
  passwordAutocomplete: string
  onSubmit: (email: string, password: string) => Promise<void>
}

// Credentials is the email and password form of the login and the
// bootstrap. It shows an APIError that onSubmit throws: its code above the
// button and the error of each field next to it.
export function Credentials(props: CredentialsProps) {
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
      await props.onSubmit(String(form.get('email') ?? ''), String(form.get('password') ?? ''))
    }
    catch (err) {
      setError(err as APIError)
    }
    finally {
      setBusy(false)
    }
  }

  return (
    <form onSubmit={submit} novalidate>
      <Field name="email" label={t('auth.email')} type="email" autocomplete="username" error={fieldError('email')} />
      <Field name="password" label={t('auth.password')} type="password" autocomplete={props.passwordAutocomplete} error={fieldError('password')} />
      <Show when={error()}>
        {err => <p role="alert">{errorMessage(err().code)}</p>}
      </Show>
      <button type="submit" disabled={busy()}>{props.submit}</button>
    </form>
  )
}
