<script lang='ts'>
  import type { InputRootProps } from 'bits-ui'
  import { Input } from 'bits-ui'

  let { ref = $bindable(null), value = $bindable(''), class: className, ...rest }: InputRootProps = $props()
</script>

<Input.Root
  bind:ref
  bind:value
  class={[
    'h-control rounded-control border border-ink bg-panel px-3 text-sm text-ink transition-colors aria-invalid:border-2 aria-invalid:border-error disabled:cursor-not-allowed disabled:opacity-50',
    className,
  ]}
  {...rest}
/>
