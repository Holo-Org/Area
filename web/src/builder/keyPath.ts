export interface Reference {
  node: string
  key: string
  optional: boolean
  text: string
}

export type Parsed = { ok: true; references: Reference[]; alone: boolean } | { ok: false }

const NODE = /^(trigger|node_[0-9]+)$/
const KEY = /^[a-z][a-z0-9_]{0,63}$/
const TOKEN = /\{\{(.*?)\}\}/g

function reference(inner: string, text: string): Reference | null {
  let body = inner.trim()
  const optional = body.endsWith('?')
  if (optional) body = body.slice(0, -1)
  const dot = body.indexOf('.')
  if (dot < 0) return null
  const node = body.slice(0, dot)
  const key = body.slice(dot + 1)
  return NODE.test(node) && KEY.test(key) ? { node, key, optional, text } : null
}

export function parseText(text: string): Parsed {
  const references: Reference[] = []
  let rest = text
  for (const match of text.matchAll(TOKEN)) {
    const found = reference(match[1]!, match[0])
    if (!found) return { ok: false }
    references.push(found)
    rest = rest.replace(match[0], '')
  }
  if (rest.includes('{{')) return { ok: false }
  const alone = references.length === 1 && text.trim() === references[0]!.text
  return { ok: true, references, alone }
}

export function formatKeyPath(node: string, key: string, optional = false): string {
  return `{{ ${node}.${key}${optional ? '?' : ''} }}`
}

export function renameNodes(text: string, renamed: Map<string, string>): string {
  return text.replace(TOKEN, (token, inner: string) => {
    const found = reference(inner, token)
    const name = found && renamed.get(found.node)
    return found && name ? formatKeyPath(name, found.key, found.optional) : token
  })
}
