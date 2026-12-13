import process from 'node:process'
import { setImmediate as nextTurn } from 'node:timers/promises'
import { o11y } from '../../src/index.ts'

o11y.init({
  endpoint: process.env.O11Y_ENDPOINT!,
  ingestKey: 'k',
  // Keeps the process alive after the first error, so the second one happens.
  onFatalError: () => {},
})

o11y.withScope(() => {
  o11y.setRequest({ method: 'GET', url: '/throws' })
  setImmediate(() => {
    throw new Error('thrown')
  })
})

o11y.withScope(async () => {
  o11y.setRequest({ method: 'POST', url: '/rejects' })
  await nextTurn()
  throw new Error('rejected')
})
