import type { Component } from 'svelte'
import { page } from '$app/state'
import { fireEvent, render, screen } from '@testing-library/svelte'
import AppLayout from '../../src/routes/(app)/+layout.svelte'
import AuthLayout from '../../src/routes/(auth)/+layout.svelte'
import Shell from './Shell.svelte'

// showPage renders a page behind the session, inside its layouts, as the
// router does at the URL at.
export function showPage(component: Component, at = '/', params: Record<string, string> = {}) {
  return show(AppLayout, component, at, params)
}

// showAuthPage renders a page of the login.
export function showAuthPage(component: Component, at = '/') {
  return show(AuthLayout, component, at, {})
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

function show(layout: Component<any>, component: Component, at: string, params: Record<string, string>) {
  page.url = new URL(at, 'http://localhost')
  page.params = params
  return render(Shell, { layout, page: component })
}
