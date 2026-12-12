const ALLOWED_PROTOCOLS: ReadonlySet<string> = new Set(['http:', 'https:'])

/**
 * Returns the URL to bind when `value` is an absolute `http:` or `https:` URL, else `undefined`.
 *
 * Every URL that comes from a user or a service goes through here before it is bound to `href`,
 * `src` or any other URL attribute. Vue does not filter them, so `javascript:` or `data:` would
 * otherwise run. Binding `undefined` leaves the attribute out. The check is made on the parsed
 * URL, so tricks such as `JaVaScRiPt:` or a tab inside the scheme cannot slip past it, and the
 * normalised form is what gets bound.
 */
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
