import type { Routes } from '../helpers/api'
import { fireEvent, screen, within } from '@solidjs/testing-library'
import { expect, it, vi } from 'vitest'
import { apiError, fakeAPI, ok, signedIn } from '../helpers/api'
import { mount } from '../helpers/app'

const counts = {
  open: 2,
  resolved: 1,
  ignored: 0,
  all: 3,
}

it('sends a visitor without a session to the login', async () => {
  fakeAPI({
    'GET /api/projects': () => apiError(401, 'unauthenticated'),
    'GET /api/issues?status=open&sort=last_seen': () => apiError(401, 'unauthenticated'),
    'GET /api/version': () => apiError(401, 'unauthenticated'),
  })
  mount('/issues')

  expect(await screen.findByRole('heading', { name: 'Sign in to Trace' })).toBeTruthy()
})

it('signs out and returns to the login', async () => {
  let signedOut = false
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [],
    'POST /api/logout': () => {
      signedOut = true
      return { status: 204 }
    },
  }))
  mount('/issues')

  fireEvent.click(await screen.findByRole('button', { name: 'Sign out' }))

  expect(await screen.findByRole('heading', { name: 'Sign in to Trace' })).toBeTruthy()
  expect(signedOut).toBe(true)
})

it('shows the open Issues of every Project in a table, with a count per status', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue({ user_count: 3 }),
    ],
  }))
  mount('/issues')

  const row = await screen.findByRole('row', { name: /TypeError: x is undefined/ })

  for (const text of [
    'error',
    'render @ app.js',
    'Checkout',
    '12,345',
    '3',
  ])
    expect(within(row).getByText(text)).toBeTruthy()
  expect(screen.getByRole('tab', { name: 'Open 2' }).getAttribute('aria-selected')).toBe('true')
  expect(screen.getByRole('tab', { name: 'Resolved 1' })).toBeTruthy()
  expect(screen.getByRole('tab', { name: 'Ignored 0' })).toBeTruthy()
  expect(screen.getByRole('tab', { name: 'All 3' })).toBeTruthy()
})

it('reloads the list for another status', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
    ],
    'GET /api/issues?status=resolved&sort=last_seen': [
      issue({ title: 'RangeError: too deep', status: 'resolved' }),
    ],
  }))
  mount('/issues')
  await screen.findByText('TypeError: x is undefined')

  fireEvent.click(screen.getByRole('tab', { name: 'Resolved 1' }))

  expect(await screen.findByText('RangeError: too deep')).toBeTruthy()
  expect(screen.queryByText('TypeError: x is undefined')).toBeNull()
})

it('reloads the list for one Project', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
    ],
    'GET /api/issues?status=open&sort=last_seen&project=p2': [
      issue({ title: 'Error: card declined', project_id: 'p2' }),
    ],
  }))
  mount('/issues')
  await screen.findByText('TypeError: x is undefined')

  fireEvent.change(screen.getByLabelText('Project'), {
    target: { value: 'p2' },
  })

  expect(await screen.findByText('Error: card declined')).toBeTruthy()
})

it('reloads the list in another order', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
    ],
    'GET /api/issues?status=open&sort=users': [
      issue({ title: 'Error: most Users' }),
    ],
  }))
  mount('/issues')
  await screen.findByText('TypeError: x is undefined')

  fireEvent.change(screen.getByLabelText('Sort by'), {
    target: { value: 'users' },
  })

  expect(await screen.findByText('Error: most Users')).toBeTruthy()
})

it('marks a regressed Issue while it is open, and a new one for its first hour', async () => {
  vi.useFakeTimers({
    toFake: ['Date'],
    now: new Date('2026-12-03T10:30:00Z'),
  })
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue({ id: 'i1', title: 'Error: fresh', first_seen: '2026-12-03T09:31:00Z' }),
      issue({ id: 'i2', title: 'Error: old', first_seen: '2026-12-03T09:29:00Z' }),
      issue({
        id: 'i3',
        title: 'Error: back',
        status_changed_at: '2026-12-03T10:00:00Z',
        regressed_at: '2026-12-03T10:00:00Z',
      }),
      issue({
        id: 'i5',
        title: 'Error: reopened by hand',
        status_changed_at: '2026-12-03T10:05:00Z',
        regressed_at: '2026-12-03T10:00:00Z',
      }),
    ],
    'GET /api/issues?status=resolved&sort=last_seen': [
      issue({
        id: 'i4',
        title: 'Error: fixed again',
        status: 'resolved',
        status_changed_at: '2026-12-03T10:00:00Z',
        regressed_at: '2026-12-03T10:00:00Z',
      }),
    ],
  }))
  mount('/issues')

  const marks = async (title: string) => {
    const row = await screen.findByRole('row', {
      name: new RegExp(title),
    })
    return ['New', 'Regression'].filter(mark => within(row).queryByText(mark))
  }

  expect(await marks('Error: fresh')).toEqual(['New'])
  expect(await marks('Error: old')).toEqual([])
  expect(await marks('Error: back')).toEqual(['Regression'])
  expect(await marks('Error: reopened by hand')).toEqual([])
  fireEvent.click(screen.getByRole('tab', { name: 'Resolved 1' }))
  expect(await marks('Error: fixed again')).toEqual([])
})

it('formats numbers and dates in the locale, with ISO 8601 in UTC in the tooltip', async () => {
  localStorage.setItem('trace.locale', 'es')
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
    ],
  }))
  mount('/issues')

  const row = await screen.findByRole('row', { name: /TypeError: x is undefined/ })

  expect(within(row).getByText('12.345')).toBeTruthy()
  expect(screen.getByRole('tab', { name: 'Abierto 2' })).toBeTruthy()
  expect(screen.getByText('1 Issue')).toBeTruthy()
  const lastSeen = within(row).getByText('3 dic 2026, 10:00')
  expect(lastSeen.getAttribute('title')).toBe('2026-12-03T10:00:00.000Z')
})

function issue(fields: Record<string, unknown> = {}) {
  return {
    id: 'i1',
    project_id: 'p1',
    status: 'open',
    title: 'TypeError: x is undefined',
    culprit: 'render @ app.js',
    level: 'error',
    event_count: 12345,
    user_count: 0,
    first_seen: '2026-12-01T09:00:00Z',
    last_seen: '2026-12-03T10:00:00Z',
    status_changed_at: '2026-12-01T09:00:00Z',
    regressed_at: null,
    ...fields,
  }
}

// issueRoutes answers each "GET /api/issues?…" route with its Issues and
// the same counts, next to the Projects every list loads.
function issueRoutes(routes: Record<string, unknown[] | Routes[string]>): Routes {
  return signedIn({
    'GET /api/projects': () => ok({
      projects: [
        {
          id: 'p1',
          name: 'Checkout',
          slug: 'checkout',
          redaction_terms: [],
          rate_limit: null,
        },
        {
          id: 'p2',
          name: 'Billing',
          slug: 'billing',
          redaction_terms: [],
          rate_limit: null,
        },
      ],
    }),
    ...Object.fromEntries(Object.entries(routes).map(([route, reply]) => [
      route,
      Array.isArray(reply)
        ? () => ok({ issues: reply, counts })
        : reply,
    ])),
  })
}
