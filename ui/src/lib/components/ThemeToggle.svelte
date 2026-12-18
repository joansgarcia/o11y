<script lang='ts'>
  import { Button } from '#lib/components/ui/index.ts'
  import { t } from '#lib/i18n/locale.svelte.ts'
  import { theme, toggleTheme } from '#lib/theme.svelte.ts'

  const sunIcon = '/assets/icons/sun.svg'
  const moonIcon = '/assets/icons/moon.svg'
  const dark = $derived(theme() === 'dark')
</script>

<Button size='icon' onclick={toggleTheme} aria-label={dark
  ? t('theme.to_light')
  : t('theme.to_dark')}>
  <span aria-hidden='true' class='icon size-5' style:--icon={`url(${dark ? sunIcon : moonIcon})`}></span>
</Button>
