import type { ClientOptions, Scope } from '@geto11y/core'
import type { AutoBreadcrumbs } from './breadcrumbs.ts'
import type { OnFatalError } from './handlers.ts'
import { AsyncLocalStorage } from 'node:async_hooks'
import process from 'node:process'
import { BaseClient } from '@geto11y/core'
import pkg from '../package.json' with { type: 'json' }
import { installBreadcrumbs } from './breadcrumbs.ts'
import { installFatalHandlers } from './handlers.ts'
import { createHttpTransport } from './transport.ts'

export interface NodeClientOptions extends ClientOptions {
  timeoutMs?: number
  autoCapture?: boolean
  onFatalError?: OnFatalError
  breadcrumbs?: AutoBreadcrumbs
}

export class O11yClient extends BaseClient {
  private readonly scopes = new AsyncLocalStorage<Scope>()
  private readonly uninstallers: (() => void)[] = []

  constructor(options: NodeClientOptions) {
    super(
      options,
      {
        platform: 'node',
        sdk: { name: 'o11y.javascript.node', version: pkg.version },
        contexts: {
          runtime: { name: 'node', version: process.versions.node },
          os: { name: process.platform },
        },
      },
      createHttpTransport(options),
    )

    this.uninstallers.push(
      installBreadcrumbs({
        add: (breadcrumb) => this.addBreadcrumb(breadcrumb),
        debug: (message, err) => this.debug(message, err),
        types: options.breadcrumbs,
      }),
    )
    if (options.autoCapture !== false) {
      this.uninstallers.push(
        installFatalHandlers({
          capture: (error, mechanism) =>
            this.captureUnhandled(error, mechanism, 'fatal'),
          flush: () => this.flush(),
          onFatalError: options.onFatalError,
          debug: (message, err) => this.debug(message, err),
        }),
      )
    }
  }

  override close(timeoutMs?: number): Promise<boolean> {
    for (const uninstall of this.uninstallers.splice(0)) uninstall()
    return super.close(timeoutMs)
  }

  withScope<T>(fn: () => T): T {
    return this.scopes.run(this.currentScope().clone(), fn)
  }

  protected override currentScope(): Scope {
    return this.scopes.getStore() ?? super.currentScope()
  }
}
