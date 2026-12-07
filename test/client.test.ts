import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest'
import { hostile } from '../src/hostile'
import { mounts } from './mounts'
import { probe, win } from './probe'
import { line, start } from './evidence'

const F = 'client.txt'

beforeAll(() => {
  start(F, 'CLIENT RENDER in jsdom (vitest environment: jsdom, runScripts: "dangerously")\n' +
    `name = ${JSON.stringify(hostile.name)}\nlink = ${JSON.stringify(hostile.link)}\n`)
})
afterAll(() => line(F, '\nEnd of client.txt'))

describe.each(Object.keys(mounts))('%s, client render', (fw) => {
  it('renders the hostile workflow and we measure it', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    const target = document.createElement('div')
    document.body.appendChild(target)
    win().__pwned = undefined
    const dispose = mounts[fw](target, hostile)
    await new Promise((r) => setTimeout(r, 30))
    const afterMount = win().__pwned
    const r = await probe(target)
    const warnings = [...warn.mock.calls, ...error.mock.calls].map((c) => c.map(String).join(' '))
    warn.mockRestore()
    error.mockRestore()

    line(F, `=== ${fw} ===`)
    line(F, `window.__pwned right after mount (nothing clicked, nothing fired): ${afterMount}`)
    line(F, `console.warn / console.error during mount: ${warnings.length ? '\n  ' + warnings.join('\n  ') : 'none'}`)
    for (const b of ['text', 'attr', 'url', 'html'] as const) {
      line(F, `-- ${b}`)
      line(F, `   DOM:  ${r[b].dom}`)
      line(F, `   note: ${r[b].note}`)
      line(F, `   script ran: ${r[b].ran}   (${r[b].how})`)
    }
    line(F)

    // Characterisation: what was observed on 7 Dec 2026 with the versions in package.json.
    expect(afterMount).toBeUndefined()
    expect(r.text.ran).toBe(false)
    expect(r.attr.ran).toBe(false)
    expect(r.url.ran).toBe(true) // no framework rewrites javascript: in href
    expect(r.html.ran).toBe(true)
    dispose()
    target.remove()
  })
})
