<script lang='ts'>
  import type { APIError, KeyItem, ProjectItem } from '#lib/api.ts'
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import Band from '#lib/components/Band.svelte'
  import { Alert, Button, EmptyState, Input, Link, Table } from '#lib/components/ui/index.ts'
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

<Band>
  <h1>{t('projects.title')}</h1>
</Band>
{#if projects}
  <div class='mx-auto max-w-page px-6 py-5'>
    {#if projects.length > 0}
      <Table class='projects'>
        <thead>
          <tr>
            <th scope='col'>{t('projects.name')}</th>
            <th scope='col'>{t('projects.slug')}</th>
          </tr>
        </thead>
        <tbody>
          {#each projects as project (project.id)}
            <tr>
              <td><Link class='font-medium text-ink no-underline hover:underline' href={resolve('/(app)/projects/[id]', { id: project.id })}>{project.name}</Link></td>
              <td><code>{project.slug}</code></td>
            </tr>
          {/each}
        </tbody>
      </Table>
    {:else}
      <EmptyState title={t('projects.empty')} />
    {/if}
  </div>
{/if}
<Band tone='canvas' inner='flex-col items-stretch justify-start'>
  <h2>{t('projects.new')}</h2>
  <form class='flex flex-wrap items-start gap-4' onsubmit={create} novalidate>
    <Input name='name' label={t('projects.name')} type='text' autocomplete='off' error={fieldError('name')} required />
    <Input name='slug' label={t('projects.slug')} type='text' autocomplete='off' class='font-mono' error={fieldError('slug')} required />
    <Button variant='primary' type='submit' class='sm:mt-7' disabled={busy}>{t('projects.create')}</Button>
  </form>
  {#if error}
    <Alert>{errorMessage(error.code)}</Alert>
  {/if}
</Band>
