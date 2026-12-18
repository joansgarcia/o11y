<script lang='ts'>
  import type { APIError, KeyItem, ProjectItem } from '#lib/api.ts'
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import { Alert, Button, EmptyState, Input, Link } from '#lib/components/ui/index.ts'
  import { handOverKey } from '#lib/handover.ts'
  import { errorMessage, fieldErrorMessage, t } from '#lib/i18n/locale.svelte.ts'
  import { failWith } from '#lib/session.ts'

  let projects = $state.raw<ProjectItem[]>()
  let error = $state.raw<APIError>()
  let busy = $state(false)

  const fail = failWith(err => error = err)

  function fieldError(field: string): string | undefined {
    const found = error?.details.find(detail => detail.field === field)
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  }

  async function create(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    busy = true
    error = undefined
    try {
      const created = await request<{ project: ProjectItem, key: KeyItem }>('POST', '/api/projects', {
        name: String(form.get('name') ?? ''),
        slug: String(form.get('slug') ?? ''),
      })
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

  onMount(() => {
    request<{ projects: ProjectItem[] }>('GET', '/api/projects')
      .then(list => projects = list.projects)
      .catch(fail)
  })
</script>

<h1>{t('projects.title')}</h1>
{#if projects}
  {#if projects.length > 0}
    <ul class='projects'>
      {#each projects as project (project.id)}
        <li>
          <Link href={resolve('/(app)/projects/[id]', { id: project.id })}>{project.name}</Link>
          <code>{project.slug}</code>
        </li>
      {/each}
    </ul>
  {:else}
    <EmptyState title={t('projects.empty')} />
  {/if}
{/if}
<h2>{t('projects.new')}</h2>
<form onsubmit={create} novalidate>
  <Input name='name' label={t('projects.name')} type='text' autocomplete='off' error={fieldError('name')} required />
  <Input name='slug' label={t('projects.slug')} type='text' autocomplete='off' error={fieldError('slug')} required />
  {#if error}
    <Alert>{errorMessage(error.code)}</Alert>
  {/if}
  <Button variant='primary' type='submit' disabled={busy}>{t('projects.create')}</Button>
</form>
