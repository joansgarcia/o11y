<script lang='ts'>
  import type { APIError, KeyItem, ProjectItem } from '../api'
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { onMount } from 'svelte'
  import { request } from '../api'
  import { takeKey } from '../handover'
  import { errorMessage, fieldErrorMessage, t } from '../i18n/locale.svelte'
  import { failWith } from '../session'
  import Field from './Field.svelte'
  import KeyRow from './KeyRow.svelte'

  // path is the API path of the Project.
  const { path }: { path: string } = $props()

  let project = $state.raw<ProjectItem>()
  let keys = $state.raw<KeyItem[]>()
  // newKey is the only Ingest Key shown in full: the one just created.
  let newKey = $state.raw(takeKey())
  let error = $state.raw<APIError>()
  let saved = $state(false)
  let slugEdited = $state(false)
  let busy = $state(false)
  let typedSlug = $state('')

  const fail = failWith(err => error = err)

  function fieldError(field: string): string | undefined {
    const found = error?.details.find(detail => detail.field === field)
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  }

  async function run(action: () => Promise<void>) {
    busy = true
    error = undefined
    saved = false
    try {
      await action()
    }
    catch (err) {
      fail(err)
    }
    finally {
      busy = false
    }
  }

  function save(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const rate = String(form.get('rate_limit') ?? '').trim()
    return run(async () => {
      const updated = await request<{ project: ProjectItem }>('PUT', path, {
        name: String(form.get('name') ?? ''),
        slug: String(form.get('slug') ?? ''),
        redaction_terms: String(form.get('redaction_terms') ?? '').split(',').map(term => term.trim()).filter(Boolean),
        rate_limit: rate === ''
          ? null
          : Number(rate),
      })
      project = updated.project
      slugEdited = false
      saved = true
    })
  }

  function createKey(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault()
    const form = event.currentTarget
    const label = String(new FormData(form).get('label') ?? '')
    return run(async () => {
      const created = await request<{ key: KeyItem }>('POST', `${path}/keys`, { label })
      keys = [
        ...(keys ?? []),
        created.key,
      ]
      newKey = created.key
      form.reset()
    })
  }

  function revoke(key: KeyItem) {
    return run(async () => {
      await request('DELETE', `${path}/keys/${key.id}`)
      keys = keys?.filter(other => other.id !== key.id)
    })
  }

  function remove(event: SubmitEvent) {
    event.preventDefault()
    return run(async () => {
      await request('DELETE', path)
      await goto(resolve('/(app)/projects'), { replace: true })
    })
  }

  onMount(() => {
    Promise.all([
      request<{ project: ProjectItem }>('GET', path),
      request<{ keys: KeyItem[] }>('GET', `${path}/keys`),
    ])
      .then(([found, list]) => {
        project = found.project
        keys = list.keys
      })
      .catch(fail)
  })
</script>

{#if error}
  <p role='alert'>{errorMessage(error.code)}</p>
{/if}
{#if project}
  <h1>{project.name}</h1>
  <section>
    <h2>{t('project.settings')}</h2>
    <form onsubmit={save} novalidate>
      <Field name='name' label={t('projects.name')} type='text' autocomplete='off' value={project.name} error={fieldError('name')} />
      <Field name='slug' label={t('projects.slug')} type='text' autocomplete='off' value={project.slug} error={fieldError('slug')} oninput={slug => slugEdited = slug !== project?.slug} />
      {#if slugEdited}
        <p class='warning'>{t('project.slug_warning')}</p>
      {/if}
      <Field name='redaction_terms' label={t('project.redaction_terms')} type='text' autocomplete='off' value={project.redaction_terms.join(', ')} optional error={fieldError('redaction_terms')} />
      <Field name='rate_limit' label={t('project.rate_limit')} type='number' autocomplete='off' value={project.rate_limit?.toString() ?? ''} optional error={fieldError('rate_limit')} />
      {#if saved}
        <p role='status'>{t('project.saved')}</p>
      {/if}
      <button type='submit' disabled={busy}>{t('project.save')}</button>
    </form>
  </section>
  <section>
    <h2>{t('project.delete_title')}</h2>
    <form onsubmit={remove} novalidate>
      <p class='warning'>{t('project.delete_warning')}</p>
      <Field name='confirm_slug' label={t('project.delete_confirm', { slug: project.slug })} type='text' autocomplete='off' error={undefined} oninput={slug => typedSlug = slug} />
      <button type='submit' disabled={busy || typedSlug !== project.slug}>{t('project.delete')}</button>
    </form>
  </section>
{/if}
{#if keys}
  <section>
    <h2>{t('keys.title')}</h2>
    {#if newKey}
      <div role='status' class='new-key'>
        <p>{t('keys.new_key', { label: newKey.label })}</p>
        <code>{newKey.key}</code>
      </div>
    {/if}
    {#if keys.length > 0}
      <table class='keys'>
        <thead>
          <tr>
            <th scope='col'>{t('keys.label')}</th>
            <th scope='col'>{t('keys.key')}</th>
            <th scope='col'>{t('keys.created')}</th>
            <th scope='col'>{t('keys.last_used')}</th>
            <th scope='col'></th>
          </tr>
        </thead>
        <tbody>
          {#each keys as key (key.id)}
            <KeyRow {key} last={keys.length === 1} {busy} onrevoke={() => revoke(key)} />
          {/each}
        </tbody>
      </table>
    {:else}
      <p class='empty'>{t('keys.empty')}</p>
    {/if}
    <form onsubmit={createKey} novalidate>
      <Field name='label' label={t('keys.label')} type='text' autocomplete='off' error={fieldError('label')} />
      <button type='submit' disabled={busy}>{t('keys.create')}</button>
    </form>
  </section>
{/if}
