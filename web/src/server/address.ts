export type ServerAddressProblem = 'empty' | 'scheme' | 'invalid'

export type ParsedServerAddress =
  { ok: true; address: string } | { ok: false; problem: ServerAddressProblem }

export function parseServerAddress(input: string): ParsedServerAddress {
  const text = input.trim()
  if (text === '') return { ok: false, problem: 'empty' }
  if (!/^https?:\/\//i.test(text)) return { ok: false, problem: 'scheme' }

  let url: URL
  try {
    url = new URL(text)
  } catch {
    return { ok: false, problem: 'invalid' }
  }
  if (url.hostname === '' || url.username || url.password || url.search || url.hash) {
    return { ok: false, problem: 'invalid' }
  }
  return { ok: true, address: url.origin + url.pathname.replace(/\/+$/, '') }
}

function ipv4Prefix(host: string): [number, number] | null {
  const match = /^(\d{1,3})\.(\d{1,3})\.\d{1,3}\.\d{1,3}$/.exec(host)
  return match ? [Number(match[1]), Number(match[2])] : null
}

function isLocalIpv4(a: number, b: number): boolean {
  return (
    a === 127 ||
    a === 10 ||
    (a === 172 && b >= 16 && b <= 31) ||
    (a === 192 && b === 168) ||
    (a === 169 && b === 254)
  )
}

function isLocalIpv6(host: string): boolean {
  if (host === '::1') return true
  const mapped = /^::ffff:([0-9a-f]{1,4}):([0-9a-f]{1,4})$/.exec(host)
  if (mapped) {
    const high = parseInt(mapped[1]!, 16)
    return isLocalIpv4(high >> 8, high & 0xff)
  }
  return /^f[cd][0-9a-f]{2}:/.test(host) || /^fe[89ab][0-9a-f]:/.test(host)
}

export function isLocalHost(hostname: string): boolean {
  const host = hostname.toLowerCase().replace(/^\[|\]$/g, '')
  if (host === 'localhost' || host.endsWith('.localhost')) return true
  const prefix = ipv4Prefix(host)
  if (prefix) return isLocalIpv4(...prefix)
  return host.includes(':') && isLocalIpv6(host)
}

export function sendsCleartextOutside(address: string): boolean {
  const url = new URL(address)
  return url.protocol === 'http:' && !isLocalHost(url.hostname)
}
