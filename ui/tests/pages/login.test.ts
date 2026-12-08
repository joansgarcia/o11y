import { goto } from '$app/navigation'
import { fireEvent, screen } from '@testing-library/svelte'
import { expect, it } from 'vitest'
import Login from '../../src/routes/(auth)/login/+page.svelte'
import Password from '../../src/routes/(auth)/password/+page.svelte'
import { apiError, fakeAPI } from '../helpers/api'
import { fill, showAuthPage } from '../helpers/app'

it('translates the error code of the API', async () => {
  fakeAPI({
    'POST /api/login': () => apiError(401, 'invalid_credentials'),
  })
  showAuthPage(Login)

  signInWithWrongPassword()

  expect(await screen.findByText('The email or the password is wrong.')).toBeTruthy()
})

it('shows an unknown error code within the generic message', async () => {
  fakeAPI({
    'POST /api/login': () => apiError(429, 'rate_limited'),
  })
  showAuthPage(Login)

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
  const login = showAuthPage(Login)

  fill('Email', 'bea@example.com')
  fill('Password', 'temporary password')
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
  await expect.poll(() => goto).toHaveBeenCalledWith('/password')
  login.unmount()
  showAuthPage(Password)
  expect(await screen.findByText('Your password is temporary: choose a new one to sign in.')).toBeTruthy()
  fill('New password', 'a brand new password')
  fireEvent.click(screen.getByRole('button', { name: 'Change password' }))

  await expect.poll(() => goto).toHaveBeenCalledWith('/login', { replace: true })
  expect(sent).toEqual({ email: 'bea@example.com', current_password: 'temporary password', password: 'a brand new password' })
})

function signInWithWrongPassword() {
  fill('Email', 'ana@example.com')
  fill('Password', 'wrong password')
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
}
