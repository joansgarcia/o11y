<script lang='ts'>
  import type { APIError } from '../api'
  import { Alert, Button, Input, PasswordInput } from '#lib/components/ui/index.ts'
  import { errorMessage, fieldErrorMessage, t } from '../i18n/locale.svelte'

  interface Props {
    submit: string
    passwordAutocomplete: 'current-password' | 'new-password'
    onsubmit: (email: string, password: string) => Promise<void>
  }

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

<form class='flex flex-col gap-4' onsubmit={send} novalidate>
  <Input name='email' label={t('auth.email')} type='email' autocomplete='username' error={fieldError('email')} required />
  <PasswordInput name='password' label={t('auth.password')} autocomplete={passwordAutocomplete} error={fieldError('password')} required />
  {#if error}
    <Alert>{errorMessage(error.code)}</Alert>
  {/if}
  <Button variant='primary' type='submit' class='justify-center' disabled={busy}>{submit}</Button>
</form>
