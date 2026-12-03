import { fireEvent, screen } from '@solidjs/testing-library'
import { expect, it } from 'vitest'
import { apiError, fakeAPI } from '../helpers/api'
import { fill, mount } from '../helpers/app'

it('translates the error code of the API', async () => {
  fakeAPI({
    'POST /api/login': () => apiError(401, 'invalid_credentials'),
  })
  mount('/login')

  signInWithWrongPassword()

  expect(await screen.findByText('The email or the password is wrong.')).toBeTruthy()
})

it('shows an unknown error code within the generic message', async () => {
  fakeAPI({
    'POST /api/login': () => apiError(429, 'rate_limited'),
  })
  mount('/login')

  signInWithWrongPassword()

  expect(await screen.findByText('Something went wrong (rate_limited).')).toBeTruthy()
})

it('sends an Admin with a temporary password to change it, and back to sign in', async () => {
  let sent: unknown
  fakeAPI({
    'POST /api/login': () => apiError(403, 'password_change_required'),
    'POST /api/password': (body) => {
      sent = body
      return { status: 204 }
    },
  })
  mount('/login')

  fill('Email', 'bea@example.com')
  fill('Password', 'temporary password')
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
  expect(await screen.findByText('Your password is temporary: choose a new one to sign in.')).toBeTruthy()
  fill('New password', 'a brand new password')
  fireEvent.click(screen.getByRole('button', { name: 'Change password' }))

  expect(await screen.findByRole('heading', { name: 'Sign in to Trace' })).toBeTruthy()
  expect(sent).toEqual({ email: 'bea@example.com', current_password: 'temporary password', password: 'a brand new password' })
})

function signInWithWrongPassword() {
  fill('Email', 'ana@example.com')
  fill('Password', 'wrong password')
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
}
