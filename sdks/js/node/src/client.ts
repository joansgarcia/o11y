import type { ClientOptions, O11yEvent, Scope } from '@geto11y/core'
import { AsyncLocalStorage } from 'node:async_hooks'
import { Buffer } from 'node:buffer'
import { request as httpRequest } from 'node:http'
import { request as httpsRequest } from 'node:https'
import process from 'node:process'
import { BaseClient } from '@geto11y/core'
import pkg from '../package.json' with { type: 'json' }

const INGEST_PATH = '/api/ingest/v1/events'
const DEFAULT_TIMEOUT_MS = 5000

export interface NodeClientOptions extends ClientOptions {
  timeoutMs?: number
}

export class O11yClient extends BaseClient {
  private readonly url: URL
  private readonly timeoutMs: number
  private readonly scopes = new AsyncLocalStorage<Scope>()

  constructor(options: NodeClientOptions) {
    super(options, {
      platform: 'node',
      sdk: { name: 'o11y.javascript.node', version: pkg.version },
      contexts: {
        runtime: { name: 'node', version: process.versions.node },
        os: { name: process.platform },
      },
    })
    this.url = new URL(`${options.endpoint.replace(/\/+$/, '')}${INGEST_PATH}`)
    this.timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS
  }

  withScope<T>(fn: () => T): T {
    return this.scopes.run(this.currentScope().clone(), fn)
  }

  protected override currentScope(): Scope {
    return this.scopes.getStore() ?? super.currentScope()
  }

  protected override send(event: O11yEvent): Promise<void> {
    const body = JSON.stringify({
      events: [event],
    })
    const request = this.url.protocol === 'https:'
      ? httpsRequest
      : httpRequest

    return new Promise<void>((resolve) => {
      let timer: ReturnType<typeof setTimeout> | undefined
      const done = (err?: unknown): void => {
        clearTimeout(timer)
        if (err)
          this.debug('request failed', err)
        resolve()
      }

      const req = request(this.url, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Content-Length': Buffer.byteLength(body),
          'X-O11y-Ingest-Key': this.options.ingestKey,
        },
      }, (res) => {
        res.resume()
        res.on('end', () => done())
        res.on('error', done)
      })
      timer = setTimeout(() => req.destroy(new Error('timeout')), this.timeoutMs)
      timer.unref()
      req.on('error', done)
      req.end(body)
    })
  }
}
