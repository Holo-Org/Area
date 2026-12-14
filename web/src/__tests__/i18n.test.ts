import { describe, expect, it } from 'vitest'
import { initialLocale } from '@/i18n'
import en from '@/i18n/locales/en.json'

const locales = Object.entries(
  import.meta.glob<object>('@/i18n/locales/*.json', { eager: true, import: 'default' }),
).map(([path, messages]) => [path.replace(/^.*\/(\w+)\.json$/, '$1'), messages] as const)
const others = locales.filter(([code]) => code !== 'en')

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
  it('loads every locale file, English included', () => {
    expect(locales.map(([code]) => code)).toContain('en')
    expect(others.length).toBeGreaterThan(0)
  })

  it.each(others)('%s has exactly the keys English has', (_, messages) => {
    expect(keyPaths(messages).sort()).toEqual(keyPaths(en).sort())
  })

  it.each(locales)('%s messages are plain text', (_, messages) => {
    for (const message of leaves(messages)) expect(message).not.toMatch(/[<>]/)
  })
})
