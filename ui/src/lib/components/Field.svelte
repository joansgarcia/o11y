<script lang='ts'>
  import { Input } from '#lib/components/ui/input/index.ts'

  interface Props {
    name: string
    label: string
    type: 'email' | 'password' | 'text' | 'number'
    autocomplete: HTMLInputElement['autocomplete']
    // error is the translated message of the field, shown next to it.
    error: string | undefined
    value?: string
    optional?: boolean
    oninput?: (value: string) => void
  }

  const { name, label, type, autocomplete, error, value = '', optional = false, oninput }: Props = $props()

  const id = $props.id()
  const errorId = `${id}-error`
</script>

<div class='field flex flex-col gap-1.5'>
  <label for={id}>{label}</label>
  <Input
    {id}
    {name}
    {type}
    {autocomplete}
    {value}
    step={type === 'number'
      ? 'any'
      : undefined}
    required={!optional}
    aria-invalid={error ? 'true' : undefined}
    aria-describedby={error ? errorId : undefined}
    oninput={event => oninput?.(event.currentTarget.value)}
  />
  {#if error}
    <p id={errorId} class='field-error text-sm text-error'>{error}</p>
  {/if}
</div>
