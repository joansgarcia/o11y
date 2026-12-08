import { describe, expect, it } from 'vitest'
import en from '../../src/lib/i18n/en.json'
import es from '../../src/lib/i18n/es.json'
import { flatten } from '../../src/lib/i18n/index'

describe('es.json', () => {
  const source = flatten(en)
  const target = flatten(es)

  // A plural form is a key with its CLDR suffix (issues.count_one), so this
  // also checks the plural forms.
  it('has the keys of en.json, and no other', () => {
    expect(Object.keys(target).sort()).toEqual(Object.keys(source).sort())
  })

  it('keeps the placeholders of every en.json message', () => {
    for (const [key, message] of Object.entries(source)) {
      if (key in target)
        expect(listPlaceholders(target[key]!), key).toEqual(listPlaceholders(message))
    }
  })
})

function listPlaceholders(message: string): string[] {
  return [
    ...message.matchAll(/\{\{\s*(\w+)\s*\}\}/g),
  ].map(m => m[1]!).sort()
}
