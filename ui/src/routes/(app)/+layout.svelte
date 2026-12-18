<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { APIError } from '#lib/api.ts'
  import { resolve } from '$app/paths'
  import { page } from '$app/state'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import Band from '#lib/components/Band.svelte'
  import LocaleSelect from '#lib/components/LocaleSelect.svelte'
  import Logo from '#lib/components/Logo.svelte'
  import ThemeToggle from '#lib/components/ThemeToggle.svelte'
  import { Alert, Button, Nav, NavLink } from '#lib/components/ui/index.ts'
  import { errorMessage, t } from '#lib/i18n/locale.svelte.ts'
  import { failWith, isSignedOut, leave } from '#lib/session.ts'

  const links = [
    {
      href: resolve('/(app)/issues'),
      label: 'nav.issues',
    },
    {
      href: resolve('/(app)/projects'),
      label: 'nav.projects',
    },
    {
      href: resolve('/(app)/admins'),
      label: 'nav.admins',
    },
  ] as const

  const { children }: { children: Snippet } = $props()

  let version = $state<string>()
  let error = $state.raw<APIError>()

  const fail = failWith((err) => (error = err))

  const focused = $derived(
    page.route.id === '/(app)/issues/[id]' ||
      page.route.id === '/(app)/projects/[id]',
  )

  function isCurrent(href: string): boolean {
    return page.url.pathname.startsWith(href)
  }

  async function signOut() {
    try {
      await request('POST', '/api/logout')
    } catch (err) {
      if (!isSignedOut(err)) {
        error = err as APIError
        return
      }
    }
    await leave()
  }

  onMount(() => {
    request<{ version: string }>('GET', '/api/version')
      .then((instance) => (version = instance.version))
      .catch(fail)
  })
</script>

{#if !focused}
  <header class="sticky top-0 z-10 border-b border-line bg-panel">
    <div
      class="mx-auto flex max-w-page flex-wrap items-center gap-x-6 gap-y-1 px-6 py-2 sm:h-bar sm:flex-nowrap sm:py-0"
    >
      <Logo />
      <Nav class="order-last -mx-3 w-full sm:order-0 sm:mx-0 sm:w-auto">
        {#each links as link (link.href)}
          <NavLink href={link.href} current={isCurrent(link.href)}>
            {t(link.label)}
          </NavLink>
        {/each}
      </Nav>
      <div class="ml-auto flex items-center gap-3">
        {#if version}
          <span class="hidden font-mono text-sm text-ink-muted lg:inline">
            {t('header.version', { version })}
          </span>
        {/if}
        <LocaleSelect />
        <ThemeToggle />
        <Button
          size="icon"
          onclick={signOut}
          aria-label={t('auth.sign_out')}
          title={t('auth.sign_out')}
        >
          <span
            aria-hidden="true"
            class="icon size-5"
            style:--icon="url(/assets/icons/logout.svg)"
          ></span>
        </Button>
      </div>
    </div>
  </header>
{/if}

<main>
  {#if error}
    <Band><Alert class="w-full">{errorMessage(error.code)}</Alert></Band>
  {/if}
  {@render children()}
</main>
