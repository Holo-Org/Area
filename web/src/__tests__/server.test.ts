import { beforeEach, describe, expect, it } from 'vitest'
import {
  createServerAddress,
  isLocalHost,
  parseServerAddress,
  SERVER_ADDRESS_STORAGE_KEY,
  sendsCleartextOutside,
} from '@/server'

describe('parseServerAddress', () => {
  it('keeps the origin and the path, without a trailing slash', () => {
    expect(parseServerAddress('  https://Area.Example.org/  ')).toEqual({
      ok: true,
      address: 'https://area.example.org',
    })
    expect(parseServerAddress('http://192.168.1.20:8080/area/')).toEqual({
      ok: true,
      address: 'http://192.168.1.20:8080/area',
    })
  })

  it('asks for an address', () => {
    expect(parseServerAddress('   ')).toEqual({ ok: false, problem: 'empty' })
  })

  it('asks for http or https', () => {
    for (const input of ['area.example.org', 'ftp://area.example.org', 'javascript:alert(1)']) {
      expect(parseServerAddress(input)).toEqual({ ok: false, problem: 'scheme' })
    }
  })

  it('refuses credentials, queries, fragments and broken addresses', () => {
    for (const input of [
      'https://ada:secret@area.example.org',
      'https://area.example.org/?next=/',
      'https://area.example.org/#top',
      'https://',
      'http://exa mple.org',
    ]) {
      expect(parseServerAddress(input)).toEqual({ ok: false, problem: 'invalid' })
    }
  })
})

describe('isLocalHost', () => {
  it('accepts loopback and private networks', () => {
    for (const host of [
      'localhost',
      'area.localhost',
      '127.0.0.1',
      '127.8.9.10',
      '10.0.2.2',
      '172.16.0.1',
      '172.31.255.255',
      '192.168.1.20',
      '169.254.10.1',
      '[::1]',
      '[fd12:3456::1]',
      '[fe80::1]',
      '[::ffff:c0a8:114]',
    ]) {
      expect({ host, local: isLocalHost(host) }).toEqual({ host, local: true })
    }
  })

  it('refuses public addresses and names', () => {
    for (const host of [
      'area.example.org',
      '8.8.8.8',
      '172.32.0.1',
      '192.169.0.1',
      '11.0.0.1',
      '[2001:db8::1]',
      '[::ffff:808:808]',
      'localhost.example.org',
    ]) {
      expect({ host, local: isLocalHost(host) }).toEqual({ host, local: false })
    }
  })
})

describe('sendsCleartextOutside', () => {
  it('warns only for http outside loopback and private networks', () => {
    expect(sendsCleartextOutside('http://area.example.org')).toBe(true)
    expect(sendsCleartextOutside('http://8.8.8.8:8080')).toBe(true)
    expect(sendsCleartextOutside('https://area.example.org')).toBe(false)
    expect(sendsCleartextOutside('http://10.0.2.2:8080')).toBe(false)
    expect(sendsCleartextOutside('http://localhost:8080')).toBe(false)
  })

  it('reads the host after the URL parser normalises it', () => {
    expect(parseServerAddress('http://0x7f.1')).toEqual({ ok: true, address: 'http://127.0.0.1' })
    expect(sendsCleartextOutside('http://0x7f.1')).toBe(false)
    expect(sendsCleartextOutside('http://0x8.0x8.0x8.0x8')).toBe(true)
  })
})

describe('createServerAddress', () => {
  beforeEach(() => localStorage.clear())

  it('starts without an address', () => {
    expect(createServerAddress().address.value).toBeNull()
  })

  it('keeps a saved address for the next start', () => {
    createServerAddress().save('http://10.0.2.2:8080')
    expect(localStorage.getItem(SERVER_ADDRESS_STORAGE_KEY)).toBe('http://10.0.2.2:8080')
    expect(createServerAddress().address.value).toBe('http://10.0.2.2:8080')
  })

  it('ignores a stored value that is not an address', () => {
    localStorage.setItem(SERVER_ADDRESS_STORAGE_KEY, 'javascript:alert(1)')
    expect(createServerAddress().address.value).toBeNull()
  })
})
