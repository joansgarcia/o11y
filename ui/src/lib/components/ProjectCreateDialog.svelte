<script lang='ts'>
  import type { APIError, KeyItem, ProjectItem } from '#lib/api.ts'
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { request } from '#lib/api.ts'
  import { Alert, Button, Input, Modal } from '#lib/components/ui/index.ts'
  import { handOverKey } from '#lib/handover.ts'
  import { errorMessage, fieldErrorMessage, t } from '#lib/i18n/locale.svelte.ts'
  import { failWith } from '#lib/session.ts'

  let { open = $bindable(false) }: { open?: boolean } = $props()

  let name = $state('')
  let slug = $state('')
  let slugEdited = $state(false)
  let busy = $state(false)
  let error = $state.raw<APIError>()

  const fail = failWith(err => error = err)

  function fieldError(field: string): string | undefined {
    const found = error?.details.find(detail => detail.field === field)
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  }

  function slugify(value: string): string {
    return value
      .toLowerCase()
      .normalize('NFD')
      .replace(/[\u0300-\u036F]/g, '')
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-+|-+$/g, '')
  }

  function rename(event: Event & { currentTarget: HTMLInputElement }) {
    name = event.currentTarget.value
    if (!slugEdited)
      slug = slugify(name)
  }

  function editSlug(event: Event & { currentTarget: HTMLInputElement }) {
    slug = event.currentTarget.value
    slugEdited = true
  }

  async function create(event: SubmitEvent) {
    event.preventDefault()
    busy = true
    error = undefined
    try {
      const created = await request<{ project: ProjectItem, key: KeyItem }>('POST', '/api/projects', { name, slug })
      handOverKey(created.key)
      await goto(resolve('/(app)/projects/[id]', { id: created.project.id }))
    }
    catch (err) {
      fail(err)
    }
    finally {
      busy = false
    }
  }

  $effect(() => {
    if (!open) {
      name = ''
      slug = ''
      slugEdited = false
      error = undefined
    }
  })
</script>

<Modal bind:open title={t('projects.new')} description={t('projects.new_description')}>
  <form class='flex flex-col gap-4' onsubmit={create} novalidate>
    <Input name='name' label={t('projects.name')} type='text' autocomplete='off' value={name} oninput={rename} error={fieldError('name')} required />
    <Input name='slug' label={t('projects.slug')} type='text' autocomplete='off' class='font-mono' value={slug} oninput={editSlug} error={fieldError('slug')} required />
    {#if error && !error.details.length}
      <Alert>{errorMessage(error.code)}</Alert>
    {/if}
    <div class='flex justify-end gap-2'>
      <Button onclick={() => open = false}>{t('keys.cancel')}</Button>
      <Button variant='primary' type='submit' disabled={busy}>{t('projects.create')}</Button>
    </div>
  </form>
</Modal>
