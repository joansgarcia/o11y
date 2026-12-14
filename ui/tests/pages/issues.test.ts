import type { Routes } from '../helpers/api'
import { goto } from '$app/navigation'
import { fireEvent, screen, within } from '@testing-library/svelte'
import { flushSync } from 'svelte'
import { expect, it, vi } from 'vitest'
import Issues from '../../src/routes/(app)/issues/+page.svelte'
import { apiError, fakeAPI, ok, signedIn } from '../helpers/api'
import { fill, showPage } from '../helpers/app'
import { FakeEventSource, stream } from '../helpers/realtime'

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
  showPage(Issues)

  await expect.poll(() => goto).toHaveBeenCalledWith('/login', { replace: true })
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
  showPage(Issues)

  fireEvent.click(await screen.findByRole('button', { name: 'Sign out' }))

  await expect.poll(() => goto).toHaveBeenCalledWith('/login', { replace: true })
  expect(signedOut).toBe(true)
})

it('shows the open Issues of every Project in a table, with a count per status', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue({ user_count: 3 }),
    ],
  }))
  showPage(Issues)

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
  showPage(Issues)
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
  showPage(Issues)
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
  showPage(Issues)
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
  showPage(Issues)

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

it('drops the new mark when the first hour ends with the page open', async () => {
  vi.useFakeTimers({
    toFake: ['Date', 'setInterval', 'clearInterval'],
    now: new Date('2026-12-03T10:30:00Z'),
  })
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue({ first_seen: '2026-12-03T09:31:00Z' }),
    ],
  }))
  showPage(Issues)
  const row = await screen.findByRole('row', { name: /TypeError: x is undefined/ })
  expect(within(row).queryByText('New')).toBeTruthy()

  vi.advanceTimersByTime(60 * 1000)
  flushSync()

  expect(within(row).queryByText('New')).toBeNull()
})

it('formats numbers and dates in the locale, with ISO 8601 in UTC in the tooltip', async () => {
  localStorage.setItem('o11y.locale', 'es')
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
    ],
  }))
  showPage(Issues)

  const row = await screen.findByRole('row', { name: /TypeError: x is undefined/ })

  expect(within(row).getByText('12.345')).toBeTruthy()
  expect(screen.getByRole('tab', { name: 'Abierto 2' })).toBeTruthy()
  expect(screen.getByText('1 Issue')).toBeTruthy()
  const lastSeen = within(row).getByText('3 dic 2026, 10:00')
  expect(lastSeen.getAttribute('title')).toBe('2026-12-03T10:00:00.000Z')
})

it('adds the row of a new Issue that matches the view, and ignores one that does not', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
    ],
    'GET /api/issues?status=open&sort=last_seen&project=p1': [
      issue(),
    ],
  }))
  showPage(Issues)
  await screen.findByText('TypeError: x is undefined')
  fireEvent.change(screen.getByLabelText('Project'), {
    target: { value: 'p1' },
  })
  await screen.findByText('TypeError: x is undefined')

  stream().send('issue.created', issue({ id: 'i2', project_id: 'p2', title: 'Error: of Billing' }))
  stream().send('issue.created', issue({ id: 'i3', title: 'Error: of Checkout', last_seen: '2026-12-03T11:00:00Z' }))

  expect(await screen.findByText('Error: of Checkout')).toBeTruthy()
  expect(screen.queryByText('Error: of Billing')).toBeNull()
})

it('updates the row of an Issue, moves it to its place and flashes it', async () => {
  const older = issue({ id: 'i2', title: 'Error: older', last_seen: '2026-12-03T09:00:00Z' })
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
      older,
    ],
  }))
  showPage(Issues)
  const row = await screen.findByRole('row', { name: /Error: older/ })

  stream().send('issue.updated', { ...older, event_count: 20000, last_seen: '2026-12-03T11:00:00Z' })

  const [, first, second] = screen.getAllByRole('row')
  expect(first).toBe(row)
  expect(within(row).getByText('20,000')).toBeTruthy()
  expect(row.classList.contains('flash')).toBe(true)
  expect(second!.classList.contains('flash')).toBe(false)
})

