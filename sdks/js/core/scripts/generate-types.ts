import { readFileSync, writeFileSync } from 'node:fs'
import { compile } from 'json-schema-to-typescript'

const schemaPath = new URL('../../../../docs/raw/event.schema.json', import.meta.url)
const outPath = new URL('../src/event/event.generated.ts', import.meta.url)

const schema = JSON.parse(readFileSync(schemaPath, 'utf8'))
delete schema.$defs.batch
schema.title = 'O11yEvent'

const source = await compile(schema, 'O11yEvent', {
  bannerComment: '/* Generated from docs/raw/event.schema.json by scripts/generate-types.ts. Do not edit. */',
  additionalProperties: false,
  unreachableDefinitions: true,
})

writeFileSync(outPath, source)
