<script lang='ts'>
  import type { TabsTriggerProps } from 'bits-ui'
  import { Tabs } from 'bits-ui'

  type Props = TabsTriggerProps & {
    // count is already formatted, shown in a mono chip after the label.
    count?: string
  }

  let { ref = $bindable(null), class: className, count, children, ...rest }: Props = $props()
</script>

<Tabs.Trigger
  bind:ref
  class={[
    'h-9 shrink-0 gap-1 rounded-none border-0 border-b-2 border-transparent bg-transparent px-2 text-ink-muted hover:bg-transparent hover:text-ink sm:gap-1.5 sm:px-2.5 data-[state=active]:border-ink data-[state=active]:text-ink',
    className,
  ]}
  {...rest}
>
  {@render children?.()}
  {#if count !== undefined}
    <span class='rounded-control bg-hover px-1.5 font-mono text-sm text-ink-muted tabular-nums'>{count}</span>
  {/if}
</Tabs.Trigger>