it('removes an Issue that leaves the status of the tab and loads the counts again', async () => {
  let loads = 0
  fakeAPI(issueRoutes({
    'GET /api/issues?status=resolved&sort=last_seen': () => ok(loads++ === 0
      ? {
          issues: [
            issue({ status: 'resolved' }),
          ],
          counts,
        }
      : {
          issues: [],
          counts: { ...counts, open: 3, resolved: 0 },
        }),
    'GET /api/issues?status=open&sort=last_seen': [],
  }))
  showPage(Issues)
  fireEvent.click(await screen.findByRole('tab', { name: 'Resolved 1' }))
  await screen.findByText('TypeError: x is undefined')

  stream().send('issue.regressed', issue({ event_count: 12346 }))

  expect(await screen.findByRole('tab', { name: 'Open 3' })).toBeTruthy()
  expect(screen.queryByText('TypeError: x is undefined')).toBeNull()
})

it.each(['ready', 'resync'])('loads the view again on %s', async (kind) => {
  let title = 'Error: before'
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': () => ok({
      issues: [
        issue({ title }),
      ],
      counts,
    }),
  }))
  showPage(Issues)
  const row = await screen.findByRole('row', { name: /Error: before/ })
  title = 'Error: after'

  stream().send(kind)

  expect(await screen.findByText('Error: after')).toBeTruthy()
  expect(screen.getAllByRole('row')[1]).toBe(row)
})

it('keeps a Signal that arrives while an older answer is on its way', async () => {
  let release = () => {}
  const released = new Promise<void>(resolve => release = resolve)
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
    ],
  }))
  const fetchNow = fetch
  vi.stubGlobal('fetch', async (input: string, init?: RequestInit) => {
    const response = await fetchNow(input, init)
    if (input.startsWith('/api/issues'))
      await released
    return response
  })
  showPage(Issues)
  await screen.findByRole('heading', { name: 'Issues' })

  stream().send('issue.updated', issue({ event_count: 20000 }))
  release()

  expect(await screen.findByText('20,000')).toBeTruthy()
})

it('says whether the list is live or reconnecting', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [],
  }))
  showPage(Issues)
  await screen.findByRole('tab', { name: 'Open 2' })

  stream().send('ready')
  expect(screen.getByRole('status').textContent).toBe('Live')
  stream().drop()
  expect(screen.getByRole('status').textContent).toBe('Reconnecting…')
  stream().send('ready')
  expect(screen.getByRole('status').textContent).toBe('Live')
})

it('closes the stream on pagehide, and loads again when the page is restored', async () => {
  let title = 'Error: before'
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': () => ok({
      issues: [
        issue({ title }),
      ],
      counts,
    }),
  }))
  showPage(Issues)
  await screen.findByText('Error: before')
  const first = stream()
  first.send('ready')

  window.dispatchEvent(new PageTransitionEvent('pagehide', { persisted: true }))
  flushSync()
  expect(first.readyState).toBe(FakeEventSource.CLOSED)
  expect(screen.getByRole('status').textContent).toBe('Reconnecting…')

  title = 'Error: after'
  window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true }))

  expect(await screen.findByText('Error: after')).toBeTruthy()
  expect(stream()).not.toBe(first)
  expect(stream().readyState).not.toBe(FakeEventSource.CLOSED)
})

it('sends the Admin to the login when the stream is refused for lack of a session', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [],
    'GET /api/session': () => apiError(401, 'unauthenticated'),
  }))
  showPage(Issues)
  await screen.findByRole('tab', { name: 'Open 2' })

  stream().drop()
  stream().refuse()

  await expect.poll(() => goto).toHaveBeenCalledWith('/login', { replace: true })
})

it('opens the stream again after a refusal that keeps the session', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [],
    'GET /api/session': () => ok({}),
  }))
  showPage(Issues)
  await screen.findByRole('tab', { name: 'Open 2' })
  const refused = stream()
  vi.useFakeTimers()

  refused.refuse()
  await vi.advanceTimersByTimeAsync(3000)

  expect(stream()).not.toBe(refused)
})

