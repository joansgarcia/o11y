<script lang='ts'>
  import { page } from '$app/state'
  import IssueDetail from '#lib/components/IssueDetail.svelte'
</script>

{#key page.params.id}
  <IssueDetail path='/api/issues/{page.params.id}' />
{/key}
