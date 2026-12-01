import { fireEvent, screen } from '@solidjs/testing-library'
import { expect, it } from 'vitest'
import { apiError, fakeAPI } from '../helpers/api'
import { fill, mount, readDescription } from '../helpers/app'

it('is reached from the login', async () => {
  mount('/login')

  fireEvent.click(screen.getByRole('link', { name: 'Change password' }))

  expect(await screen.findByRole('heading', { name: 'Change your password' })).toBeTruthy()
})

it('changes the password without a session and asks to sign in again', async () => {
  let sent: unknown
  fakeAPI({
    'POST /api/password': (body) => {
      sent = body
      return { status: 204 }
    },
  })
  mount('/password')

  changePassword('correct horse battery', 'a brand new password')

  expect(await screen.findByRole('heading', { name: 'Sign in to Trace' })).toBeTruthy()
  expect(sent).toEqual({ email: 'ana@example.com', current_password: 'correct horse battery', password: 'a brand new password' })
})

it('shows wrong credentials and stays on the page', async () => {
  fakeAPI({
    'POST /api/password': () => apiError(401, 'invalid_credentials'),
  })
  mount('/password')

  changePassword('wrong password', 'a brand new password')

  expect(await screen.findByText('The email or the current password is wrong.')).toBeTruthy()
  expect(screen.getByRole('heading', { name: 'Change your password' })).toBeTruthy()
})

it('shows a short new password next to its field', async () => {
  fakeAPI({
    'POST /api/password': () => apiError(400, 'validation_failed', [
      { field: 'password', code: 'too_short' },
    ]),
  })
  mount('/password')

  changePassword('correct horse battery', 'short')

  await screen.findByText('Some fields are not valid.')
  expect(readDescription(screen.getByLabelText('New password'))).toBe('Too short.')
})

function changePassword(current: string, next: string) {
  fill('Email', 'ana@example.com')
  fill('Current password', current)
  fill('New password', next)
  fireEvent.click(screen.getByRole('button', { name: 'Change password' }))
}
