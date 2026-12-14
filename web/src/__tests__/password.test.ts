import { describe, expect, it } from 'vitest'
import { unmetPasswordRules } from '@/security/password'

describe('unmetPasswordRules', () => {
  it('accepts 8 characters with a lowercase and an uppercase letter', () => {
    expect(unmetPasswordRules('Abcdefgh')).toEqual([])
    expect(unmetPasswordRules('correct Horse battery')).toEqual([])
  })

  it('needs at least 8 characters', () => {
    expect(unmetPasswordRules('Abcdefg')).toEqual(['length'])
  })

  it('needs a lowercase letter', () => {
    expect(unmetPasswordRules('ABCDEFGH')).toEqual(['lowercase'])
  })

  it('needs an uppercase letter', () => {
    expect(unmetPasswordRules('abcdefgh')).toEqual(['uppercase'])
  })

  it('counts accented letters', () => {
    expect(unmetPasswordRules('ÉTÉ été 1')).toEqual([])
  })

  it('counts characters, not UTF-16 code units', () => {
    expect(unmetPasswordRules('Ab😀😀😀')).toEqual(['length'])
  })

  it('reports every rule an empty password misses', () => {
    expect(unmetPasswordRules('')).toEqual(['length', 'lowercase', 'uppercase'])
  })
})
