<script lang='ts'>
  import type { APIError, ProjectItem } from '#lib/api.ts'
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { request } from '#lib/api.ts'
  import { Alert, Button, Dialog, Input } from '#lib/components/ui/index.ts'
  import { errorMessage, fieldErrorMessage, t } from '#lib/i18n/locale.svelte.ts'
  import { failWith } from '#lib/session.ts'

  interface Props {
    project: ProjectItem
    path: string
    onsaved: (project: ProjectItem) => void
  }

  const { project, path, onsaved }: Props = $props()

  let error = $state.raw<APIError>()
  let saved = $state(false)
  let slugEdited = $state(false)
  let busy = $state(false)
  let typedSlug = $state('')
  let deleting = $state(false)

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
      slugEdited = false
      saved = true
      onsaved(updated.project)
    })
  }

  function remove() {
    return run(async () => {
      await request('DELETE', path)
      await goto(resolve('/(app)/projects'), { replace: true })
    })
  }
</script>

<form class='flex max-w-xl flex-col gap-8' onsubmit={save} novalidate>
  <fieldset class='flex flex-col gap-4'>
    <legend class='mb-4 text-lg font-semibold'>{t('project.general')}</legend>
    <Input name='name' label={t('projects.name')} type='text' autocomplete='off' value={project.name} error={fieldError('name')} required />
    <Input name='slug' label={t('projects.slug')} type='text' autocomplete='off' class='font-mono' value={project.slug} error={fieldError('slug')} oninput={event => slugEdited = event.currentTarget.value !== project.slug} required />
    {#if slugEdited}
      <Alert variant='warning'>{t('project.slug_warning')}</Alert>
    {/if}
  </fieldset>
  <fieldset class='flex flex-col gap-4'>
    <legend class='mb-1 text-lg font-semibold'>{t('project.ingest')}</legend>
    <p class='text-sm text-ink-muted'>{t('project.ingest_description')}</p>
    <Input name='redaction_terms' label={t('project.redaction_terms')} type='text' autocomplete='off' value={project.redaction_terms.join(', ')} error={fieldError('redaction_terms')} />
    <Input name='rate_limit' label={t('project.rate_limit')} type='number' autocomplete='off' value={project.rate_limit?.toString() ?? ''} error={fieldError('rate_limit')} />
  </fieldset>
  {#if error && !error.details.length}
    <Alert>{errorMessage(error.code)}</Alert>
  {/if}
  <div class='flex items-center gap-4'>
    <Button variant='primary' type='submit' disabled={busy}>{t('project.save')}</Button>
    {#if saved}
      <p role='status' class='text-success-text'>{t('project.saved')}</p>
    {/if}
  </div>
</form>
<section class='mt-8 flex max-w-xl flex-col items-start gap-3 rounded-panel border border-error bg-panel p-4'>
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
</section>
