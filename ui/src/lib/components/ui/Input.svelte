<script lang='ts'>
  import type { InputRootProps } from 'bits-ui'
  import type { Snippet } from 'svelte'
  import { Input } from 'bits-ui'

  type Props = InputRootProps & {
    label?: string
    error?: string | undefined
    trailing?: Snippet
  }

  let {
    ref = $bindable(null),
    value = $bindable(''),
    class: className,
    label,
    error,
    trailing,
    type,
    id: idProp,
    ...rest
  }: Props = $props()

  const generatedId = $props.id()
  const id = $derived(idProp ?? generatedId)
  const errorId = $derived(`${id}-error`)
</script>

{#snippet field()}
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
      trailing && 'w-full pr-control',
      'h-control rounded-control border border-line bg-panel px-3 text-sm text-ink transition-colors aria-invalid:border-error/50 aria-invalid:focus-visible:outline-error/50 disabled:cursor-not-allowed disabled:opacity-50',
      className,
    ]}
    {...rest}
  />
{/snippet}

{#snippet control()}
  {#if trailing}
    <div class='relative'>
      {@render field()}
      {@render trailing()}
    </div>
  {:else}
    {@render field()}
  {/if}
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
