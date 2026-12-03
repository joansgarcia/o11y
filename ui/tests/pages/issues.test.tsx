import { fireEvent, screen } from '@solidjs/testing-library'
import { expect, it } from 'vitest'
import { apiError, fakeAPI } from '../helpers/api'
import { mount } from '../helpers/app'

it('sends a visitor without a session to the login', async () => {
  fakeAPI({
    'GET /api/issues': () => apiError(401, 'unauthenticated'),
    'GET /api/version': () => apiError(401, 'unauthenticated'),
  })
  mount('/issues')

  expect(await screen.findByRole('heading', { name: 'Sign in to Trace' })).toBeTruthy()
})

it('signs out and returns to the login', async () => {
  let signedOut = false
  fakeAPI({
    'GET /api/issues': () => ({
      status: 200,
      body: { issues: [] },
    }),
    'GET /api/version': () => ({
      status: 200,
      body: { version: '1.0.0' },
    }),
    'POST /api/logout': () => {
      signedOut = true
      return { status: 204 }
    },
  })
  mount('/issues')

  fireEvent.click(await screen.findByRole('button', { name: 'Sign out' }))

  expect(await screen.findByRole('heading', { name: 'Sign in to Trace' })).toBeTruthy()
  expect(signedOut).toBe(true)
})
