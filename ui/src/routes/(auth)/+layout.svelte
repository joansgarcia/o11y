<script lang='ts'>
  import type { Snippet } from 'svelte'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import LocaleSelect from '#lib/components/LocaleSelect.svelte'
  import Logo from '#lib/components/Logo.svelte'
  import { t } from '#lib/i18n/locale.svelte.ts'

  const { children }: { children: Snippet } = $props()

  let version = $state<string>()

  onMount(() => {
    request<{ version: string }>('GET', '/api/version')
      .then(instance => version = instance.version)
      .catch(() => {})
  })
</script>

<div class='auth flex min-h-dvh flex-col'>
  <header class='flex justify-end px-6 pt-6'>
    <LocaleSelect />
  </header>
  <main class='flex flex-1 justify-center px-6 pt-[10vh] pb-10'>
    <div class='flex w-full max-w-auth flex-col gap-5'>
      <Logo size='hero' />
      <p class='text-ink-muted'>{t('auth.tagline')}</p>
      {@render children()}
    </div>
  </main>
  <footer class='flex h-12 items-center justify-between gap-4 border-t border-line px-6 text-sm text-ink-muted'>
    <span class='font-mono'>{version
      ? t('header.version', { version })
      : ''}</span>
    <span>{t('auth.self_hosted')}</span>
  </footer>
</div>
