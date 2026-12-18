<script lang='ts'>
  import { resolve } from '$app/paths'
  import { page } from '$app/state'
  import ProjectDetail from '#lib/components/ProjectDetail.svelte'
  import { Link } from '#lib/components/ui/index.ts'
  import { t } from '#lib/i18n/locale.svelte.ts'
</script>

<p><Link href={resolve('/(app)/projects')}>{t('project.back')}</Link></p>
{#key page.params.id}
  <ProjectDetail path='/api/projects/{page.params.id}' />
{/key}
