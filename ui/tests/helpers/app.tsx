import { memoryHistory } from '@solidjs/router'
import { fireEvent, render, screen } from '@solidjs/testing-library'
import { App } from '../../src/App'
import { detectLocale } from '../../src/i18n'

// mount starts the app at path the way the entry point does.
export function mount(path: string) {
  detectLocale()
  render(() => <App history={memoryHistory(path)} />)
}

export function fill(label: string, value: string) {
  fireEvent.input(screen.getByLabelText(label), {
    target: { value },
  })
}

export function readDescription(input: HTMLElement): string | undefined {
  const id = input.getAttribute('aria-describedby')
  return id
    ? document.getElementById(id)?.textContent ?? undefined
    : undefined
}
