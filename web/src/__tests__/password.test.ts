import { describe, expect, it } from 'vitest'
import { normalizePassword, unmetPasswordRules } from '@/security/password'

describe('unmetPasswordRules', () => {
  it('accepts 15 to 128 characters', () => {
    expect(unmetPasswordRules('a'.repeat(15))).toEqual([])
    expect(unmetPasswordRules('a'.repeat(128))).toEqual([])
  })

  it('needs at least 15 characters', () => {
    expect(unmetPasswordRules('a'.repeat(14))).toEqual(['minLength'])
    expect(unmetPasswordRules('')).toEqual(['minLength'])
  })

  it('allows at most 128 characters', () => {
    expect(unmetPasswordRules('a'.repeat(129))).toEqual(['maxLength'])
  })

  it('asks for no mix of letter cases, digits or symbols', () => {
    expect(unmetPasswordRules('correct horse battery staple')).toEqual([])
    expect(unmetPasswordRules('ALLUPPERCASEPASS')).toEqual([])
  })

  it('counts characters, not UTF-16 code units', () => {
    expect(unmetPasswordRules('😀'.repeat(14))).toEqual(['minLength'])
    expect(unmetPasswordRules('😀'.repeat(15))).toEqual([])
  })

  it('counts after NFC normalisation, so an accent typed apart is one character', () => {
    const decomposed = 'é'.repeat(8)
    expect([...decomposed]).toHaveLength(16)
    expect(unmetPasswordRules(decomposed)).toEqual(['minLength'])
    expect(normalizePassword(decomposed)).toBe('é'.repeat(8))
  })
})
