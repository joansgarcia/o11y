import process from 'node:process'
import { captureException, init } from '../../src/index.ts'

init({ endpoint: process.env.O11Y_ENDPOINT!, ingestKey: 'k' })
for (let i = 0; i < Number(process.env.O11Y_EVENTS); i++)
  captureException(new Error(`e${i}`))
