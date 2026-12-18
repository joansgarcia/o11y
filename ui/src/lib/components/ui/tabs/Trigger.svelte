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
    'inline-flex h-control shrink-0 cursor-pointer items-center gap-2 border-b-3 border-transparent text-sm font-medium text-ink-muted transition-colors hover:text-ink focus-visible:outline-offset-4 data-[state=active]:border-ink data-[state=active]:font-semibold data-[state=active]:text-ink',
    className,
  ]}
  {...rest}
>
  {@render children?.()}
  {#if count !== undefined}
    <span class='font-mono text-sm text-ink-muted tabular-nums'>{count}</span>
  {/if}
</Tabs.Trigger>
