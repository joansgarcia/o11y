import type { APIError, IssueItem, ProjectItem } from '../api'
import { createSignal, onSettled, Show } from 'solid-js'
import { request } from '../api'
import { Layout } from '../components/Layout'
import { errorMessage, t, tp } from '../i18n'
import { useFail } from '../session'

interface Summary {
  email: string
  projects: number
  openIssues: number
}

export function Home() {
  const [summary, setSummary] = createSignal<Summary>()
  const [error, setError] = createSignal<APIError>()
  const fail = useFail(setError)

  onSettled(() => {
    Promise.all([
      request<{ admin: { email: string } }>('GET', '/api/session'),
      request<{ projects: ProjectItem[] }>('GET', '/api/projects'),
      request<{ issues: IssueItem[] }>('GET', '/api/issues'),
    ])
      .then(([session, list, issues]) => setSummary({
        email: session.admin.email,
        projects: list.projects.length,
        openIssues: issues.issues.filter(issue => issue.status === 'open').length,
      }))
      .catch(fail)
  })

  return (
    <Layout>
      <h1>{t('home.title')}</h1>
      <Show when={error()}>
        {err => <p role="alert">{errorMessage(err().code)}</p>}
      </Show>
      <Show when={summary()}>
        {s => (
          <>
            <p>{t('home.signed_in', { email: s().email })}</p>
            <Show
              when={s().projects > 0}
              fallback={<p><a href="/projects">{t('home.first_project')}</a></p>}
            >
              <ul class="summary">
                <li><a href="/projects">{tp('home.projects', s().projects)}</a></li>
                <li><a href="/issues">{tp('home.open_issues', s().openIssues)}</a></li>
              </ul>
            </Show>
          </>
        )}
      </Show>
    </Layout>
  )
}
