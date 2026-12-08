import type { ClientOptions, Scope } from '@geto11y/core'
import { AsyncLocalStorage } from 'node:async_hooks'
import process from 'node:process'
import { BaseClient } from '@geto11y/core'
import pkg from '../package.json' with { type: 'json' }
import { createHttpTransport } from './transport.ts'

export interface NodeClientOptions extends ClientOptions {
  timeoutMs?: number
}

export class O11yClient extends BaseClient {
  private readonly scopes = new AsyncLocalStorage<Scope>()

  constructor(options: NodeClientOptions) {
    super(options, {
      platform: 'node',
      sdk: { name: 'o11y.javascript.node', version: pkg.version },
      contexts: {
        runtime: { name: 'node', version: process.versions.node },
        os: { name: process.platform },
      },
    }, createHttpTransport(options))
  }

  withScope<T>(fn: () => T): T {
    return this.scopes.run(this.currentScope().clone(), fn)
  }

  protected override currentScope(): Scope {
    return this.scopes.getStore() ?? super.currentScope()
  }
}
