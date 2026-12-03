import type { APIError, IssueItem } from '../api'
import { createSignal, For, onSettled, Show } from 'solid-js'
import { request } from '../api'
import { Layout } from '../components/Layout'
import { errorMessage, t, tp } from '../i18n'
import { useFail } from '../session'

export function Issues() {
  const [issues, setIssues] = createSignal<IssueItem[]>()
  const [error, setError] = createSignal<APIError>()
  const fail = useFail(setError)

  // A plain async load writes the list, never a createMemo(async): the
  // Realtime stream will upsert into it too (ADR 0003).
  onSettled(() => {
    request<{ issues: IssueItem[] }>('GET', '/api/issues')
      .then(list => setIssues(list.issues))
      .catch(fail)
  })

  return (
    <Layout>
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
    </Layout>
  )
}
