import type { ParentProps } from 'solid-js'
import { useNavigate } from '@solidjs/router'
import { createSignal, onSettled, Show } from 'solid-js'
import { APIError, request } from '../api'
import { errorMessage, t } from '../i18n'
import { useFail } from '../session'
import { LocaleSelect } from './LocaleSelect'

export function Layout(props: ParentProps) {
  const navigate = useNavigate()
  const [version, setVersion] = createSignal<string>()
  const [error, setError] = createSignal<APIError>()
  const fail = useFail(setError)

  onSettled(() => {
    request<{ version: string }>('GET', '/api/version')
      .then(instance => setVersion(instance.version))
      .catch(fail)
  })

  const signOut = async () => {
    try {
      await request('POST', '/api/logout')
    }
    catch (err) {
      if (!(err instanceof APIError && err.status === 401)) {
        setError(err as APIError)
        return
      }
    }
    navigate('/login', { replace: true })
  }

  return (
    <>
      <header class="header">
        <strong>Trace</strong>
        <nav>
          <a href="/">{t('nav.home')}</a>
          <a href="/issues">{t('nav.issues')}</a>
          <a href="/projects">{t('nav.projects')}</a>
          <a href="/admins">{t('nav.admins')}</a>
        </nav>
        <Show when={version()}>
          {v => (
            <span class="version">
              {t('header.version', {
                version: v(),
              })}
            </span>
          )}
        </Show>
        <LocaleSelect />
        <button type="button" onClick={signOut}>{t('auth.sign_out')}</button>
      </header>
      <main>
        <Show when={error()}>
          {err => <p role="alert">{errorMessage(err().code)}</p>}
        </Show>
        {props.children}
      </main>
    </>
  )
}
