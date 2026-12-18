<script lang='ts'>
  import type { APIError, KeyItem, ProjectItem } from '../api'
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { onMount } from 'svelte'
  import Band from '#lib/components/Band.svelte'
  import { Alert, Button, Dialog, EmptyState, Input, notify, Table } from '#lib/components/ui/index.ts'
  import { request } from '../api'
  import { takeKey } from '../handover'
  import { errorMessage, fieldErrorMessage, t } from '../i18n/locale.svelte'
  import { failWith } from '../session'
  import KeyRow from './KeyRow.svelte'

  const { path }: { path: string } = $props()

  let project = $state.raw<ProjectItem>()
  let keys = $state.raw<KeyItem[]>()
  let newKey = $state.raw(takeKey())
  let error = $state.raw<APIError>()
  let saved = $state(false)
  let slugEdited = $state(false)
  let busy = $state(false)
  let typedSlug = $state('')
  let deleting = $state(false)

  const fail = failWith((err) => {
    error = err
    notify(errorMessage(err.code))
  })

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

  function remove() {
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

{#if project}
  <Band>
    <h1>{project.name}</h1>
  </Band>
  <Band tone='canvas' inner='flex-col items-stretch justify-start'>
    <h2>{t('project.settings')}</h2>
    <form class='flex max-w-xl flex-col gap-4' onsubmit={save} novalidate>
      <Input name='name' label={t('projects.name')} type='text' autocomplete='off' value={project.name} error={fieldError('name')} required />
      <Input name='slug' label={t('projects.slug')} type='text' autocomplete='off' class='font-mono' value={project.slug} error={fieldError('slug')} oninput={event => slugEdited = event.currentTarget.value !== project?.slug} required />
      {#if slugEdited}
        <Alert variant='warning'>{t('project.slug_warning')}</Alert>
      {/if}
      <Input name='redaction_terms' label={t('project.redaction_terms')} type='text' autocomplete='off' value={project.redaction_terms.join(', ')} error={fieldError('redaction_terms')} />
      <Input name='rate_limit' label={t('project.rate_limit')} type='number' autocomplete='off' value={project.rate_limit?.toString() ?? ''} error={fieldError('rate_limit')} />
      {#if saved}
        <p role='status' class='text-success-text'>{t('project.saved')}</p>
      {/if}
      <div>
        <Button variant='primary' type='submit' disabled={busy}>{t('project.save')}</Button>
      </div>
    </form>
  </Band>
  <Band inner='flex-col items-start justify-start'>
    <h2>{t('project.delete_title')}</h2>
    <p class='text-ink-muted'>{t('project.delete_warning')}</p>
    <Button variant='danger-outline' disabled={busy} onclick={() => deleting = true}>{t('project.delete')}</Button>
    <Dialog
      bind:open={deleting}
      title={t('project.delete_title')}
      description={t('project.delete_warning')}
      confirmLabel={t('project.delete')}
      cancelLabel={t('keys.cancel')}
      {busy}
      confirmDisabled={typedSlug !== project.slug}
      onconfirm={remove}
    >
      <Input name='confirm_slug' label={t('project.delete_confirm', { slug: project.slug })} type='text' autocomplete='off' error={undefined} oninput={event => typedSlug = event.currentTarget.value} />
    </Dialog>
  </Band>
{/if}
{#if keys}
  <Band tone='canvas' inner='flex-col items-stretch justify-start gap-4'>
    <h2>{t('keys.title')}</h2>
    {#if newKey}
      <div role='status' class='flex flex-col gap-2 rounded-panel border border-line bg-panel p-4'>
        <p>{t('keys.new_key', { label: newKey.label })}</p>
        <code class='font-semibold break-all'>{newKey.key}</code>
      </div>
    {/if}
    {#if keys.length > 0}
      <Table class='keys'>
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
      </Table>
    {:else}
      <EmptyState title={t('keys.empty')} />
    {/if}
    <form class='flex flex-wrap items-start gap-4' onsubmit={createKey} novalidate>
      <Input name='label' label={t('keys.label')} type='text' autocomplete='off' error={fieldError('label')} required />
      <Button variant='primary' type='submit' class='sm:mt-7' disabled={busy}>{t('keys.create')}</Button>
    </form>
  </Band>
{/if}
