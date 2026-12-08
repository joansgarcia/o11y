<script lang='ts'>
  import type { APIError, IssuePage, ProjectItem } from '#lib/api.ts'
  import { resolve } from '$app/paths'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import { errorMessage, t, tp } from '#lib/i18n/locale.svelte.ts'
  import { failWith } from '#lib/session.ts'

  interface Summary {
    email: string
    projects: number
    openIssues: number
  }

  let summary = $state.raw<Summary>()
  let error = $state.raw<APIError>()

  const fail = failWith(err => error = err)

  onMount(() => {
    Promise.all([
      request<{ admin: { email: string } }>('GET', '/api/session'),
      request<{ projects: ProjectItem[] }>('GET', '/api/projects'),
      request<IssuePage>('GET', '/api/issues?status=open'),
    ])
      .then(([session, list, issues]) => summary = {
        email: session.admin.email,
        projects: list.projects.length,
        openIssues: issues.counts.open,
      })
      .catch(fail)
  })
</script>

<h1>{t('home.title')}</h1>
{#if error}
  <p role='alert'>{errorMessage(error.code)}</p>
{/if}
{#if summary}
  <p>{t('home.signed_in', { email: summary.email })}</p>
  {#if summary.projects > 0}
    <ul class='summary'>
      <li><a href={resolve('/(app)/projects')}>{tp('home.projects', summary.projects)}</a></li>
      <li><a href={resolve('/(app)/issues')}>{tp('home.open_issues', summary.openIssues)}</a></li>
    </ul>
  {:else}
    <p><a href={resolve('/(app)/projects')}>{t('home.first_project')}</a></p>
  {/if}
{/if}
