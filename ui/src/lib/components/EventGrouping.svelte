<script lang='ts'>
  import { t } from '../i18n/locale.svelte'
  import { EmptyState } from './ui/index.ts'

  const { version, components }: { version: number, components: string[] } = $props()
</script>

<section class='flex w-full flex-col gap-3 border-t border-line pt-5'>
  <h2>{t('event.grouping')}</h2>
  <dl class='grid grid-cols-[max-content_1fr] gap-x-6'>
    <dt class='font-mono text-ink-muted'>grouping_version</dt>
    <dd class='font-mono'>{version}</dd>
  </dl>
  <h3>{t('event.components')}</h3>
  {#if components.length}
    <ol class='flex list-inside list-decimal flex-col gap-1'>
      {#each components as component, index (index)}
        <li><code>{component}</code></li>
      {/each}
    </ol>
  {:else}
    <EmptyState title={t('event.empty.components_title')} text={t('event.empty.components_text')} />
  {/if}
</section>