it('names the Project of an Issue whose Project is newer than the page', async () => {
  const projects = [
    { id: 'p1', name: 'Checkout' },
  ]
  const issues: unknown[] = []
  fakeAPI(issueRoutes({
    'GET /api/projects': () => ok({
      projects: [...projects],
    }),
    'GET /api/issues?status=open&sort=last_seen': () => ok({ issues, counts }),
  }))
  showPage(Issues)
  await screen.findByRole('tab', { name: 'Open 2' })
  projects.push({ id: 'p3', name: 'Search' })
  issues.push(issue({ project_id: 'p3' }))

  stream().send('issue.created', issues[0])

  expect(await screen.findByRole('cell', { name: 'Search' })).toBeTruthy()
})

it('loads the view again, instead of writing a Signal into rows of another view, after a failed load', async () => {
  let loads = 0
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
    ],
    'GET /api/issues?status=all&sort=last_seen': () => loads++ === 0
      ? apiError(500, 'internal_error')
      : ok({
          issues: [
            issue({ title: 'Error: of All' }),
          ],
          counts,
        }),
  }))
  showPage(Issues)
  await screen.findByText('TypeError: x is undefined')
  fireEvent.click(screen.getByRole('tab', { name: 'All 3' }))
  await screen.findByRole('alert')

  stream().send('issue.updated', issue({ event_count: 20000 }))

  expect(await screen.findByText('Error: of All')).toBeTruthy()
  expect(screen.queryByRole('alert')).toBeNull()
})

it('adds the next page below the rows shown, until the last one', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': () => ok({
      issues: [
        issue(),
      ],
      counts,
      next_cursor: 'c1',
    }),
    'GET /api/issues?status=open&sort=last_seen&cursor=c1': () => ok({
      issues: [
        issue({ id: 'i2', title: 'Error: of page two' }),
      ],
      counts,
      next_cursor: null,
    }),
  }))
  showPage(Issues)
  await screen.findByText('1 of 2 Issues')

  fireEvent.click(screen.getByRole('button', { name: 'Load more' }))

  expect(await screen.findByText('Error: of page two')).toBeTruthy()
  expect(screen.getByText('TypeError: x is undefined')).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Load more' })).toBeNull()
})

it('keeps the pages already loaded when it loads the view again', async () => {
  const first = issue()
  const second = issue({ id: 'i2', title: 'Error: of page two' })
  const many = Array.from({ length: 49 }, (_, n) => issue({ id: `m${n}`, title: `Error: number ${n}` }))
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': () => ok({
      issues: [first, ...many],
      counts,
      next_cursor: 'c1',
    }),
    'GET /api/issues?status=open&sort=last_seen&cursor=c1': () => ok({
      issues: [second],
      counts,
      next_cursor: null,
    }),
    'GET /api/issues?status=open&sort=last_seen&limit=51': () => ok({
      issues: [
        first,
        ...many,
        { ...second, title: 'Error: loaded again' },
      ],
      counts,
      next_cursor: null,
    }),
  }))
  showPage(Issues)
  fireEvent.click(await screen.findByRole('button', { name: 'Load more' }))
  await screen.findByText('Error: of page two')

  stream().send('resync')

  expect(await screen.findByText('Error: loaded again')).toBeTruthy()
})

it('leaves an Issue of a later page out until its turn', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': () => ok({
      issues: [
        issue(),
      ],
      counts,
      next_cursor: 'c1',
    }),
  }))
  showPage(Issues)
  await screen.findByText('TypeError: x is undefined')

  stream().send('issue.updated', issue({ id: 'i2', title: 'Error: further down', last_seen: '2026-12-02T10:00:00Z' }))

  expect(screen.queryByText('Error: further down')).toBeNull()
})

it('searches the Issues for the text typed', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
    ],
    'GET /api/issues?status=open&sort=last_seen&q=too%20deep': [
      issue({ title: 'RangeError: too deep' }),
    ],
  }))
  showPage(Issues)
  await screen.findByText('TypeError: x is undefined')

  fill('Search', ' too deep ')

  expect(await screen.findByText('RangeError: too deep')).toBeTruthy()
  expect(screen.queryByText('TypeError: x is undefined')).toBeNull()
})

it('adds a new Issue to a search only if its title matches', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [],
    'GET /api/issues?status=open&sort=last_seen&q=DECLINED': [
      issue({ title: 'Error: card declined' }),
    ],
  }))
  showPage(Issues)
  await screen.findByRole('tab', { name: 'Open 2' })
  fill('Search', 'DECLINED')
  await screen.findByText('Error: card declined')

  stream().send('issue.created', issue({ id: 'i2', title: 'Error: timeout', last_seen: '2026-12-03T11:00:00Z' }))
  stream().send('issue.created', issue({ id: 'i3', title: 'Error: refund Declined', last_seen: '2026-12-03T11:00:00Z' }))

  expect(await screen.findByText('Error: refund Declined')).toBeTruthy()
  expect(screen.queryByText('Error: timeout')).toBeNull()
})

