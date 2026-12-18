<script lang='ts'>
  import type { APIError } from '#lib/api.ts'
  import type { SignIn } from '#lib/handover.ts'
  import { request } from '#lib/api.ts'
  import { Alert, Button, Input, PasswordInput } from '#lib/components/ui/index.ts'
  import { errorMessage, fieldErrorMessage, t } from '#lib/i18n/locale.svelte.ts'

  interface Props {
    temporary?: SignIn | undefined
    ondone: () => void
  }

  const { temporary, ondone }: Props = $props()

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
      ondone()
    }
    catch (err) {
      error = err as APIError
    }
    finally {
      busy = false
    }
  }
</script>

<h1 class='text-headline font-medium'>{t('password.title')}</h1>
<p class='text-ink-muted'>{temporary
  ? t('password.temporary')
  : t('password.intro')}</p>
<form class='flex flex-col gap-4' onsubmit={submit} novalidate>
  <Input name='email' label={t('auth.email')} type='email' autocomplete='username' value={temporary?.email ?? ''} error={fieldError('email')} required />
  <PasswordInput name='current_password' label={t('password.current')} autocomplete='current-password' value={temporary?.password ?? ''} error={fieldError('current_password')} required />
  <PasswordInput name='password' label={t('password.new')} autocomplete='new-password' error={fieldError('password')} required />
  {#if error}
    <Alert>
      {error.code === 'invalid_credentials'
        ? t('password.invalid_credentials')
        : errorMessage(error.code)}
    </Alert>
  {/if}
  <Button variant='primary' type='submit' class='justify-center' disabled={busy}>{t('password.submit')}</Button>
</form>
