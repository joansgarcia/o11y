import { goto } from '$app/navigation'
import { fireEvent, screen } from '@testing-library/svelte'
import { expect, it } from 'vitest'
import Password from '../../src/routes/(auth)/password/+page.svelte'
import { apiError, fakeAPI } from '../helpers/api'
import { fill, readDescription, showAuthPage } from '../helpers/app'

it('changes the password without a session and asks to sign in again', async () => {
  let sent: unknown
  fakeAPI({
    'POST /api/password': (body) => {
      sent = body
      return { status: 204 }
    },
  })
  showAuthPage(Password)

  changePassword('correct horse battery', 'a brand new password')

  await expect.poll(() => goto).toHaveBeenCalledWith('/login', { replace: true })
  expect(sent).toEqual({ email: 'ana@example.com', current_password: 'correct horse battery', password: 'a brand new password' })
})

it('shows wrong credentials and stays on the page', async () => {
  fakeAPI({
    'POST /api/password': () => apiError(401, 'invalid_credentials'),
  })
  showAuthPage(Password)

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
  showAuthPage(Password)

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
