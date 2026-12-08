import { defineConfig } from 'tsdown'

export default defineConfig({
  entry: ['src/index.ts'],
  format: ['esm', 'cjs'],
  dts: true,
  platform: 'browser',
  target: 'es2022',
  // .mjs and .cjs, as package.json declares: off by default outside Node.
  fixedExtension: true,
  clean: true,
})
