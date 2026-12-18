<script lang='ts'>
  import type { Snippet } from 'svelte'
  import { t, useDetectedLocale } from '#lib/i18n/locale.svelte.ts'
  import { useDetectedTheme } from '#lib/theme.svelte.ts'
  import '#lib/assets/css/main.css'

  const { children }: { children: Snippet } = $props()

  useDetectedLocale()
  useDetectedTheme()
</script>

<svelte:head>
  <title>{t('app.title')}</title>
</svelte:head>

{@render children()}
