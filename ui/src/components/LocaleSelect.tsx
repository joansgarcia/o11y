import type { Locale } from '../i18n'
import { For } from 'solid-js'
import { locale, locales, setLocale, t } from '../i18n'

export function LocaleSelect() {
  return (
    <label class="locale">
      {t('locale.label')}
      <select value={locale()} onChange={event => setLocale(event.currentTarget.value as Locale)}>
        <For each={Object.entries(locales)}>
          {([value, name]) => <option value={value}>{name}</option>}
        </For>
      </select>
    </label>
  )
}
