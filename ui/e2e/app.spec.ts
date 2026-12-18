import type { Page } from '@playwright/test'
import type { Server } from './server'
import { expect, test } from '@playwright/test'
import { startServer } from './server'

const email = 'ana@example.com'
const password = 'correct horse battery'

let server: Server

test.beforeAll(async () => {
  server = await startServer()
})

test.afterAll(async () => {
  await server.stop()
})

test('an Admin installs o11y, watches an Issue arrive and opens it', async ({
  page,
}) => {
  await test.step('creates the first Admin from the installation URL', async () => {
    await page.goto(server.installationURL)
    await page.getByLabel('Email').fill(email)
    await page.getByLabel('Password').fill(password)
    await page.getByRole('button', { name: 'Create Admin' }).click()
    await expect(
      page.getByRole('heading', { name: 'Sign in to o11y' }),
    ).toBeVisible()
  })

  await test.step('signs in and lands on the Issues', async () => {
    await signIn(page)
    await expect(page.getByRole('heading', { name: 'Issues' })).toBeVisible()
    await expect(page.getByText(/^Version /)).toBeVisible()
    expect(new URL(page.url()).pathname).toBe('/issues')
  })

  const key =
    await test.step('creates a Project and reads its Ingest Key', async () => {
      await page.getByRole('link', { name: 'Projects' }).click()
      await page.getByRole('button', { name: 'New Project' }).click()
      await page.getByLabel('Name').fill('Checkout')
      await page.getByLabel(/^Slug/).fill('checkout')
      await page.getByRole('button', { name: 'Create Project' }).click()
      await expect(
        page.getByRole('heading', { name: 'Checkout' }),
      ).toBeVisible()
      return (await page.locator('.new-key code').textContent()) ?? ''
    })

  await test.step('sees a new Issue arrive in the live list', async () => {
    await page.getByRole('link', { name: 'Issues' }).click()
    await expect(page.getByRole('status')).toHaveText('Live')
    await sendEvent(key)
    await expect(
      page.getByRole('link', { name: /CheckoutError/ }),
    ).toBeVisible()
  })

  await test.step('opens the Issue, reloads its page and goes back', async () => {
    await page.getByRole('link', { name: /CheckoutError/ }).click()
    await expect(
      page.getByRole('heading', { name: /CheckoutError/, level: 1 }),
    ).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Grouping' })).toBeVisible()
    await page.reload()
    await expect(
      page.getByRole('heading', { name: /CheckoutError/, level: 1 }),
    ).toBeVisible()
    await page.goBack()
    await expect(page.getByRole('heading', { name: 'Issues' })).toBeVisible()
  })

  await test.step('switches the language and signs out', async () => {
    await page.getByRole('combobox', { name: 'Language' }).click()
    await page.getByRole('option', { name: 'Español' }).click()
    await expect(page).toHaveTitle('o11y · Seguimiento de errores')
    await page.getByRole('button', { name: 'Cerrar sesión' }).click()
    await expect(
      page.getByRole('heading', { name: 'Inicia sesión en o11y' }),
    ).toBeVisible()
  })

  await test.step('is sent to the login by a page that needs a session', async () => {
    await page.goto(`${server.url}/admins`)
    await expect(
      page.getByRole('heading', { name: 'Inicia sesión en o11y' }),
    ).toBeVisible()
  })
})

async function signIn(page: Page) {
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Sign in' }).click()
}

async function sendEvent(key: string) {
  const response = await fetch(`${server.url}/api/ingest/events`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-O11y-Ingest-Key': key },
    body: JSON.stringify({
      events: [
        {
          event_id: '0190b7a4-7c1e-7000-8000-0000000000aa',
          timestamp: new Date().toISOString(),
          platform: 'javascript',
          sdk: { name: 'o11y-js', version: '0.1.0' },
          exceptions: [{ type: 'CheckoutError', message: 'payment failed' }],
        },
      ],
    }),
  })
  expect(response.status).toBe(202)
}
