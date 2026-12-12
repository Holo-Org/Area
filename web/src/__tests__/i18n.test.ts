import { describe, expect, it } from 'vitest'
import { initialLocale } from '@/i18n'
import en from '@/i18n/locales/en.json'
import fr from '@/i18n/locales/fr.json'

function leaves(messages: object): string[] {
  return Object.values(messages).flatMap((value) =>
    typeof value === 'object' && value !== null ? leaves(value) : [String(value)],
  )
}

function keyPaths(messages: object, prefix = ''): string[] {
  return Object.entries(messages).flatMap(([key, value]) =>
    typeof value === 'object' && value !== null
      ? keyPaths(value, `${prefix}${key}.`)
      : [`${prefix}${key}`],
  )
}

describe('initialLocale', () => {
  it('keeps a saved choice', () => {
    expect(initialLocale('fr', ['en-US'])).toBe('fr')
  })

  it('ignores a saved value that is not a supported locale', () => {
    expect(initialLocale('de', ['fr-FR'])).toBe('fr')
  })

  it('takes the first supported language the browser prefers', () => {
    expect(initialLocale(null, ['de-DE', 'fr-CA', 'en-GB'])).toBe('fr')
  })

  it('falls back to English', () => {
    expect(initialLocale(null, ['de-DE', 'ja'])).toBe('en')
    expect(initialLocale(null, [])).toBe('en')
  })
})

describe('translations', () => {
  it('French has exactly the keys English has', () => {
    expect(keyPaths(fr).sort()).toEqual(keyPaths(en).sort())
  })

  // Case 2, condition 3: a message is never HTML, so no translation can inject markup.
  it.each([
    ['English', en],
    ['French', fr],
  ])('%s messages are plain text', (_, messages) => {
    for (const message of leaves(messages)) expect(message).not.toMatch(/[<>]/)
  })
})
