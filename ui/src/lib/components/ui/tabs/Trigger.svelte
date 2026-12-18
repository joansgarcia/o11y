<script lang='ts'>
  import type { TabsTriggerProps } from 'bits-ui'
  import { Tabs } from 'bits-ui'

  type Props = TabsTriggerProps & {
    count?: string
  }

  let { ref = $bindable(null), class: className, count, children, ...rest }: Props = $props()
</script>

<Tabs.Trigger
  bind:ref
  class={[
    'shrink-0 rounded-none border-0 border-b-3 border-transparent bg-transparent px-0 text-ink-muted hover:bg-transparent hover:text-ink active:translate-none data-[state=active]:border-ink data-[state=active]:text-ink',
    className,
  ]}
  {...rest}
>
  {@render children?.()}
  {#if count !== undefined}
    <span class='font-mono text-sm text-ink-muted tabular-nums'>{count}</span>
  {/if}
</Tabs.Trigger>
