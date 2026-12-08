import { readdir, readFile, rm } from 'node:fs/promises'
import { join } from 'node:path'
import process from 'node:process'
import { gzipSync } from 'node:zlib'
import { build } from 'tsdown'

const BUDGET_BYTES = 5000
const OUT_DIR = '.size'

// What an application pays for the SDK: the published entry with its
// dependencies, bundled and minified as the application's bundler would.
await build({
  config: false,
  entry: ['dist/index.mjs'],
  outDir: OUT_DIR,
  format: ['esm'],
  platform: 'browser',
  target: 'es2022',
  minify: true,
  dts: false,
  noExternal: [/.*/],
  logLevel: 'silent',
})
const files = await readdir(OUT_DIR)
const chunks = await Promise.all(files.map(file => readFile(join(OUT_DIR, file))))
if (!process.argv.includes('--keep'))
  await rm(OUT_DIR, { recursive: true, force: true })

const bytes = chunks.reduce((total, chunk) => total + gzipSync(chunk, { level: 9 }).length, 0)
console.log(`@geto11y/browser: ${bytes} B gzip, budget ${BUDGET_BYTES} B`)
if (bytes > BUDGET_BYTES) {
  console.error(`over budget by ${bytes - BUDGET_BYTES} B`)
  process.exit(1)
}
