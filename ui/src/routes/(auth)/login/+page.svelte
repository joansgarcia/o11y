<script lang='ts'>
  import type { SignIn } from '#lib/handover.ts'
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { APIError, request } from '#lib/api.ts'
  import ChangePasswordForm from '#lib/components/ChangePasswordForm.svelte'
  import Credentials from '#lib/components/Credentials.svelte'
  import { t } from '#lib/i18n/locale.svelte.ts'

  let changing = $state(false)
  let temporary = $state.raw<SignIn>()

  const link = 'self-start underline decoration-ink-muted underline-offset-[3px] transition-colors hover:decoration-ink'

  async function signIn(email: string, password: string) {
    try {
      await request('POST', '/api/login', { email, password })
    }
    catch (err) {
      if (!(err instanceof APIError && err.code === 'password_change_required'))
        throw err
      temporary = { email, password }
      changing = true
      return
    }
    await goto(resolve('/(app)/issues'), { replace: true })
  }

  function backToSignIn() {
    temporary = undefined
    changing = false
  }

  function backToSignIn() {
    temporary = undefined
    changing = false
  }
</script>

{#key changing}
  <div class='swap flex flex-col gap-6'>
    {#if changing}
      <ChangePasswordForm {temporary} ondone={backToSignIn} />
      <p class='text-ink-muted'><button type='button' class={link} onclick={backToSignIn}>{t('password.back')}</button></p>
    {:else}
      <h1 class='text-headline font-medium'>{t('auth.sign_in_title')}</h1>
      <Credentials submit={t('auth.sign_in')} passwordAutocomplete='current-password' onsubmit={signIn} />
      <p class='text-ink-muted'><button type='button' class={link} onclick={() => changing = true}>{t('password.link')}</button></p>
    {/if}
  </div>
{/key}

<style>
  .swap {
    animation: swap 200ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  @keyframes swap {
    from {
      opacity: 0;
      transform: translateY(6px);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .swap {
      animation: none;
    }
  }
</style>
