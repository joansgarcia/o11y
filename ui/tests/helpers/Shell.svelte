<script lang='ts'>
  import type { Component, Snippet } from 'svelte'
  import Root from '../../src/routes/+layout.svelte'

  interface Props {
    // layout is the layout of the group of the page.
    layout: Component<{ children: Snippet }>
    page: Component
  }

  const { layout: Layout, page: Page }: Props = $props()
</script>

<Root>
  <Layout>
    <Page />
  </Layout>
</Root>
