<script lang='ts'>
  import type { Snippet } from 'svelte'
  import LocaleSelect from '#lib/components/LocaleSelect.svelte'

  const { children }: { children: Snippet } = $props()
</script>

<main class='auth'>
  <LocaleSelect />
  {@render children()}
</main>
