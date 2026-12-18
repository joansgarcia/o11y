import process from 'node:process'
import { o11yErrorHandler, setup } from '@geto11y/express'
import { o11y } from '@geto11y/node'
import express from 'express'
import { describeRoutes, mountRoutes } from './routes/index.ts'

const PORT = Number(process.env.PORT ?? 3000)
const ORIGIN = `http://127.0.0.1:${PORT}`
const ENDPOINT = process.env.O11Y_ENDPOINT ?? 'http://127.0.0.1:8090'
const INGEST_KEY = process.env.O11Y_INGEST_KEY

if (!INGEST_KEY) {
  console.error(
    'O11Y_INGEST_KEY is not set: copy .env.example to .env and paste the Ingest Key of a Project.',
  )
  process.exit(1)
}

o11y.init({
  endpoint: ENDPOINT,
  ingestKey: INGEST_KEY,
  environment: 'development',
  release: 'example-express@0.0.0',
  debug: true,
})

let shuttingDown = false

const app = express()

setup(app)

mountRoutes(app, ORIGIN)

app.use(o11yErrorHandler())

const server = app.listen(PORT, () => {
  process.stdout.write(
    `example-express listens on ${ORIGIN} and reports to ${ENDPOINT}\n\n${describeRoutes(ORIGIN)}\n`,
  )
})

process.on('SIGINT', shutDown)
process.on('SIGTERM', shutDown)

async function shutDown(): Promise<void> {
  if (shuttingDown) return
  shuttingDown = true
  try {
    const closed = new Promise((resolve) => server.close(resolve))
    server.closeAllConnections()
    await closed
    await o11y.close()
  } finally {
    process.exit(0)
  }
}
