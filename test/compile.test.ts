// Compile-time: do the compilers warn about, or rewrite, a javascript: URL?
// Svelte and Vue can only see a static one; a bound one is a runtime value.
import { afterAll, beforeAll, it } from 'vitest'
import { compile } from 'svelte/compiler'
import { compileTemplate } from '@vue/compiler-sfc' // a dependency of `vue`, hoisted by npm
import { line, start } from './evidence'

const F = 'compile.txt'
beforeAll(() => start(F, 'COMPILE-TIME warnings for javascript: in href (Svelte compiler, Vue SFC template compiler)\n'))
afterAll(() => line(F, '\nEnd of compile.txt'))

it('svelte compiler', () => {
  for (const [label, src] of [
    ['static  <a href="javascript:window.__pwned=3">', '<a href="javascript:window.__pwned=3">x</a>'],
    ['literal <a href={\'javascript:window.__pwned=4\'}>', "<a href={'javascript:window.__pwned=4'}>x</a>"],
    ['bound   <a href={link}>', '<script>let { link } = $props()</script><a href={link}>x</a>'],
  ]) {
    const r = compile(src, { generate: 'client', dev: true })
    line(F, `svelte ${label}: ${r.warnings.length ? r.warnings.map((w) => `${w.code}: ${w.message}`).join(' | ') : 'no warning'}`)
  }
})

it('vue template compiler', () => {
  for (const [label, tpl] of [
    ['static  <a href="javascript:window.__pwned=3">', '<a href="javascript:window.__pwned=3">x</a>'],
    ['literal <a :href="\'javascript:window.__pwned=4\'">', `<a :href="'javascript:window.__pwned=4'">x</a>`],
    ['bound   <a :href="link">', '<a :href="link">x</a>'],
  ]) {
    const r = compileTemplate({ source: tpl, filename: 'x.vue', id: 'x' })
    const kept = label.startsWith('bound') ? 'n/a, the value is only known at run time' : String(/javascript:/.test(r.code))
    line(F, `vue ${label}: errors=${r.errors.length} tips=${r.tips.length}; javascript: kept in compiled output: ${kept}`)
  }
})
