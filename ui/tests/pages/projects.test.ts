import { goto } from '$app/navigation'
import { fireEvent, screen, within } from '@testing-library/svelte'
import { expect, it, vi } from 'vitest'
import Projects from '../../src/routes/(app)/projects/+page.svelte'
import Project from '../../src/routes/(app)/projects/[id]/+page.svelte'
import { apiError, fakeAPI, ok, signedIn } from '../helpers/api'
import { fill, readDescription, showPage } from '../helpers/app'

const checkout = {
  id: 'p1',
  name: 'Checkout',
  slug: 'checkout',
  redaction_terms: [],
  rate_limit: null,
}
const defaultKey = {
  id: 'k1',
  label: 'default',
  last_digits: 'GHIJ',
  created_at: '2026-12-01T10:00:00Z',
  last_used_at: null,
}
const createdDefaultKey = {
  ...defaultKey,
  key: 'o11y_0123456789abcdefghijABCDEFGHIJ',
}

it('creates a Project and shows its default Ingest Key at once', async () => {
  let sent: unknown
  fakeAPI(signedIn({
    'GET /api/projects': () => ok({ projects: [] }),
    'POST /api/projects': (body) => {
      sent = body
      return {
        status: 201,
        body: { project: checkout, key: createdDefaultKey },
      }
    },
    'GET /api/projects/p1': () => ok({ project: checkout }),
    'GET /api/projects/p1/keys': () => ok({
      keys: [defaultKey],
    }),
  }))
  const list = showPage(Projects)

  await screen.findByText('No Projects yet.')
  fill('Name', 'Checkout')
  fill('Slug (a-z, 0-9 and -)', 'checkout')
  fireEvent.click(screen.getByRole('button', { name: 'Create Project' }))
  await expect.poll(() => goto).toHaveBeenCalledWith('/projects/p1')
  list.unmount()
  showProject()

  expect(await screen.findByText(createdDefaultKey.key)).toBeTruthy()
  expect(screen.getByRole('cell', { name: 'o11y_****GHIJ' })).toBeTruthy()
  expect(sent).toEqual({ name: 'Checkout', slug: 'checkout' })
})

it('shows a taken slug next to its field', async () => {
  fakeAPI(signedIn({
    'GET /api/projects': () => ok({
      projects: [checkout],
    }),
    'POST /api/projects': () => apiError(400, 'validation_failed', [
      { field: 'slug', code: 'taken' },
    ]),
  }))
  showPage(Projects)

  await screen.findByRole('link', { name: 'Checkout' })
  fill('Name', 'Checkout again')
  fill('Slug (a-z, 0-9 and -)', 'checkout')
  fireEvent.click(screen.getByRole('button', { name: 'Create Project' }))

  await screen.findByText('Some fields are not valid.')
  expect(readDescription(screen.getByLabelText('Slug (a-z, 0-9 and -)'))).toBe('Already in use.')
})

it('revokes an Ingest Key and drops it from the list', async () => {
  const staging = {
    ...defaultKey,
    id: 'k2',
    label: 'staging',
    last_digits: 'ing0',
    last_used_at: '2026-12-01T11:00:00Z',
  }
  let revoked = false
  fakeAPI(signedIn({
    'GET /api/projects/p1': () => ok({ project: checkout }),
    'GET /api/projects/p1/keys': () => ok({
      keys: [defaultKey, staging],
    }),
    'DELETE /api/projects/p1/keys/k2': () => {
      revoked = true
      return { status: 204 }
    },
  }))
  showProject()

  fireEvent.click(await screen.findByRole('button', { name: 'Revoke staging' }))
  expect(await screen.findByText('SDKs that use this key will stop sending Events.')).toBeTruthy()
  expect(revoked).toBe(false)
  fireEvent.click(screen.getByRole('button', { name: 'Yes, revoke' }))

  await expect.poll(() => screen.queryByText('o11y_****ing0')).toBeNull()
  expect(screen.getByText('o11y_****GHIJ')).toBeTruthy()
  expect(revoked).toBe(true)
})

it('warns before revoking the last Ingest Key', async () => {
  fakeAPI(signedIn({
    'GET /api/projects/p1': () => ok({ project: checkout }),
    'GET /api/projects/p1/keys': () => ok({
      keys: [defaultKey],
    }),
  }))
  showProject()

  fireEvent.click(await screen.findByRole('button', { name: 'Revoke default' }))

  expect(await screen.findByText('This is the last Ingest Key: the Project stops receiving Events until you create another one.')).toBeTruthy()
})

