<script lang='ts'>
  import type { HTMLSelectAttributes } from 'svelte/elements'

  type Props = HTMLSelectAttributes & {
    ref?: HTMLSelectElement | null
    label?: string
    error?: string | undefined
  }

  let {
    ref = $bindable(null),
    value = $bindable(),
    class: className,
    label,
    error,
    id: idProp,
    children,
    ...rest
  }: Props = $props()

  const generatedId = $props.id()
  const id = $derived(idProp ?? generatedId)
  const errorId = $derived(`${id}-error`)
</script>

{#snippet control()}
  <select
    bind:this={ref}
    bind:value
    {id}
    aria-invalid={error ? 'true' : undefined}
    aria-describedby={error ? errorId : undefined}
    class={['aria-invalid:border-2 aria-invalid:border-error', className]}
    {...rest}
  >
    {@render children?.()}
  </select>
{/snippet}

{#if label || error}
  <div class='flex flex-col gap-2'>
    {#if label}
      <label for={id}>{label}</label>
    {/if}
    {@render control()}
    {#if error}
      <p id={errorId} class='text-sm text-error-text'>{error}</p>
    {/if}
  </div>
{:else}
  {@render control()}
{/if}
