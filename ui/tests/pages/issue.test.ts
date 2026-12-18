import type { Routes } from '../helpers/api'
import { fireEvent, screen, within } from '@testing-library/svelte'
import { expect, it } from 'vitest'
import Issues from '../../src/routes/(app)/issues/+page.svelte'
import Issue from '../../src/routes/(app)/issues/[id]/+page.svelte'
import { apiError, fakeAPI, ok, signedIn } from '../helpers/api'
import { showPage } from '../helpers/app'

it('links each Issue of the list to its page', async () => {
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
  showPage(Issues)

  const link = await screen.findByRole('link', { name: 'TypeError: x is undefined' })

  expect(link.getAttribute('href')).toBe('/issues/i1')
})

it('shows the header of the Issue and its latest Event', async () => {
  fakeAPI(issueRoutes())
  showIssue()

  expect(await screen.findByRole('heading', { name: 'TypeError: x is undefined' })).toBeTruthy()
  for (const text of [
    'render',
    'Checkout',
    '12,345',
    'Regression',
    'event-3',
  ])
    expect(await screen.findByText(text)).toBeTruthy()
})

it('walks the Events of the Issue and disables the buttons at the ends', async () => {
  fakeAPI(issueRoutes())
  showIssue()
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
  showIssue()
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
  showIssue()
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
  showIssue()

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
    sdk: { name: 'o11y.js', version: '0.3.0' },
    tags: { region: 'eu' },
    extra: { cart: 7 },
  }))
  showIssue()
  await openTab('Context')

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
    'o11y.js 0.3.0',
    'region',
    'eu',
    /"cart": 7/,
  ])
    expect(screen.getByText(text)).toBeTruthy()
})

it('shows the translated error of an Issue that does not exist', async () => {
  localStorage.setItem('o11y.locale', 'es')
  fakeAPI(signedIn({
    'GET /api/projects': () => ok({ projects: [] }),
    'GET /api/issues/nope': () => apiError(404, 'not_found'),
  }))
  showIssue('nope')

  expect((await screen.findByRole('alert')).textContent).toBe('No existe, o ya no existe.')
  expect(screen.queryByRole('heading', { level: 2 })).toBeNull()
})

it('shows the cause chain with only In-app frames until the vendor ones are unfolded', async () => {
  fakeAPI(issueRoutes({
    exceptions: [
      {
        type: 'CheckoutError',
        message: 'payment failed',
        frames: [
          {
            function: 'pay',
            filename: 'src/pay.js',
            lineno: 10,
            colno: 4,
            in_app: true,
          },
          { function: 'dispatch', filename: 'node_modules/redux.js', lineno: 7 },
          { filename: 'node_modules/zone.js', in_app: false },
        ],
      },
      { type: 'TypeError', message: 'card is undefined', frames: null },
    ],
  }))
  showIssue()

  expect(await screen.findByRole('heading', { name: 'CheckoutError: payment failed' })).toBeTruthy()
  expect(screen.getByRole('heading', { name: 'Caused by TypeError: card is undefined' })).toBeTruthy()
  expect(screen.getByText('src/pay.js:10:4').closest('details')).toBeNull()
  const vendor = screen.getByText('node_modules/redux.js:7').closest('details')!
  expect(vendor.open).toBe(false)
  expect(screen.getByText('node_modules/zone.js').closest('details')).toBe(vendor)

  fireEvent.click(screen.getByText('2 vendor frames'))

  expect(vendor.open).toBe(true)
})

it('swaps the frames for the raw stack and back', async () => {
  fakeAPI(issueRoutes({
    exceptions: [
      {
        type: 'TypeError',
        message: 'x is undefined',
        frames: [
          { function: 'render', filename: 'src/app.js', in_app: true },
        ],
        raw_stack: 'TypeError: x is undefined\n    at render (app.js:1:2)',
      },
    ],
  }))
  showIssue()
  const toggle = await screen.findByRole('checkbox', { name: 'Raw stack' })
  expect(screen.queryByText(/at render/)).toBeNull()

  fireEvent.click(toggle)

  expect(await screen.findByText(/at render/)).toBeTruthy()
  expect(screen.queryByText('src/app.js')).toBeNull()

  fireEvent.click(toggle)

  expect(await screen.findByText('src/app.js')).toBeTruthy()
})

it('shows another Event with its frames, not the raw stack the last one was left on', async () => {
  fakeAPI(issueRoutes({
    exceptions: [
      {
        type: 'TypeError',
        message: 'x is undefined',
        frames: [
          { function: 'render', filename: 'src/app.js', in_app: true },
        ],
        raw_stack: 'TypeError: x is undefined\n    at render (app.js:1:2)',
      },
    ],
  }))
  showIssue()
  fireEvent.click(await screen.findByRole('checkbox', { name: 'Raw stack' }))
  await screen.findByText(/at render/)

  fireEvent.click(screen.getByRole('button', { name: 'Older' }))
  await screen.findByText('event-2')

  expect(screen.getByText('src/app.js')).toBeTruthy()
  expect(screen.queryByText(/at render/)).toBeNull()
})

it('lists the Breadcrumbs from the newest, with their offset from the Event', async () => {
  fakeAPI(issueRoutes({
    breadcrumbs: [
      { timestamp: '2026-12-03T09:59:48.500Z', type: 'navigation', message: '/cart' },
      {
        timestamp: '2026-12-03T09:59:59.750Z',
        type: 'http',
        data: { status: 500 },
      },
    ],
  }))
  showIssue()
  await openTab('Breadcrumbs')

  const table = await screen.findByRole('table', { name: 'Breadcrumbs' })
  const rows = within(table).getAllByRole('row').slice(1)
  const cells = rows.map(row => within(row).getAllByRole('cell').slice(1).map(cell => cell.textContent))

  expect(cells).toEqual([
    [
      '-0.25 sec',
      'http',
      '',
      '{"status":500}',
    ],
    ['-11.5 sec', 'navigation', '/cart', ''],
  ])
})

it('shows why the Event was grouped into the Issue', async () => {
  fakeAPI(issueRoutes())
  showIssue()
  await openTab('Context')

  expect(await screen.findByRole('heading', { name: 'Grouping' })).toBeTruthy()
  expect(screen.getByText('type: TypeError')).toBeTruthy()
  expect(screen.getByText('frame: render @ src/app.js')).toBeTruthy()
  expect(screen.getByText('grouping_version').nextElementSibling?.textContent).toBe('7')
})

async function openTab(name: string) {
  fireEvent.mouseDown(await screen.findByRole('tab', { name }))
  fireEvent.click(screen.getByRole('tab', { name }))
}

function showIssue(id = 'i1') {
  showPage(Issue, `/issues/${id}`, { id })
}

function issue(fields: Record<string, unknown> = {}) {
  return {
    id: 'i1',
    project_id: 'p1',
    status: 'open',
    title: 'TypeError: x is undefined',
    culprit: 'render',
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
      grouping_version: 7,
      group_components: ['type: TypeError', 'frame: render @ src/app.js'],
      previous_id: previous,
      next_id: next,
      payload: {
        event_id: `event-${id.slice(1)}`,
        environment: 'production',
        sdk: { name: 'o11y.js', version: '0.3.0' },
        timestamp: '2026-12-03T10:00:00.000Z',
        exceptions: [
          { type: 'Error', message: 'boom', frames: [] },
        ],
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
