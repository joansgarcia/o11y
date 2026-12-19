<script lang='ts'>
  import { page } from '$app/state'
  import ProjectDetail from '#lib/components/ProjectDetail.svelte'
</script>

{#key page.params.id}
  <ProjectDetail path='/api/projects/{page.params.id}' />
{/key}
