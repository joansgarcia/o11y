<script lang='ts'>
  interface Props {
    // name is the key of the value in the FormData of the form.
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

<div class='field'>
  <label for={id}>{label}</label>
  <input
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
    <p id={errorId} class='field-error'>{error}</p>
  {/if}
</div>
