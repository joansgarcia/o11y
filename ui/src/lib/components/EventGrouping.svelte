<script lang='ts'>
  import { t } from '../i18n/locale.svelte'

  const { version, components }: { version: number, components: string[] } = $props()
</script>

<section>
  <h2>{t('event.grouping')}</h2>
  <dl>
    <dt>grouping_version</dt>
    <dd>{version}</dd>
  </dl>
  <h3>{t('event.components')}</h3>
  <ol>
    {#each components as component, index (index)}
      <li><code>{component}</code></li>
    {/each}
  </ol>
</section>
