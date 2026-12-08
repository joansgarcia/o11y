import { registerHooks } from 'node:module'

const CORE_SOURCE = new URL('../../../core/src/index.ts', import.meta.url).href

// A child process has no Vitest to map the package to its source, and dist/ may be stale.
registerHooks({
  resolve: (specifier, context, nextResolve) => specifier === '@geto11y/core'
    ? { url: CORE_SOURCE, shortCircuit: true }
    : nextResolve(specifier, context),
})
