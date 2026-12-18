<script lang='ts'>
  import type { SelectRootProps } from 'bits-ui'
  import { Select } from 'bits-ui'

  interface Option {
    value: string
    label: string
    disabled?: boolean
  }

  type Props = Omit<Extract<SelectRootProps, { type: 'single' }>, 'type' | 'items' | 'children'> & {
    items: Option[]
    label?: string
    error?: string | undefined
    placeholder?: string
    class?: string
    id?: string
    ref?: HTMLButtonElement | null
  }

  let {
    ref = $bindable(null),
    value = $bindable(''),
    items,
    label,
    error,
    placeholder,
    class: className,
    id: idProp,
    ...rest
  }: Props = $props()

  const generatedId = $props.id()
  const id = $derived(idProp ?? generatedId)
  const errorId = $derived(`${id}-error`)
  const selected = $derived(items.find(item => item.value === value))
</script>

{#snippet control()}
  <Select.Root type='single' bind:value {items} {...rest}>
    <Select.Trigger
      bind:ref
      {id}
      aria-invalid={error ? 'true' : undefined}
      aria-describedby={error ? errorId : undefined}
      class={[
        'inline-flex h-control cursor-pointer items-center justify-between gap-2 rounded-control border border-line bg-panel bg-(image:--chevron) bg-position-[right_0.75rem_center] bg-size-[0.75rem] bg-no-repeat px-3 pr-8 text-start text-sm text-ink transition-colors aria-invalid:border-error/50 aria-invalid:focus-visible:outline-error/50 disabled:cursor-not-allowed disabled:opacity-50',
        className,
      ]}
    >
      <span class='truncate'>{selected?.label ?? placeholder ?? ''}</span>
    </Select.Trigger>
    <Select.Portal>
      <Select.Content
        sideOffset={4}
        class='z-20 max-h-72 min-w-(--bits-select-anchor-width) overflow-y-auto rounded-control border border-line bg-panel p-1'
      >
        <Select.Viewport>
          {#each items as item (item.value)}
            <Select.Item
              value={item.value}
              label={item.label}
              disabled={item.disabled ?? false}
              class='flex h-control cursor-pointer items-center rounded-chip px-3 text-sm text-ink select-none data-disabled:cursor-not-allowed data-disabled:opacity-50 data-highlighted:bg-sunken data-selected:font-semibold'
            >
              {item.label}
            </Select.Item>
          {/each}
        </Select.Viewport>
      </Select.Content>
    </Select.Portal>
  </Select.Root>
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
