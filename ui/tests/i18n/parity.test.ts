import { flatten } from '@solid-primitives/i18n'
import { describe, expect, it } from 'vitest'
import en from '../../src/i18n/en.json'
import es from '../../src/i18n/es.json'

describe('es.json', () => {
  const source = flattenMessages(en)
  const target = flattenMessages(es)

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

// flattenMessages keeps the leaves of the flattened catalog: flatten also keeps
// every nested object under its own key.
function flattenMessages(catalog: object): Record<string, string> {
  return Object.fromEntries(Object.entries(flatten(catalog as Record<string, string>)).filter(([, value]) => typeof value === 'string'))
}

function listPlaceholders(message: string): string[] {
  return [
    ...message.matchAll(/\{\{\s*(\w+)\s*\}\}/g),
  ].map(m => m[1]!).sort()
}
