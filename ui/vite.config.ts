import solid from '@solidjs/vite-plugin'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [
    solid(),
  ],
  server: {
    proxy: {
      '/api': 'http://127.0.0.1:8090',
    },
  },
  build: {
    outDir: 'build',
    emptyOutDir: true,
  },
  test: {
    environment: 'jsdom',
    include: ['tests/**/*.test.{ts,tsx}'],
    setupFiles: ['tests/setup.ts'],
    // Tests format dates in UTC, whatever the zone of the machine.
    env: { TZ: 'UTC' },
  },
})
