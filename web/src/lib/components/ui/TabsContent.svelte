<script lang='ts'>
  import type { TabsContentProps } from 'bits-ui'
  import { Tabs } from 'bits-ui'

  let { ref = $bindable(null), class: className, ...rest }: TabsContentProps = $props()
</script>

<Tabs.Content bind:ref class={['focus-visible:outline-offset-4', className]} {...rest} />
