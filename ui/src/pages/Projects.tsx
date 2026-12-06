import type { APIError, KeyItem, ProjectItem } from '../api'
import { useNavigate } from '@solidjs/router'
import { createSignal, For, onSettled, Show } from 'solid-js'
import { request } from '../api'
import { Field } from '../components/Field'
import { Layout } from '../components/Layout'
import { errorMessage, fieldErrorMessage, t } from '../i18n'
import { handOverKey } from '../lib/handover'
import { useFail } from '../session'

export function Projects() {
  const navigate = useNavigate()
  const [projects, setProjects] = createSignal<ProjectItem[]>()
  const [error, setError] = createSignal<APIError>()
  const [busy, setBusy] = createSignal(false)
  const fail = useFail(setError)

  const fieldError = (field: string) => {
    const found = error()?.details.find(detail => detail.field === field)
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  }

  onSettled(() => {
    request<{ projects: ProjectItem[] }>('GET', '/api/projects')
      .then(list => setProjects(list.projects))
      .catch(fail)
  })

  const create = async (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    setBusy(true)
    setError(undefined)
    try {
      const created = await request<{ project: ProjectItem, key: KeyItem }>('POST', '/api/projects', {
        name: String(form.get('name') ?? ''),
        slug: String(form.get('slug') ?? ''),
      })
      handOverKey(created.key)
      navigate(`/projects/${created.project.id}`)
    }
    catch (err) {
      fail(err)
    }
    finally {
      setBusy(false)
    }
  }

  return (
    <Layout>
      <h1>{t('projects.title')}</h1>
      <Show when={projects()}>
        {list => (
          <ul class="projects">
            <For each={list()} fallback={<li class="empty">{t('projects.empty')}</li>}>
              {project => (
                <li>
                  <a href={`/projects/${project.id}`}>{project.name}</a>
                  {' '}
                  <code>{project.slug}</code>
                </li>
              )}
            </For>
          </ul>
        )}
      </Show>
      <h2>{t('projects.new')}</h2>
      <form onSubmit={create} novalidate>
        <Field name="name" label={t('projects.name')} type="text" autocomplete="off" error={fieldError('name')} />
        <Field name="slug" label={t('projects.slug')} type="text" autocomplete="off" error={fieldError('slug')} />
        <Show when={error()}>
          {err => <p role="alert">{errorMessage(err().code)}</p>}
        </Show>
        <button type="submit" disabled={busy()}>{t('projects.create')}</button>
      </form>
    </Layout>
  )
}
