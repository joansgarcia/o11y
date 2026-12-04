import type { Routes } from '../helpers/api'
import { fireEvent, screen } from '@solidjs/testing-library'
import { expect, it } from 'vitest'
import { fakeAPI } from '../helpers/api'
import { mount } from '../helpers/app'

it('greets the Admin and counts the Projects and open Issues', async () => {
  fakeAPI(signedIn({
    projects: [
      {
        id: 'p1',
        name: 'Checkout',
        slug: 'checkout',
        redaction_terms: [],
        rate_limit: null,
      },
    ],
    openIssues: 2,
  }))
  mount('/')

  expect(await screen.findByText('Signed in as ana@example.com')).toBeTruthy()
  expect(screen.getByRole('link', { name: '1 Project' })).toBeTruthy()
  expect(screen.getByRole('link', { name: '2 open Issues' })).toBeTruthy()
})

it('leads an instance without Projects to create the first one', async () => {
  fakeAPI(signedIn({ projects: [], openIssues: 0 }))
  mount('/')

  fireEvent.click(await screen.findByRole('link', { name: 'Create your first Project' }))

  expect(await screen.findByRole('heading', { name: 'Projects' })).toBeTruthy()
})

function signedIn(data: { projects: unknown[], openIssues: number }): Routes {
  return {
    'GET /api/session': () => ({
      status: 200,
      body: {
        admin: { id: 'a1', email: 'ana@example.com' },
      },
    }),
    'GET /api/version': () => ({
      status: 200,
      body: { version: '1.0.0' },
    }),
    'GET /api/projects': () => ({
      status: 200,
      body: { projects: data.projects },
    }),
    'GET /api/issues?status=open': () => ({
      status: 200,
      body: {
        issues: [],
        counts: {
          open: data.openIssues,
          resolved: 0,
          ignored: 0,
          all: data.openIssues,
        },
      },
    }),
  }
}
