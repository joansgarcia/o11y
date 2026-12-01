import type { IssueItem } from '../api'
import { useNavigate } from '@solidjs/router'
import { createSignal, For, onSettled, Show } from 'solid-js'
import { APIError, request } from '../api'
import { LocaleSelect } from '../components/LocaleSelect'
import { errorMessage, t, tp } from '../i18n'

export function Issues() {
  const navigate = useNavigate()
  const [issues, setIssues] = createSignal<IssueItem[]>()
  const [version, setVersion] = createSignal<string>()
  const [error, setError] = createSignal<APIError>()

  // A plain async load writes the list, never a createMemo(async): the
  // Realtime stream will upsert into it too (ADR 0003).
  const load = async () => {
    try {
      const [list, instance] = await Promise.all([
        request<{ issues: IssueItem[] }>('GET', '/api/issues'),
        request<{ version: string }>('GET', '/api/version'),
      ])
      setIssues(list.issues)
      setVersion(instance.version)
    }
    catch (err) {
      if (err instanceof APIError && err.status === 401) {
        navigate('/login', { replace: true })
        return
      }
      setError(err as APIError)
    }
  }
  onSettled(() => {
    load()
  })

  const signOut = async () => {
    try {
      await request('POST', '/api/logout')
    }
    catch (err) {
      // A session that already ended is signed out too.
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
        <h1>{t('issues.title')}</h1>
        <Show when={error()}>
          {err => <p role="alert">{errorMessage(err().code)}</p>}
        </Show>
        <Show when={issues()}>
          {list => (
            <>
              <p>{tp('issues.count', list().length)}</p>
              <ul class="issues">
                <For each={list()} fallback={<li class="empty">{t('issues.empty')}</li>}>
                  {issue => <li>{issue.title}</li>}
                </For>
              </ul>
            </>
          )}
        </Show>
      </main>
    </>
  )
}
