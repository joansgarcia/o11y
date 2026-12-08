<script lang='ts'>
  import type { APIError } from '../api'
  import { errorMessage, fieldErrorMessage, t } from '../i18n/locale.svelte'
  import Field from './Field.svelte'

  interface Props {
    submit: string
    // passwordAutocomplete is "current-password" to sign in, "new-password"
    // to create an Admin.
    passwordAutocomplete: 'current-password' | 'new-password'
    onsubmit: (email: string, password: string) => Promise<void>
  }

  // Credentials is the email and password form of the login and the
  // bootstrap. It shows an APIError that onsubmit throws: its code above the
  // button and the error of each field next to it.
  const { submit, passwordAutocomplete, onsubmit }: Props = $props()

  let error = $state.raw<APIError>()
  let busy = $state(false)

  function fieldError(field: string): string | undefined {
    const found = error?.details.find(detail => detail.field === field)
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  }

  async function send(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    busy = true
    error = undefined
    try {
      await onsubmit(String(form.get('email') ?? ''), String(form.get('password') ?? ''))
    }
    catch (err) {
      error = err as APIError
    }
    finally {
      busy = false
    }
  }
</script>

<form onsubmit={send} novalidate>
  <Field name='email' label={t('auth.email')} type='email' autocomplete='username' error={fieldError('email')} />
  <Field name='password' label={t('auth.password')} type='password' autocomplete={passwordAutocomplete} error={fieldError('password')} />
  {#if error}
    <p role='alert'>{errorMessage(error.code)}</p>
  {/if}
  <button type='submit' disabled={busy}>{submit}</button>
</form>
