<script lang='ts'>
  import type { TabsListProps } from 'bits-ui'
  import { Tabs } from 'bits-ui'

  let { ref = $bindable(null), class: className, ...rest }: TabsListProps = $props()
</script>

<Tabs.List bind:ref class={['-mb-px flex overflow-x-auto sm:gap-1', className]} {...rest} />
