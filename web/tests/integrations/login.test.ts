import { goto } from '$app/navigation'
import { fireEvent, render, screen } from '@testing-library/svelte'
import { expect, test, vi } from 'vitest'
import Login from '../../src/routes/(auth)/login/+page.svelte'

test('a temporary password sends the Admin to choose a new one', async () => {
  stubLogin(401, { error: 'password_change_required' })
  render(Login)

  await signIn('ana@example.com', 'temporary')

  expect(await screen.findByRole('button', { name: /back/i })).toBeTruthy()
  expect(goto).not.toHaveBeenCalled()
})

test('valid credentials open the Issues', async () => {
  stubLogin(204)
  render(Login)

  await signIn('ana@example.com', 'correct horse battery')

  await vi.waitFor(() =>
    expect(goto).toHaveBeenCalledWith('/(app)/issues', { replace: true }),
  )
})

function stubLogin(status: number, body?: unknown) {
  vi.stubGlobal(
    'fetch',
    vi.fn(
      async () => new Response(body ? JSON.stringify(body) : null, { status }),
    ),
  )
}

async function signIn(email: string, password: string) {
  await fireEvent.input(screen.getByLabelText('Email'), {
    target: { value: email },
  })
  await fireEvent.input(screen.getByLabelText('Password'), {
    target: { value: password },
  })
  await fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
}
