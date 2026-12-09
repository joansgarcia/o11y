<script lang='ts'>
  import type { InputRootProps } from 'bits-ui'
  import { Input } from 'bits-ui'

  let { ref = $bindable(null), value = $bindable(''), class: className, ...rest }: InputRootProps = $props()
</script>

<Input.Root
  bind:ref
  bind:value
  class={[
    'h-8 rounded-control border border-line-control bg-panel px-2.5 text-sm text-ink transition-colors duration-150 hover:border-ink-muted aria-invalid:border-error disabled:cursor-not-allowed disabled:opacity-60',
    className,
  ]}
  {...rest}
/>
