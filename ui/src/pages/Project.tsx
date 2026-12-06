import type { APIError, KeyItem, ProjectItem } from '../api'
import { useNavigate, useParams } from '@solidjs/router'
import { createSignal, For, onSettled, Show } from 'solid-js'
import { request } from '../api'
import { Field } from '../components/Field'
import { KeyRow } from '../components/KeyRow'
import { Layout } from '../components/Layout'
import { errorMessage, fieldErrorMessage, t } from '../i18n'
import { takeKey } from '../lib/handover'
import { useFail } from '../session'

export function Project() {
  const params = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [project, setProject] = createSignal<ProjectItem>()
  const [keys, setKeys] = createSignal<KeyItem[]>()
  const [newKey, setNewKey] = createSignal<KeyItem | undefined>(takeKey())
  const [error, setError] = createSignal<APIError>()
  const [saved, setSaved] = createSignal(false)
  const [slugEdited, setSlugEdited] = createSignal(false)
  const [busy, setBusy] = createSignal(false)
  const [typedSlug, setTypedSlug] = createSignal('')
  const fail = useFail(setError)
  const path = () => `/api/projects/${params.id}`

  const fieldError = (field: string) => {
    const found = error()?.details.find(detail => detail.field === field)
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  }

  onSettled(() => {
    Promise.all([
      request<{ project: ProjectItem }>('GET', path()),
      request<{ keys: KeyItem[] }>('GET', `${path()}/keys`),
    ])
      .then(([found, list]) => {
        setProject(found.project)
        setKeys(list.keys)
      })
      .catch(fail)
  })

  const run = async (action: () => Promise<void>) => {
    setBusy(true)
    setError(undefined)
    setSaved(false)
    try {
      await action()
    }
    catch (err) {
      fail(err)
    }
    finally {
      setBusy(false)
    }
  }

  const save = (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const rate = String(form.get('rate_limit') ?? '').trim()
    return run(async () => {
      const updated = await request<{ project: ProjectItem }>('PUT', path(), {
        name: String(form.get('name') ?? ''),
        slug: String(form.get('slug') ?? ''),
        redaction_terms: String(form.get('redaction_terms') ?? '').split(',').map(term => term.trim()).filter(Boolean),
        rate_limit: rate === ''
          ? null
          : Number(rate),
      })
      setProject(updated.project)
      setSlugEdited(false)
      setSaved(true)
    })
  }

  const watchSlug = (event: InputEvent) => {
    const input = event.target as HTMLInputElement
    if (input.name === 'slug')
      setSlugEdited(input.value !== project()?.slug)
  }

  const createKey = (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault()
    const form = event.currentTarget
    const label = String(new FormData(form).get('label') ?? '')
    return run(async () => {
      const created = await request<{ key: KeyItem }>('POST', `${path()}/keys`, { label })
      setKeys(list => [
        ...(list ?? []),
        created.key,
      ])
      setNewKey(created.key)
      form.reset()
    })
  }

  const revoke = (key: KeyItem) => run(async () => {
    await request('DELETE', `${path()}/keys/${key.id}`)
    setKeys(list => list?.filter(other => other.id !== key.id))
  })

  const remove = (event: SubmitEvent) => {
    event.preventDefault()
    return run(async () => {
      await request('DELETE', path())
      navigate('/projects', { replace: true })
    })
  }

  return (
    <Layout>
      <p><a href="/projects">{t('project.back')}</a></p>
      <Show when={error()}>
        {err => <p role="alert">{errorMessage(err().code)}</p>}
      </Show>
      <Show when={project()}>
        {p => (
          <>
            <h1>{p().name}</h1>
            <section>
              <h2>{t('project.settings')}</h2>
              <form onSubmit={save} onInput={watchSlug} novalidate>
                <Field name="name" label={t('projects.name')} type="text" autocomplete="off" value={p().name} error={fieldError('name')} />
                <Field name="slug" label={t('projects.slug')} type="text" autocomplete="off" value={p().slug} error={fieldError('slug')} />
                <Show when={slugEdited()}>
                  <p class="warning">{t('project.slug_warning')}</p>
                </Show>
                <Field name="redaction_terms" label={t('project.redaction_terms')} type="text" autocomplete="off" value={p().redaction_terms.join(', ')} optional error={fieldError('redaction_terms')} />
                <Field name="rate_limit" label={t('project.rate_limit')} type="number" autocomplete="off" value={p().rate_limit?.toString() ?? ''} optional error={fieldError('rate_limit')} />
                <Show when={saved()}>
                  <p role="status">{t('project.saved')}</p>
                </Show>
                <button type="submit" disabled={busy()}>{t('project.save')}</button>
              </form>
            </section>
            <section>
              <h2>{t('project.delete_title')}</h2>
              <form onSubmit={remove} novalidate>
                <p class="warning">{t('project.delete_warning')}</p>
                <Field name="confirm_slug" label={t('project.delete_confirm', { slug: p().slug })} type="text" autocomplete="off" error={undefined} onInput={setTypedSlug} />
                <button type="submit" disabled={busy() || typedSlug() !== p().slug}>{t('project.delete')}</button>
              </form>
            </section>
          </>
        )}
      </Show>
      <Show when={keys()}>
        {list => (
          <section>
            <h2>{t('keys.title')}</h2>
            <Show when={newKey()}>
              {key => (
                <div role="status" class="new-key">
                  <p>{t('keys.new_key', { label: key().label })}</p>
                  <code>{key().key}</code>
                </div>
              )}
            </Show>
            <Show when={list().length > 0} fallback={<p class="empty">{t('keys.empty')}</p>}>
              <table class="keys">
                <thead>
                  <tr>
                    <th scope="col">{t('keys.label')}</th>
                    <th scope="col">{t('keys.key')}</th>
                    <th scope="col">{t('keys.created')}</th>
                    <th scope="col">{t('keys.last_used')}</th>
                    <th scope="col" />
                  </tr>
                </thead>
                <tbody>
                  <For each={list()}>
                    {key => <KeyRow key={key} last={list().length === 1} busy={busy()} onRevoke={() => revoke(key)} />}
                  </For>
                </tbody>
              </table>
            </Show>
            <form onSubmit={createKey} novalidate>
              <Field name="label" label={t('keys.label')} type="text" autocomplete="off" error={fieldError('label')} />
              <button type="submit" disabled={busy()}>{t('keys.create')}</button>
            </form>
          </section>
        )}
      </Show>
    </Layout>
  )
}
