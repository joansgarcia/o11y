<script lang='ts'>
  import type { Snippet } from 'svelte'
  import type { APIError } from '#lib/api.ts'
  import { resolve } from '$app/paths'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import LocaleSelect from '#lib/components/LocaleSelect.svelte'
  import { errorMessage, t } from '#lib/i18n/locale.svelte.ts'
  import { failWith, isSignedOut, leave } from '#lib/session.ts'

  const { children }: { children: Snippet } = $props()

  let version = $state<string>()
  let error = $state.raw<APIError>()

  const fail = failWith(err => error = err)

  async function signOut() {
    try {
      await request('POST', '/api/logout')
    }
    catch (err) {
      if (!isSignedOut(err)) {
        error = err as APIError
        return
      }
    }
    await leave()
  }

  onMount(() => {
    request<{ version: string }>('GET', '/api/version')
      .then(instance => version = instance.version)
      .catch(fail)
  })
</script>

<header class='header'>
  <strong>o11y</strong>
  <nav>
    <a href={resolve('/(app)')}>{t('nav.home')}</a>
    <a href={resolve('/(app)/issues')}>{t('nav.issues')}</a>
    <a href={resolve('/(app)/projects')}>{t('nav.projects')}</a>
    <a href={resolve('/(app)/admins')}>{t('nav.admins')}</a>
  </nav>
  {#if version}
    <span class='version'>{t('header.version', { version })}</span>
  {/if}
  <LocaleSelect />
  <button type='button' onclick={signOut}>{t('auth.sign_out')}</button>
</header>
<main>
  {#if error}
    <p role='alert'>{errorMessage(error.code)}</p>
  {/if}
  {@render children()}
</main>
