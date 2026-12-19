<script lang='ts'>
  import type { CheckboxRootProps } from 'bits-ui'
  import { Checkbox } from 'bits-ui'

  type Props = CheckboxRootProps & {
    label?: string
  }

  let {
    ref = $bindable(null),
    checked = $bindable(false),
    indeterminate = $bindable(false),
    class: className,
    label,
    id: idProp,
    ...rest
  }: Props = $props()

  const generatedId = $props.id()
  const id = $derived(idProp ?? generatedId)
</script>

{#snippet box()}
  <Checkbox.Root
    bind:ref
    bind:checked
    bind:indeterminate
    {id}
    class={[
      'inline-flex size-5 shrink-0 cursor-pointer items-center justify-center rounded-chip border border-line bg-panel text-ink-inverse transition-colors data-[state=checked]:bg-ink data-[state=indeterminate]:bg-ink disabled:cursor-not-allowed disabled:opacity-50',
      className,
    ]}
    {...rest}
  >
    {#snippet children({ checked, indeterminate })}
      {#if indeterminate}
        <span aria-hidden='true' class='icon size-4' style:--icon='url(/assets/icons/minus.svg)'></span>
      {:else if checked}
        <span aria-hidden='true' class='icon size-4' style:--icon='url(/assets/icons/check.svg)'></span>
      {/if}
    {/snippet}
  </Checkbox.Root>
{/snippet}

{#if label}
  <div class='flex items-center gap-3'>
    {@render box()}
    <label for={id}>{label}</label>
  </div>
{:else}
  {@render box()}
{/if}
