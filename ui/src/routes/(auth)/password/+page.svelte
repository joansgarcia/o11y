<script lang='ts'>
  import type { APIError } from '#lib/api.ts'
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { request } from '#lib/api.ts'
  import { Button, Input } from '#lib/components/ui/index.ts'
  import { takeSignIn } from '#lib/handover.ts'
  import { errorMessage, fieldErrorMessage, t } from '#lib/i18n/locale.svelte.ts'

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
  <Input name='email' label={t('auth.email')} type='email' autocomplete='username' value={temporary?.email ?? ''} error={fieldError('email')} required />
  <Input name='current_password' label={t('password.current')} type='password' autocomplete='current-password' value={temporary?.password ?? ''} error={fieldError('current_password')} required />
  <Input name='password' label={t('password.new')} type='password' autocomplete='new-password' error={fieldError('password')} required />
  {#if error}
    <p role='alert'>
      {error.code === 'invalid_credentials'
        ? t('password.invalid_credentials')
        : errorMessage(error.code)}
    </p>
  {/if}
  <Button variant='primary' type='submit' disabled={busy}>{t('password.submit')}</Button>
</form>
<a href={resolve('/(auth)/login')}>{t('password.back')}</a>
