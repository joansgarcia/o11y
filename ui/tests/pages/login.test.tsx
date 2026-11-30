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

function signInWithWrongPassword() {
  fill('Email', 'ana@example.com')
  fill('Password', 'wrong password')
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
}
