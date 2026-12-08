<script lang='ts'>
  import { resolve } from '$app/paths'
  import { page } from '$app/state'
  import ProjectDetail from '#lib/components/ProjectDetail.svelte'
  import { t } from '#lib/i18n/locale.svelte.ts'
</script>

<p><a href={resolve('/(app)/projects')}>{t('project.back')}</a></p>
<!-- Another Project starts from nothing, instead of showing the last one while it loads. -->
{#key page.params.id}
  <ProjectDetail path='/api/projects/{page.params.id}' />
{/key}