it('adds an Ingest Key with a label', async () => {
  const added = {
    ...defaultKey,
    id: 'k3',
    label: 'mobile',
    key: 'o11y_mobilemobilemobilemobilemobil',
    last_digits: 'obil',
  }
  let sent: unknown
  fakeAPI(signedIn({
    'GET /api/projects/p1': () => ok({ project: checkout }),
    'GET /api/projects/p1/keys': () => ok({
      keys: [defaultKey],
    }),
    'POST /api/projects/p1/keys': (body) => {
      sent = body
      return {
        status: 201,
        body: { key: added },
      }
    },
  }))
  showProject()

  await screen.findByText('o11y_****GHIJ')
  fill('Label', 'mobile')
  fireEvent.click(screen.getByRole('button', { name: 'Create Ingest Key' }))

  expect(await screen.findByText(added.key)).toBeTruthy()
  expect(screen.getByRole('cell', { name: 'o11y_****obil' })).toBeTruthy()
  expect(sent).toEqual({ label: 'mobile' })
})

it('warns that changing the slug can break build scripts', async () => {
  fakeAPI(signedIn({
    'GET /api/projects/p1': () => ok({ project: checkout }),
    'GET /api/projects/p1/keys': () => ok({
      keys: [defaultKey],
    }),
  }))
  showProject()
  await screen.findByRole('heading', { name: 'Checkout' })
  const warning = 'Changing the slug can break your build scripts. Proceed carefully.'
  expect(screen.queryByText(warning)).toBeNull()

  fill('Slug (a-z, 0-9 and -)', 'payments')

  expect(await screen.findByText(warning)).toBeTruthy()
})

it('saves the Redaction terms and the rate limit', async () => {
  let sent: unknown
  fakeAPI(signedIn({
    'GET /api/projects/p1': () => ok({ project: checkout }),
    'GET /api/projects/p1/keys': () => ok({
      keys: [defaultKey],
    }),
    'PUT /api/projects/p1': (body) => {
      sent = body
      return ok({
        project: {
          ...checkout,
          redaction_terms: ['orderref', 'iban'],
          rate_limit: 50,
        },
      })
    },
  }))
  showProject()

  await screen.findByRole('heading', { name: 'Checkout' })
  fill('Extra Redaction terms, comma-separated', 'orderref, iban')
  fill('Rate limit in Events/s (empty for the default)', '50')
  fireEvent.click(screen.getByRole('button', { name: 'Save' }))

  expect(await screen.findByText('Saved.')).toBeTruthy()
  expect(sent).toEqual({
    name: 'Checkout',
    slug: 'checkout',
    redaction_terms: ['orderref', 'iban'],
    rate_limit: 50,
  })
})

it('lists the Ingest Keys masked, with when they were created and last used', async () => {
  vi.useFakeTimers({
    toFake: ['Date'],
  })
  vi.setSystemTime(new Date('2026-12-02T11:00:00Z'))
  const used = {
    ...defaultKey,
    id: 'k2',
    label: 'staging',
    last_digits: 'ing0',
    last_used_at: '2026-12-01T10:00:00Z',
  }
  fakeAPI(signedIn({
    'GET /api/projects/p1': () => ok({ project: checkout }),
    'GET /api/projects/p1/keys': () => ok({
      keys: [defaultKey, used],
    }),
  }))
  showProject()

  const rows = await screen.findAllByRole('row')

  expect(rows.slice(1).map(row => [
    ...row.querySelectorAll('td'),
  ].slice(0, 4).map(cell => cell.textContent))).toEqual([
    [
      'default',
      'o11y_****GHIJ',
      'Dec 1, 2026',
      'Never',
    ],
    [
      'staging',
      'o11y_****ing0',
      'Dec 1, 2026',
      'yesterday',
    ],
  ])
})

it('deletes a Project only once its exact slug is typed', async () => {
  let deleted = false
  fakeAPI(signedIn({
    'GET /api/projects/p1': () => ok({ project: checkout }),
    'GET /api/projects/p1/keys': () => ok({
      keys: [defaultKey],
    }),
    'DELETE /api/projects/p1': () => {
      deleted = true
      return { status: 204 }
    },
  }))
  showProject()
  await screen.findByRole('heading', { name: 'Checkout' })
  fireEvent.click(screen.getByRole('button', { name: 'Delete Project' }))
  const dialog = await screen.findByRole('alertdialog')
  const button = () => within(dialog).getByRole('button', { name: 'Delete Project' }) as HTMLButtonElement

  fill('Type checkout to confirm', 'checkout')
  await expect.poll(() => button().disabled).toBe(false)
  fill('Type checkout to confirm', 'Checkout')
  await expect.poll(() => button().disabled).toBe(true)
  fireEvent.click(button())
  expect(deleted).toBe(false)
  fill('Type checkout to confirm', 'checkout')
  await expect.poll(() => button().disabled).toBe(false)
  fireEvent.click(button())

  await expect.poll(() => goto).toHaveBeenCalledWith('/projects', { replace: true })
  expect(deleted).toBe(true)
})

function showProject() {
  showPage(Project, '/projects/p1', { id: 'p1' })
}
