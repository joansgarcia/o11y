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
      <svg xmlns='http://www.w3.org/2000/svg' class='size-4' viewBox='0 0 16 16' fill='none' stroke='currentColor' stroke-width='2' stroke-linecap='round' stroke-linejoin='round' aria-hidden='true'>
        {#if indeterminate}
          <path d='M3.5 8h9' />
        {:else if checked}
          <path d='m3.5 8.5 3 3 6-7' />
        {/if}
      </svg>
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
