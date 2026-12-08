<script lang='ts'>
  import type { APIError } from '#lib/api.ts'
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { request } from '#lib/api.ts'
  import Field from '#lib/components/Field.svelte'
  import { takeSignIn } from '#lib/handover.ts'
  import { errorMessage, fieldErrorMessage, t } from '#lib/i18n/locale.svelte.ts'

  // The page changes the password of an Admin from the login, without a
  // session: it asks for the email and the current password, as the login
  // does. The server ends every session of the Admin, so a change sends the
  // Admin back to the login. After a sign-in with a temporary password, it
  // comes filled with that sign-in.
  const temporary = takeSignIn()

  let error = $state.raw<APIError>()
  let busy = $state(false)

  function fieldError(field: string): string | undefined {
    const found = error?.details.find(detail => detail.field === field)
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  }

  async function submit(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    busy = true
    error = undefined
    try {
      await request('POST', '/api/password', {
        email: String(form.get('email') ?? ''),
        current_password: String(form.get('current_password') ?? ''),
        password: String(form.get('password') ?? ''),
      })
      await goto(resolve('/(auth)/login'), { replace: true })
    }
    catch (err) {
      error = err as APIError
    }
    finally {
      busy = false
    }
  }
</script>

<h1>{t('password.title')}</h1>
<p>{temporary
  ? t('password.temporary')
  : t('password.intro')}</p>
<form onsubmit={submit} novalidate>
  <Field name='email' label={t('auth.email')} type='email' autocomplete='username' value={temporary?.email ?? ''} error={fieldError('email')} />
  <Field name='current_password' label={t('password.current')} type='password' autocomplete='current-password' value={temporary?.password ?? ''} error={fieldError('current_password')} />
  <Field name='password' label={t('password.new')} type='password' autocomplete='new-password' error={fieldError('password')} />
  {#if error}
    <p role='alert'>
      {error.code === 'invalid_credentials'
        ? t('password.invalid_credentials')
        : errorMessage(error.code)}
    </p>
  {/if}
  <button type='submit' disabled={busy}>{t('password.submit')}</button>
</form>
<a href={resolve('/(auth)/login')}>{t('password.back')}</a>
