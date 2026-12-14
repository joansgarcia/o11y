<script lang='ts'>
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { page } from '$app/state'
  import { request } from '#lib/api.ts'
  import Credentials from '#lib/components/Credentials.svelte'
  import { t } from '#lib/i18n/locale.svelte.ts'

  const token = $derived(page.url.searchParams.get('token') ?? '')

  async function create(email: string, password: string) {
    await request('POST', '/api/bootstrap', { token, email, password })
    await goto(resolve('/(auth)/login'), { replace: true })
  }
</script>

<h1>{t('bootstrap.title')}</h1>
{#if token}
  <p>{t('bootstrap.intro')}</p>
  <Credentials submit={t('bootstrap.submit')} passwordAutocomplete='new-password' onsubmit={create} />
{:else}
  <p>{t('bootstrap.missing_token')}</p>
{/if}
