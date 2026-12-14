import { describe, expect, it } from 'vitest'
import { initialTheme } from '@/theme'

describe('initialTheme', () => {
  it('keeps a saved choice over the system preference', () => {
    expect(initialTheme('light', true)).toBe('light')
    expect(initialTheme('dark', false)).toBe('dark')
  })

  it('follows the system preference when nothing is saved', () => {
    expect(initialTheme(null, true)).toBe('dark')
    expect(initialTheme(null, false)).toBe('light')
  })

  it('ignores a saved value that is not a theme', () => {
    expect(initialTheme('sepia', true)).toBe('dark')
  })
})
