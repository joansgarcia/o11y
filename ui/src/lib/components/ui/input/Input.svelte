<script lang='ts'>
  import type { InputRootProps } from 'bits-ui'
  import { Input } from 'bits-ui'

  type Props = InputRootProps & {
    label?: string
    error?: string | undefined
  }

  let {
    ref = $bindable(null),
    value = $bindable(''),
    class: className,
    label,
    error,
    type,
    id: idProp,
    ...rest
  }: Props = $props()

  const generatedId = $props.id()
  const id = $derived(idProp ?? generatedId)
  const errorId = $derived(`${id}-error`)
</script>

{#snippet control()}
  <Input.Root
    bind:ref
    bind:value
    {id}
    {type}
    step={type === 'number'
      ? 'any'
      : undefined}
    aria-invalid={error ? 'true' : undefined}
    aria-describedby={error ? errorId : undefined}
    class={[
      'h-control rounded-control border border-ink bg-panel px-3 text-sm text-ink transition-colors aria-invalid:border-2 aria-invalid:border-error disabled:cursor-not-allowed disabled:opacity-50',
      className,
    ]}
    {...rest}
  />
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
