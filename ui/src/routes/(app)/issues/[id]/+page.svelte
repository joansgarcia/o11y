<script lang='ts'>
  import { resolve } from '$app/paths'
  import { page } from '$app/state'
  import IssueDetail from '#lib/components/IssueDetail.svelte'
  import { t } from '#lib/i18n/locale.svelte.ts'
</script>

<p><a href={resolve('/(app)/issues')}>{t('issue.back')}</a></p>
{#key page.params.id}
  <IssueDetail path='/api/issues/{page.params.id}' />
{/key}
