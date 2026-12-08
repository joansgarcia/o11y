import { defineConfig } from '@playwright/test'

// The end-to-end tests run against a real o11y binary that embeds the UI,
// which e2e/server.ts starts: build it first with make build TAGS=ui.
export default defineConfig({
  testDir: 'e2e',
  testMatch: /.*\.spec\.ts/,
  // The tests share one server and one data directory.
  workers: 1,
  use: {
    locale: 'en-US',
  },
})
