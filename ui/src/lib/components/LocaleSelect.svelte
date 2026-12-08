<script lang='ts'>
  import type { Locale } from '../i18n/index'
  import { locales } from '../i18n/index'
  import { locale, setLocale, t } from '../i18n/locale.svelte'
</script>

<label class='locale'>
  {t('locale.label')}
  <select value={locale()} onchange={event => setLocale(event.currentTarget.value as Locale)}>
    {#each Object.entries(locales) as [value, name] (value)}
      <option {value}>{name}</option>
    {/each}
  </select>
</label>
