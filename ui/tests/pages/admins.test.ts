import type { Routes } from '../helpers/api'
import { goto } from '$app/navigation'
import { fireEvent, screen, within } from '@testing-library/svelte'
import { expect, it } from 'vitest'
import Admins from '../../src/routes/(app)/admins/+page.svelte'
import { apiError, fakeAPI, ok, signedIn } from '../helpers/api'
import { fill, readDescription, showPage } from '../helpers/app'

const ana = {
  id: 'a1',
  email: 'ana@example.com',
  name: 'Ana',
  created_at: '2026-12-01T10:00:00Z',
  temporary_password: false,
}
const bea = {
  id: 'a2',
  email: 'bea@example.com',
  name: '',
  created_at: '2026-12-02T10:00:00Z',
  temporary_password: true,
}

it('creates an Admin with a temporary password', async () => {
  let sent: unknown
  fakeAPI(asAna({
    'GET /api/admins': () => ok({
      admins: [ana],
    }),
    'POST /api/admins': (body) => {
      sent = body
      return {
        status: 201,
        body: { admin: bea },
      }
    },
  }))
  showPage(Admins)

  await screen.findByRole('cell', { name: /^ana@example.com/ })
  fill('Email', 'bea@example.com')
  fill('Temporary password', 'temporary password')
  fireEvent.click(screen.getByRole('button', { name: 'Create Admin' }))

  const row = (await screen.findByRole('cell', { name: 'bea@example.com' })).closest('tr')!
  expect(within(row).getByText('Must change the password')).toBeTruthy()
  expect(sent).toEqual({ email: 'bea@example.com', name: '', password: 'temporary password' })
})

it('shows a taken email next to its field', async () => {
  fakeAPI(asAna({
    'GET /api/admins': () => ok({
      admins: [ana],
    }),
    'POST /api/admins': () => apiError(400, 'validation_failed', [
      { field: 'email', code: 'taken' },
    ]),
  }))
  showPage(Admins)

  await screen.findByRole('cell', { name: /^ana@example.com/ })
  fill('Email', 'ANA@example.com')
  fill('Temporary password', 'temporary password')
  fireEvent.click(screen.getByRole('button', { name: 'Create Admin' }))

  await screen.findByText('Some fields are not valid.')
  expect(readDescription(screen.getByLabelText('Email'))).toBe('Already in use.')
})

it('refuses to delete the last Admin', async () => {
  fakeAPI(asAna({
    'GET /api/admins': () => ok({
      admins: [ana],
    }),
    'DELETE /api/admins/a1': () => apiError(409, 'last_admin'),
  }))
  showPage(Admins)

  fireEvent.click(await screen.findByRole('button', { name: 'Delete ana@example.com' }))
  fireEvent.click(await screen.findByRole('button', { name: 'Yes, delete' }))

  expect(await screen.findByText('The last Admin cannot be deleted.')).toBeTruthy()
  expect(screen.getByRole('cell', { name: /^ana@example.com/ })).toBeTruthy()
})

it('deletes another Admin after confirming', async () => {
  let deleted = false
  fakeAPI(asAna({
    'GET /api/admins': () => ok({
      admins: [ana, bea],
    }),
    'DELETE /api/admins/a2': () => {
      deleted = true
      return { status: 204 }
    },
  }))
  showPage(Admins)

  fireEvent.click(await screen.findByRole('button', { name: 'Delete bea@example.com' }))
  expect(deleted).toBe(false)
  fireEvent.click(await screen.findByRole('button', { name: 'Yes, delete' }))

  await expect.poll(() => screen.queryByRole('cell', { name: 'bea@example.com' })).toBeNull()
  expect(deleted).toBe(true)
})

it('resets the password of another Admin to a temporary one', async () => {
  let sent: unknown
  fakeAPI(asAna({
    'GET /api/admins': () => ok({
      admins: [
        ana,
        { ...bea, temporary_password: false },
      ],
    }),
    'POST /api/admins/a2/password': (body) => {
      sent = body
      return { status: 204 }
    },
  }))
  showPage(Admins)

  fireEvent.click(await screen.findByRole('button', { name: 'Reset the password of bea@example.com' }))
  await screen.findByLabelText('New temporary password')
  fill('New temporary password', 'another temporary')
  fireEvent.click(screen.getByRole('button', { name: 'Reset password' }))

  const row = (await screen.findByText('Must change the password')).closest('tr')!
  expect(within(row).getByRole('cell', { name: 'bea@example.com' })).toBeTruthy()
  expect(sent).toEqual({ password: 'another temporary' })
})

it('edits the email and the name of an Admin', async () => {
  let sent: unknown
  fakeAPI(asAna({
    'GET /api/admins': () => ok({
      admins: [ana, bea],
    }),
    'PUT /api/admins/a2': (body) => {
      sent = body
      return ok({
        admin: { ...bea, email: 'beatriz@example.com', name: 'Beatriz' },
      })
    },
  }))
  showPage(Admins)

  fireEvent.click(await screen.findByRole('button', { name: 'Edit bea@example.com' }))
  const form = await screen.findByRole('form', { name: 'Edit bea@example.com' })
  fireEvent.input(within(form).getByLabelText('Email'), {
    target: { value: 'beatriz@example.com' },
  })
  fireEvent.input(within(form).getByLabelText('Name (optional)'), {
    target: { value: 'Beatriz' },
  })
  fireEvent.click(within(form).getByRole('button', { name: 'Save' }))

  expect(await screen.findByRole('cell', { name: 'beatriz@example.com' })).toBeTruthy()
  expect(sent).toEqual({ email: 'beatriz@example.com', name: 'Beatriz' })
})

it('offers no password reset on your own row', async () => {
  fakeAPI(asAna({
    'GET /api/admins': () => ok({
      admins: [ana, bea],
    }),
  }))
  showPage(Admins)

  await screen.findByRole('button', { name: 'Reset the password of bea@example.com' })

  expect(screen.queryByRole('button', { name: 'Reset the password of ana@example.com' })).toBeNull()
})

it('signs you out once you delete yourself', async () => {
  fakeAPI(asAna({
    'GET /api/admins': () => ok({
      admins: [ana, bea],
    }),
    'DELETE /api/admins/a1': () => ({ status: 204 }),
  }))
  showPage(Admins)

  fireEvent.click(await screen.findByRole('button', { name: 'Delete ana@example.com' }))
  fireEvent.click(await screen.findByRole('button', { name: 'Yes, delete' }))

  await expect.poll(() => goto).toHaveBeenCalledWith('/login', { replace: true })
})

function asAna(routes: Routes): Routes {
  return signedIn({
    'GET /api/session': () => ok({
      admin: { id: ana.id, email: ana.email },
    }),
    ...routes,
  })
}
