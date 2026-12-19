<script lang='ts'>
  import type { Locale } from '../i18n/index'
  import { Select } from '#lib/components/ui/index.ts'
  import { locales } from '../i18n/index'
  import { locale, setLocale, t } from '../i18n/locale.svelte'

  const options = Object.entries(locales).map(([value, label]) => ({ value, label }))
</script>

<label>
  <span class='sr-only'>{t('locale.label')}</span>
  <Select value={locale()} items={options} onValueChange={value => setLocale(value as Locale)} />
</label>
