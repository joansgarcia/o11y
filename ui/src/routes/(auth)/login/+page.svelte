<script lang='ts'>
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { APIError, request } from '#lib/api.ts'
  import Credentials from '#lib/components/Credentials.svelte'
  import { Link } from '#lib/components/ui/index.ts'
  import { handOverSignIn } from '#lib/handover.ts'
  import { t } from '#lib/i18n/locale.svelte.ts'

  async function signIn(email: string, password: string) {
    try {
      await request('POST', '/api/login', { email, password })
    }
    catch (err) {
      if (!(err instanceof APIError && err.code === 'password_change_required'))
        throw err
      handOverSignIn({ email, password })
      await goto(resolve('/(auth)/password'))
      return
    }
    await goto(resolve('/(app)'), { replace: true })
  }
</script>

<h1>{t('auth.sign_in_title')}</h1>
<Credentials submit={t('auth.sign_in')} passwordAutocomplete='current-password' onsubmit={signIn} />
<p class='text-ink-muted'><Link href={resolve('/(auth)/password')}>{t('password.link')}</Link></p>
