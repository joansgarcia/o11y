import { fireEvent, screen } from '@solidjs/testing-library'
import { expect, it, vi } from 'vitest'
import { fakeAPI } from '../helpers/api'
import { mount } from '../helpers/app'

it('follows the browser, mapping a regional variant to its language', async () => {
  vi.spyOn(navigator, 'languages', 'get').mockReturnValue(['es-MX', 'en'])
  fakeAPI({})
  mount('/login')

  expect(await screen.findByRole('heading', { name: 'Inicia sesión en o11y' })).toBeTruthy()
  expect(document.documentElement.lang).toBe('es')
})

it('prefers the saved choice to the browser', async () => {
  localStorage.setItem('o11y.locale', 'en')
  vi.spyOn(navigator, 'languages', 'get').mockReturnValue(['es-MX'])
  fakeAPI({})
  mount('/login')

  expect(await screen.findByRole('heading', { name: 'Sign in to o11y' })).toBeTruthy()
})

it('switches with the selector and remembers the choice', async () => {
  fakeAPI({})
  mount('/login')

  fireEvent.change(screen.getByLabelText('Language'), {
    target: { value: 'es' },
  })

  expect(await screen.findByRole('heading', { name: 'Inicia sesión en o11y' })).toBeTruthy()
  expect(localStorage.getItem('o11y.locale')).toBe('es')
  expect(document.documentElement.lang).toBe('es')
  expect(document.title).toBe('o11y · Seguimiento de errores')
})
