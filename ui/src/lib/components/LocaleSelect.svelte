<script lang='ts'>
  import type { Locale } from '../i18n/index'
  import { locales } from '../i18n/index'
  import { Select } from '#lib/components/ui/index.ts'
  import { locale, setLocale, t } from '../i18n/locale.svelte'
</script>

<label>
  <span class='sr-only'>{t('locale.label')}</span>
  <Select value={locale()} onchange={event => setLocale(event.currentTarget.value as Locale)}>
    {#each Object.entries(locales) as [value, name] (value)}
      <option {value}>{name}</option>
    {/each}
  </Select>
</label>
