import adapter from '@sveltejs/adapter-static'
import { sveltekit } from '@sveltejs/kit/vite'
import tailwindcss from '@tailwindcss/vite'
import { svelteTesting } from '@testing-library/svelte/vite'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [
    tailwindcss(),
    sveltekit({
      compilerOptions: {
        runes: true,
      },
      appDir: 'assets',
      adapter: adapter({
        pages: '../core/assets/build',
        assets: '../core/assets/build',
        fallback: 'index.html',
      }),
    }),
    svelteTesting(),
  ],
  server: {
    proxy: {
      '/api': 'http://127.0.0.1:8090',
    },
  },
  test: {
    environment: 'jsdom',
    include: ['tests/integrations/**/*.test.ts'],
    setupFiles: ['tests/setup.ts'],
    env: { TZ: 'UTC' },
  },
})
