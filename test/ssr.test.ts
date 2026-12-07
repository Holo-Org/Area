// Server-side rendering of the same component, each framework's own server entry,
// in a plain Node environment. The HTML string is then parsed by a fresh jsdom
// (scripts disabled) only to ask what a browser parsing it would build.
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest'
import { JSDOM } from 'jsdom'
import { createSSRApp } from 'vue'
import { renderToString as vueRender } from 'vue/server-renderer'
import { createComponent } from 'solid-js'
import { renderToString as solidRender } from 'solid-js/web'
import { render as svelteRender } from 'svelte/server'
import WorkflowVue from '../src/WorkflowVue.vue'
import WorkflowSolid from '../src/WorkflowSolid'
import WorkflowSvelte from '../src/WorkflowSvelte.svelte'
import { hostile } from '../src/hostile'
import { line, start } from './evidence'

const F = 'ssr.txt'

const renderers: Record<string, () => Promise<string> | string> = {
  vue: () => vueRender(createSSRApp(WorkflowVue, hostile)),
  solid: () => solidRender(() => createComponent(WorkflowSolid, hostile)),
  svelte: () => svelteRender(WorkflowSvelte, { props: hostile }).body,
}

beforeAll(() => {
  start(F, 'SERVER RENDER in Node (vue/server-renderer renderToString, solid-js/web renderToString, svelte/server render)\n' +
    `name = ${JSON.stringify(hostile.name)}\nlink = ${JSON.stringify(hostile.link)}\n`)
})
afterAll(() => line(F, '\nEnd of ssr.txt'))

describe.each(Object.keys(renderers))('%s, server render', (fw) => {
  it('produces HTML and we ask what a parser builds from it', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const html = await renderers[fw]()
    const warnings = warn.mock.calls.map((c) => c.map(String).join(' '))
    warn.mockRestore()

    const doc = new JSDOM(`<body>${html}</body>`).window.document
    const q = (s: string) => doc.querySelector(s)!

    line(F, `=== ${fw} ===`)
    line(F, `console.warn during render: ${warnings.length ? '\n  ' + warnings.join('\n  ') : 'none'}`)
    line(F, `HTML string, exactly as returned (${html.length} characters, ${html.split('\n').length - 1} newlines):`)
    line(F, '  ' + html)
    line(F, 'Parsed by a browser-grade parser:')
    line(F, `  .text  children: ${q('.text').children.length}; text === name: ${q('.text').textContent === hostile.name}`)
    line(F, `  .attr  title === name: ${q('.attr').getAttribute('title') === hostile.name}; attributes: ${q('.attr').getAttributeNames().join(',')}`)
    line(F, `  .url   href: ${q('.url').getAttribute('href')}`)
    line(F, `  .html  <img> elements: ${q('.html').querySelectorAll('img').length}; onerror: ${q('.html img')?.getAttribute('onerror') ?? 'none'}`)
    line(F)

    expect(q('.text').children.length).toBe(0)
    expect(q('.attr').getAttribute('title')).toBe(hostile.name)
    expect(q('.url').getAttribute('href')).toBe(hostile.link)
    expect(q('.html img')?.getAttribute('onerror')).toBe('window.__pwned=1')
  })
})
