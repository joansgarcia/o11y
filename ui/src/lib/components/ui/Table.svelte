<script lang='ts'>
  import type { HTMLTableAttributes } from 'svelte/elements'

  const { class: className, children, ...rest }: HTMLTableAttributes = $props()
</script>

<div
  class={[
    'overflow-x-auto rounded-panel border border-line bg-panel',
    '[&_tbody_tr]:transition-colors [&_tbody_tr:hover]:bg-sunken [&_tbody_tr[aria-selected=true]]:bg-sunken',
    'max-md:[&_table]:block max-md:[&_tbody]:block max-md:[&_thead]:hidden max-md:[&_tr]:flex max-md:[&_tr]:flex-wrap max-md:[&_td]:border-b-0 max-md:[&_td[data-secondary]]:hidden',
    'max-md:[&_tbody_tr]:border-b max-md:[&_tbody_tr]:border-line max-md:[&_tbody_tr:last-child]:border-b-0',
    className,
  ]}
>
  <table {...rest}>
    {@render children?.()}
  </table>
</div>
