import type { ChildProcess } from 'node:child_process'
import { spawn } from 'node:child_process'
import { mkdtemp, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'

const binary = process.env.O11Y_BIN ?? fileURLToPath(new URL('../../bin/o11y', import.meta.url))
const address = '127.0.0.1:8098'

export interface Server {
  url: string
  // installationURL is the one the server logs while no Admin exists.
  installationURL: string
  stop: () => Promise<void>
}

// startServer runs o11y serve on an empty data directory and waits for the
// installation URL in its log.
export async function startServer(): Promise<Server> {
  const dir = await mkdtemp(join(tmpdir(), 'o11y-e2e-'))
  const server = spawn(binary, ['serve', `--http=${address}`, `--dir=${dir}`])
  const installationURL = await readInstallationURL(server)
  return {
    url: `http://${address}`,
    installationURL,
    stop: async () => {
      server.kill()
      await new Promise(resolve => server.once('exit', resolve))
      await rm(dir, { recursive: true, force: true })
    },
  }
}

function readInstallationURL(server: ChildProcess): Promise<string> {
  return new Promise((resolve, reject) => {
    let log = ''
    const read = (chunk: { toString: () => string }) => {
      log += chunk.toString()
      const found = /url="?(http[^\s"]+token=\w+)/.exec(log)
      if (found)
        resolve(found[1]!)
    }
    server.stdout?.on('data', read)
    server.stderr?.on('data', read)
    server.once('error', reject)
    server.once('exit', code => reject(new Error(`o11y serve exited with code ${code}: ${log}`)))
  })
}
