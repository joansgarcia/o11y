<script lang='ts'>
  import type { APIError, ProjectItem } from '#lib/api.ts'
  import { resolve } from '$app/paths'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import Band from '#lib/components/Band.svelte'
  import ProjectCreateDialog from '#lib/components/ProjectCreateDialog.svelte'
  import { Alert, Button, EmptyState, Link, Table } from '#lib/components/ui/index.ts'
  import { errorMessage, t, tp } from '#lib/i18n/locale.svelte.ts'
  import { failWith } from '#lib/session.ts'

  let projects = $state.raw<ProjectItem[]>()
  let error = $state.raw<APIError>()
  let creating = $state(false)

  const fail = failWith(err => error = err)

  onMount(() => {
    request<{ projects: ProjectItem[] }>('GET', '/api/projects')
      .then(list => projects = list.projects)
      .catch(fail)
  })
</script>

<Band>
  <div class='flex flex-col gap-1'>
    <div class='flex flex-wrap items-baseline gap-3'>
      <h1>{t('projects.title')}</h1>
      {#if projects}
        <span class='font-mono text-sm text-ink-muted'>{tp('projects.count', projects.length)}</span>
      {/if}
    </div>
    <p class='text-ink-muted'>{t('projects.intro')}</p>
  </div>
  <Button variant='primary' onclick={() => creating = true}>{t('projects.new')}</Button>
</Band>
{#if error}
  <Band><Alert class='w-full'>{errorMessage(error.code)}</Alert></Band>
{/if}
{#if projects}
  <div class='mx-auto max-w-page px-6 py-5'>
    {#if projects.length > 0}
      <Table class='projects'>
        <thead>
          <tr>
            <th scope='col'>{t('projects.name')}</th>
            <th scope='col'>{t('projects.slug_column')}</th>
          </tr>
        </thead>
        <tbody>
          {#each projects as project (project.id)}
            <tr>
              <td><Link class='font-semibold text-ink no-underline hover:underline' href={resolve('/(app)/projects/[id]', { id: project.id })}>{project.name}</Link></td>
              <td><code>{project.slug}</code></td>
            </tr>
          {/each}
        </tbody>
      </Table>
    {:else}
      <EmptyState title={t('projects.empty')} text={t('projects.empty_text')}>
        {#snippet action()}
          <Button variant='primary' class='mt-2' onclick={() => creating = true}>{t('projects.new')}</Button>
        {/snippet}
      </EmptyState>
    {/if}
  </div>
{/if}
<ProjectCreateDialog bind:open={creating} />
