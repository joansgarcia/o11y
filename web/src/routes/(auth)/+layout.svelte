<script lang='ts'>
  import type { Snippet } from 'svelte'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import LocaleSelect from '#lib/components/LocaleSelect.svelte'
  import Logo from '#lib/components/Logo.svelte'
  import { t } from '#lib/i18n/locale.svelte.ts'

  const { children }: { children: Snippet } = $props()

  let version = $state<string>()

  const flow = [
    { term: 'Event', text: 'auth.flow_event' },
    { term: 'Issue', text: 'auth.flow_issue' },
    { term: 'Regression', text: 'auth.flow_regression' },
  ] as const

  onMount(() => {
    request<{ version: string }>('GET', '/api/version')
      .then(instance => version = instance.version)
      .catch(() => {})
  })
</script>

<div class='auth grid min-h-dvh lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]'>
  <div class='flex min-h-dvh flex-col'>
    <header class='flex items-center justify-between px-6 pt-6 lg:px-12'>
      <Logo size='hero' />
      <LocaleSelect />
    </header>
    <main class='flex flex-1 items-center justify-center px-6 py-10 lg:px-12'>
      <div class='flex w-full max-w-auth flex-col gap-6'>
        {@render children()}
        <p class='text-ink-muted lg:hidden'>{t('auth.tagline')}</p>
      </div>
    </main>
    <footer class='flex h-12 items-center justify-between gap-4 border-t border-line px-6 text-sm text-ink-muted lg:px-12'>
      <span class='font-mono'>{version
        ? t('header.version', { version })
        : ''}</span>
      <span>{t('auth.self_hosted')}</span>
    </footer>
  </div>
  <aside class='hidden flex-col justify-center gap-12 border-l border-line bg-sunken px-16 py-12 lg:flex' aria-hidden='true'>
    <p class='max-w-[18ch] text-display font-medium text-balance'>{t('auth.tagline')}</p>
    <ol class='flex max-w-xl flex-col border-y border-line'>
      {#each flow as step, index (step.term)}
        <li class='flex gap-6 border-line py-5 {index > 0
          ? 'border-t'
          : ''}'>
          <span class='w-28 shrink-0 font-medium'>{step.term}</span>
          <span>{t(step.text)}</span>
        </li>
      {/each}
    </ol>
  </aside>
</div>
