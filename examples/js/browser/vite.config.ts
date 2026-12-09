import { defineConfig } from 'vite'

export default defineConfig({
  // Away from 5173, where the dev server of the o11y UI listens.
  server: { port: 5174, strictPort: true },
})
