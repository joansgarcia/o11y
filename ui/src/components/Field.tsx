import { createUniqueId, Show } from 'solid-js'

export interface FieldProps {
  // name is the key of the value in the FormData of the form.
  name: string
  label: string
  type: 'email' | 'password' | 'text' | 'number'
  autocomplete: string
  // error is the translated message of the field, shown next to it.
  error: string | undefined
  value?: string
  optional?: boolean
  onInput?: (value: string) => void
}

export function Field(props: FieldProps) {
  const id = createUniqueId()
  const errorId = `${id}-error`

  return (
    <div class="field">
      <label for={id}>{props.label}</label>
      <input
        id={id}
        name={props.name}
        type={props.type}
        autocomplete={props.autocomplete}
        value={props.value ?? ''}
        step={props.type === 'number'
          ? 'any'
          : undefined}
        required={!props.optional}
        aria-invalid={props.error ? 'true' : undefined}
        aria-describedby={props.error ? errorId : undefined}
        onInput={event => props.onInput?.(event.currentTarget.value)}
      />
      <Show when={props.error}>
        {message => <p id={errorId} class="field-error">{message()}</p>}
      </Show>
    </div>
  )
}
