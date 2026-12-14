const ALLOWED_PROTOCOLS: ReadonlySet<string> = new Set(['http:', 'https:'])

export function safeUrl(value: string | null | undefined): string | undefined {
  if (!value) return undefined
  let url: URL
  try {
    url = new URL(value)
  } catch {
    return undefined
  }
  return ALLOWED_PROTOCOLS.has(url.protocol) ? url.href : undefined
}
