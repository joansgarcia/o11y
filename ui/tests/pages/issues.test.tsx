import { screen } from '@solidjs/testing-library'
import { expect, it } from 'vitest'
import { apiError, fakeAPI } from '../helpers/api'
import { mount } from '../helpers/app'

it('sends a visitor without a session to the login', async () => {
  fakeAPI({
    'GET /api/issues': () => apiError(401, 'unauthenticated'),
    'GET /api/version': () => apiError(401, 'unauthenticated'),
  })
  mount('/')

  expect(await screen.findByRole('heading', { name: 'Sign in to Trace' })).toBeTruthy()
})