it('keeps more rows than one page of the API takes when it loads the view again', async () => {
  const rows = Array.from({ length: 500 }, (_, n) => issue({ id: `m${n}`, title: `Error: number ${n}` }))
  const last = issue({ id: 'i2', title: 'Error: the last one' })
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': () => ok({ issues: rows, counts, next_cursor: 'c1' }),
    'GET /api/issues?status=open&sort=last_seen&cursor=c1': () => ok({
      issues: [last],
      counts,
      next_cursor: null,
    }),
    'GET /api/issues?status=open&sort=last_seen&limit=500': () => ok({ issues: rows, counts, next_cursor: 'c2' }),
    'GET /api/issues?status=open&sort=last_seen&cursor=c2': () => ok({
      issues: [
        { ...last, title: 'Error: loaded again' },
      ],
      counts,
      next_cursor: null,
    }),
  }))
  showPage(Issues)
  fireEvent.click(await screen.findByRole('button', { name: 'Load more' }))
  await screen.findByText('Error: the last one')

  stream().send('resync')

  expect(await screen.findByText('Error: loaded again', {}, { timeout: 5000 })).toBeTruthy()
}, 20000)

it('keeps offering more rows after a reload that failed', async () => {
  let loads = 0
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': () => loads++ === 0
      ? ok({
          issues: [
            issue(),
          ],
          counts,
          next_cursor: 'c1',
        })
      : apiError(500, 'internal_error'),
  }))
  showPage(Issues)
  await screen.findByText('TypeError: x is undefined')

  stream().send('resync')
  await screen.findByRole('alert')

  expect(screen.getByRole('button', { name: 'Load more' })).toBeTruthy()
})

it('loads the rows shown again, with the next ones, after the next page failed', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': () => ok({
      issues: [
        issue(),
      ],
      counts,
      next_cursor: 'c1',
    }),
    'GET /api/issues?status=open&sort=last_seen&cursor=c1': () => apiError(500, 'internal_error'),
    'GET /api/issues?status=open&sort=last_seen&limit=51': () => ok({
      issues: [
        issue({ title: 'Error: changed meanwhile' }),
      ],
      counts,
      next_cursor: null,
    }),
  }))
  showPage(Issues)
  const more = await screen.findByRole('button', { name: 'Load more' })
  fireEvent.click(more)
  await screen.findByRole('alert')

  fireEvent.click(more)

  expect(await screen.findByText('Error: changed meanwhile')).toBeTruthy()
})

it('does not take a click for more rows while it loads', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': () => ok({
      issues: [
        issue(),
      ],
      counts,
      next_cursor: 'c1',
    }),
  }))
  showPage(Issues)
  const more = await screen.findByRole('button', { name: 'Load more' })

  stream().send('resync')

  expect(more.hasAttribute('disabled')).toBe(true)
  await expect.poll(() => more.hasAttribute('disabled')).toBe(false)
})

it('cancels the request of a view that was left before its answer', async () => {
  fakeAPI(issueRoutes({
    'GET /api/issues?status=open&sort=last_seen': [
      issue(),
    ],
    'GET /api/issues?status=resolved&sort=last_seen': [],
    'GET /api/issues?status=ignored&sort=last_seen': [],
  }))
  const fetchNow = fetch
  const sent: { url: string, signal: AbortSignal | null | undefined }[] = []
  vi.stubGlobal('fetch', async (input: string, init?: RequestInit) => {
    sent.push({ url: input, signal: init?.signal })
    return fetchNow(input, init)
  })
  showPage(Issues)
  await screen.findByText('TypeError: x is undefined')

  fireEvent.click(screen.getByRole('tab', { name: 'Resolved 1' }))
  fireEvent.click(screen.getByRole('tab', { name: 'Ignored 0' }))

  expect(sent.find(r => r.url.includes('resolved'))?.signal?.aborted).toBe(true)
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
