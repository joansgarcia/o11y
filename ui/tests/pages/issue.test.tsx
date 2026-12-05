import type { Routes } from '../helpers/api'
import { fireEvent, screen } from '@solidjs/testing-library'
import { expect, it } from 'vitest'
import { apiError, fakeAPI, ok, signedIn } from '../helpers/api'
import { mount } from '../helpers/app'

it('opens an Issue from the list, with its header and its latest Event', async () => {
  fakeAPI({
    ...issueRoutes(),
    'GET /api/issues?status=open&sort=last_seen': () => ok({
      issues: [
        issue(),
      ],
      counts: {
        open: 1,
        resolved: 0,
        ignored: 0,
        all: 1,
      },
    }),
  })
  mount('/issues')

  fireEvent.click(await screen.findByRole('link', { name: 'TypeError: x is undefined' }))

  expect(await screen.findByRole('heading', { name: 'TypeError: x is undefined' })).toBeTruthy()
  for (const text of [
    'render @ app.js',
    'Checkout',
    '12,345',
    'Regression',
    'event-3',
  ])
    expect(await screen.findByText(text)).toBeTruthy()
})

it('walks the Events of the Issue and disables the buttons at the ends', async () => {
  fakeAPI(issueRoutes())
  mount('/issues/i1')
  await screen.findByText('event-3')
  const disabled = () => ['Older', 'Newer'].filter(name => screen.getByRole<HTMLButtonElement>('button', { name }).disabled)
  expect(disabled()).toEqual(['Newer'])

  fireEvent.click(screen.getByRole('button', { name: 'Older' }))
  await screen.findByText('event-2')
  expect(disabled()).toEqual([])
  fireEvent.click(screen.getByRole('button', { name: 'Older' }))
  await screen.findByText('event-1')
  expect(disabled()).toEqual(['Older'])
  fireEvent.click(screen.getByRole('button', { name: 'Newer' }))
  await screen.findByText('event-2')
  fireEvent.click(screen.getByRole('button', { name: 'Latest' }))

  expect(await screen.findByText('event-3')).toBeTruthy()
})

it('loads with Latest an Event received after the page opened', async () => {
  const routes = issueRoutes()
  fakeAPI(routes)
  mount('/issues/i1')
  await screen.findByText('event-3')
  routes['GET /api/issues/i1/events/latest'] = issueRoutes({ event_id: 'event-4' })['GET /api/issues/i1/events/latest']!

  fireEvent.click(screen.getByRole('button', { name: 'Latest' }))

  expect(await screen.findByText('event-4')).toBeTruthy()
})

it('returns to the latest Event after one fails to load', async () => {
  fakeAPI({
    ...issueRoutes(),
    'GET /api/issues/i1/events/e2': () => apiError(404, 'not_found'),
  })
  mount('/issues/i1')
  await screen.findByText('event-3')

  fireEvent.click(screen.getByRole('button', { name: 'Older' }))
  await screen.findByRole('alert')
  fireEvent.click(screen.getByRole('button', { name: 'Latest' }))

  expect(await screen.findByText('event-3')).toBeTruthy()
})

it('changes the status of the Issue', async () => {
  let sent: unknown
  fakeAPI({
    ...issueRoutes(),
    'PUT /api/issues/i1/status': (body) => {
      sent = body
      return ok({
        issue: issue({ status: 'resolved' }),
      })
    },
  })
  mount('/issues/i1')

  fireEvent.click(await screen.findByRole('button', { name: 'Resolve' }))

  expect(await screen.findByRole('button', { name: 'Reopen' })).toBeTruthy()
  expect(screen.getByText('Resolved')).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Resolve' })).toBeNull()
  expect(screen.queryByText('Regression')).toBeNull()
  expect(sent).toEqual({ status: 'resolved' })
})

it('shows every context field the Event has', async () => {
  fakeAPI(issueRoutes({
    environment: 'staging',
    release: 'shop@1.4.0',
    handled: false,
    mechanism: 'onerror',
    request: { method: 'POST', url: 'https://shop.example/cart' },
    user: { id: 'user-42' },
    contexts: {
      runtime: { name: 'node', version: '24' },
      browser: { name: 'Firefox' },
      os: { name: 'Linux' },
    },
    sdk: { name: 'trace.js', version: '0.3.0' },
    tags: { region: 'eu' },
    extra: { cart: 7 },
  }))
  mount('/issues/i1')
  await screen.findByText('event-3')

  for (const text of [
    'staging',
    'shop@1.4.0',
    'No',
    'onerror',
    'POST https://shop.example/cart',
    'user-42',
    'name: node, version: 24',
    'name: Firefox',
    'name: Linux',
    'trace.js 0.3.0',
    'region',
    'eu',
    /"cart": 7/,
  ])
    expect(screen.getByText(text)).toBeTruthy()
})

it('shows the translated error of an Issue that does not exist', async () => {
  localStorage.setItem('trace.locale', 'es')
  fakeAPI(signedIn({
    'GET /api/projects': () => ok({ projects: [] }),
    'GET /api/issues/nope': () => apiError(404, 'not_found'),
  }))
  mount('/issues/nope')

  expect((await screen.findByRole('alert')).textContent).toBe('No existe, o ya no existe.')
  expect(screen.queryByRole('heading', { level: 2 })).toBeNull()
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
    user_count: 3,
    first_seen: '2026-12-01T09:00:00Z',
    last_seen: '2026-12-03T10:00:00Z',
    status_changed_at: '2026-12-02T10:00:00Z',
    regressed_at: '2026-12-02T10:00:00Z',
    ...fields,
  }
}

function issueRoutes(payload: Record<string, unknown> = {}): Routes {
  const event = (id: string, previous: string | null, next: string | null) => () => ok({
    event: {
      id,
      received_at: '2026-12-03T10:00:00Z',
      grouping_version: 1,
      group_components: [],
      previous_id: previous,
      next_id: next,
      payload: {
        event_id: `event-${id.slice(1)}`,
        environment: 'production',
        sdk: { name: 'trace.js', version: '0.3.0' },
        ...payload,
      },
    },
  })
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
      ],
    }),
    'GET /api/issues/i1': () => ok({
      issue: issue(),
    }),
    'GET /api/issues/i1/events/latest': event('e3', 'e2', null),
    'GET /api/issues/i1/events/e2': event('e2', 'e1', 'e3'),
    'GET /api/issues/i1/events/e1': event('e1', null, 'e2'),
  })
}
