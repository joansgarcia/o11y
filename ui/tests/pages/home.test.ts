import type { Routes } from '../helpers/api'
import { screen } from '@testing-library/svelte'
import { expect, it } from 'vitest'
import Home from '../../src/routes/(app)/+page.svelte'
import { fakeAPI } from '../helpers/api'
import { showPage } from '../helpers/app'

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
  showPage(Home)

  expect(await screen.findByText('Signed in as ana@example.com')).toBeTruthy()
  expect(screen.getByRole('link', { name: '1 Project' })).toBeTruthy()
  expect(screen.getByRole('link', { name: '2 open Issues' })).toBeTruthy()
  expect(await screen.findByText('Version 1.0.0')).toBeTruthy()
})

it('leads an instance without Projects to create the first one', async () => {
  fakeAPI(signedIn({ projects: [], openIssues: 0 }))
  showPage(Home)

  const link = await screen.findByRole('link', { name: 'Create your first Project' })

  expect(link.getAttribute('href')).toBe('/projects')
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
