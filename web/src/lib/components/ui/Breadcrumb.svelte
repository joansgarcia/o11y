<script lang='ts'>
  import Link from './Link.svelte'

  interface Crumb {
    label: string
    href?: string
  }

  const { items, label }: { items: Crumb[], label: string } = $props()
</script>

<nav aria-label={label}>
  <ol class='flex flex-wrap items-center gap-x-2 text-sm text-ink-muted'>
    {#each items as item, index (item.label)}
      <li class='flex items-center gap-2'>
        {#if item.href}
          <Link class='no-underline hover:underline' href={item.href}>{item.label}</Link>
        {:else}
          <span aria-current='page' class='font-medium text-ink'>{item.label}</span>
        {/if}
        {#if index < items.length - 1}
          <span aria-hidden='true'>/</span>
        {/if}
      </li>
    {/each}
  </ol>
</nav>
