import { goto } from '$app/navigation'
import { fireEvent, screen } from '@testing-library/svelte'
import { expect, it } from 'vitest'
import Bootstrap from '../../src/routes/(auth)/bootstrap/+page.svelte'
import { apiError, fakeAPI } from '../helpers/api'
import { fill, readDescription, showAuthPage } from '../helpers/app'

it('creates the first Admin with the token of the installation URL, then asks to sign in', async () => {
  let sent: unknown
  fakeAPI({
    'POST /api/bootstrap': (body) => {
      sent = body
      return { status: 201 }
    },
  })
  showBootstrap()

  fill('Email', 'ana@example.com')
  fill('Password', 'correct horse battery')
  fireEvent.click(screen.getByRole('button', { name: 'Create Admin' }))

  await expect.poll(() => goto).toHaveBeenCalledWith('/login', { replace: true })
  expect(sent).toEqual({ token: 'abc123', email: 'ana@example.com', password: 'correct horse battery' })
})

it('asks for the installation URL when the address has no token', async () => {
  fakeAPI({})
  showAuthPage(Bootstrap, '/bootstrap')

  expect(await screen.findByText('Open the installation URL from the server log to create the first Admin.')).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Create Admin' })).toBeNull()
})

it('shows each field error next to its field', async () => {
  fakeAPI({
    'POST /api/bootstrap': () => apiError(400, 'validation_failed', [
      { field: 'email', code: 'invalid' },
      { field: 'password', code: 'too_short' },
    ]),
  })
  showBootstrap()

  fill('Email', 'ana')
  fill('Password', 'short')
  fireEvent.click(screen.getByRole('button', { name: 'Create Admin' }))

  await screen.findByText('Too short.')
  expect(readDescription(screen.getByLabelText('Email'))).toBe('Enter a valid value.')
  expect(readDescription(screen.getByLabelText('Password'))).toBe('Too short.')
})

function showBootstrap() {
  showAuthPage(Bootstrap, '/bootstrap?token=abc123')
}
