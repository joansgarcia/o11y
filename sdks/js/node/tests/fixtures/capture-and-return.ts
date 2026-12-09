import process from 'node:process'
import { o11y } from '../../src/index.ts'

o11y.init({ endpoint: process.env.O11Y_ENDPOINT!, ingestKey: 'k' })
for (let i = 0; i < Number(process.env.O11Y_EVENTS); i++)
  o11y.captureException(new Error(`e${i}`))
