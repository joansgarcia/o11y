import { fireEvent, screen } from '@solidjs/testing-library'
import { expect, it } from 'vitest'
import { apiError, fakeAPI } from '../helpers/api'
import { fill, mount, readDescription } from '../helpers/app'

it('creates the first Admin with the token of the installation URL, then signs in', async () => {
  let sent: unknown
  fakeAPI({
    'POST /api/bootstrap': (body) => {
      sent = body
      return { status: 201 }
    },
    'POST /api/login': () => ({ status: 204 }),
    'GET /api/session': () => ({
      status: 200,
      body: {
        admin: { id: 'a1', email: 'ana@example.com' },
      },
    }),
    'GET /api/projects': () => ({
      status: 200,
      body: { projects: [] },
    }),
    'GET /api/issues?status=open': () => ({
      status: 200,
      body: {
        issues: [],
        counts: {
          open: 0,
          resolved: 0,
          ignored: 0,
          all: 0,
        },
      },
    }),
    'GET /api/version': () => ({
      status: 200,
      body: { version: 'v1.4.0' },
    }),
  })
  mount('/bootstrap?token=abc123')

  fill('Email', 'ana@example.com')
  fill('Password', 'correct horse battery')
  fireEvent.click(screen.getByRole('button', { name: 'Create Admin' }))
  await screen.findByRole('heading', { name: 'Sign in to Trace' })
  fill('Email', 'ana@example.com')
  fill('Password', 'correct horse battery')
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))

  expect(await screen.findByText('Signed in as ana@example.com')).toBeTruthy()
  expect(await screen.findByText('Version v1.4.0')).toBeTruthy()
  expect(sent).toEqual({ token: 'abc123', email: 'ana@example.com', password: 'correct horse battery' })
})

it('shows each field error next to its field', async () => {
  fakeAPI({
    'POST /api/bootstrap': () => apiError(400, 'validation_failed', [
      { field: 'email', code: 'invalid' },
      { field: 'password', code: 'too_short' },
    ]),
  })
  mount('/bootstrap?token=abc123')

  fill('Email', 'ana')
  fill('Password', 'short')
  fireEvent.click(screen.getByRole('button', { name: 'Create Admin' }))

  await screen.findByText('Too short.')
  expect(readDescription(screen.getByLabelText('Email'))).toBe('Enter a valid value.')
  expect(readDescription(screen.getByLabelText('Password'))).toBe('Too short.')
})
