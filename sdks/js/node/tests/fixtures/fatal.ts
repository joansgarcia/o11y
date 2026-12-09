import process from 'node:process'
import { o11y } from '../../src/index.ts'

const { O11Y_ENDPOINT, O11Y_FAILURE, O11Y_OWN_LISTENER, O11Y_ON_FATAL_ERROR, O11Y_AUTO_CAPTURE } = process.env

o11y.init({
  endpoint: O11Y_ENDPOINT!,
  ingestKey: 'k',
  autoCapture: O11Y_AUTO_CAPTURE !== 'false',
  ...(O11Y_ON_FATAL_ERROR && {
    onFatalError: (error) => {
      process.stderr.write(`onFatalError: ${(error as Error).message}\n`)
      process.exit(7)
    },
  }),
})

if (O11Y_OWN_LISTENER) {
  process.on(O11Y_OWN_LISTENER, (error: Error) => {
    process.stderr.write(`own listener: ${error.message}\n`)
  })
}

setTimeout(() => {
  if (O11Y_FAILURE === 'reject')
    Promise.reject(new Error('boom'))
  else if (O11Y_FAILURE === 'reject-string')
    // eslint-disable-next-line prefer-promise-reject-errors
    Promise.reject('boom')
  else
    throw new Error('boom')
}, 1)
