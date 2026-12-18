<script lang='ts'>
  import type { Snippet } from 'svelte'
  import type { APIError } from '#lib/api.ts'
  import { resolve } from '$app/paths'
  import { page } from '$app/state'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import LocaleSelect from '#lib/components/LocaleSelect.svelte'
  import Logo from '#lib/components/Logo.svelte'
  import ThemeToggle from '#lib/components/ThemeToggle.svelte'
  import { Button } from '#lib/components/ui/index.ts'
  import { errorMessage, t } from '#lib/i18n/locale.svelte.ts'
  import { failWith, isSignedOut, leave } from '#lib/session.ts'

  const { children }: { children: Snippet } = $props()

  let version = $state<string>()
  let error = $state.raw<APIError>()

  const fail = failWith(err => error = err)

  const linkClass = 'inline-flex h-control items-center rounded-control px-3 font-medium text-ink-muted no-underline hover:bg-sunken hover:text-ink aria-[current=page]:bg-ink aria-[current=page]:text-ink-inverse'

  function isCurrent(href: string): 'page' | undefined {
    const path = page.url.pathname
    const current = href === resolve('/(app)')
      ? path === href
      : path.startsWith(href)
    return current
      ? 'page'
      : undefined
  }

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

<header class='sticky top-0 z-10 border-b border-line bg-panel'>
  <div class='mx-auto flex max-w-page flex-wrap items-center gap-x-6 gap-y-1 px-6 py-2 sm:h-bar sm:flex-nowrap sm:py-0'>
    <Logo />
    <nav class='order-last -mx-3 flex w-full items-center gap-2 overflow-x-auto sm:order-0 sm:mx-0 sm:w-auto'>
      <a href={resolve('/(app)')} aria-current={isCurrent(resolve('/(app)'))} class={linkClass}>{t('nav.home')}</a>
      <a href={resolve('/(app)/issues')} aria-current={isCurrent(resolve('/(app)/issues'))} class={linkClass}>{t('nav.issues')}</a>
      <a href={resolve('/(app)/projects')} aria-current={isCurrent(resolve('/(app)/projects'))} class={linkClass}>{t('nav.projects')}</a>
      <a href={resolve('/(app)/admins')} aria-current={isCurrent(resolve('/(app)/admins'))} class={linkClass}>{t('nav.admins')}</a>
    </nav>
    <div class='ml-auto flex items-center gap-3'>
      {#if version}
        <span class='hidden font-mono text-sm text-ink-muted lg:inline'>{t('header.version', { version })}</span>
      {/if}
      <LocaleSelect />
      <ThemeToggle />
      <Button onclick={signOut}>{t('auth.sign_out')}</Button>
    </div>
  </div>
</header>
<main class='mx-auto max-w-page px-6 py-6'>
  {#if error}
    <p role='alert' class='mb-4'>{errorMessage(error.code)}</p>
  {/if}
  {@render children()}
</main>
