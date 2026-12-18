<script lang='ts'>
  import type { APIError, IssuePage, ProjectItem } from '#lib/api.ts'
  import { resolve } from '$app/paths'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import Band from '#lib/components/Band.svelte'
  import { Alert, Link } from '#lib/components/ui/index.ts'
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

<Band>
  <h1>{t('home.title')}</h1>
</Band>
<Band tone='canvas' inner='flex-col items-start justify-start gap-3'>
  {#if error}
    <Alert class='w-full'>{errorMessage(error.code)}</Alert>
  {/if}
  {#if summary}
    <p>{t('home.signed_in', { email: summary.email })}</p>
    {#if summary.projects > 0}
      <ul class='flex flex-col gap-2'>
        <li><Link href={resolve('/(app)/projects')}>{tp('home.projects', summary.projects)}</Link></li>
        <li><Link href={resolve('/(app)/issues')}>{tp('home.open_issues', summary.openIssues)}</Link></li>
      </ul>
    {:else}
      <p><Link href={resolve('/(app)/projects')}>{t('home.first_project')}</Link></p>
    {/if}
  {/if}
</Band>
