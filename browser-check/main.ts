// Real-browser counterpart of test/client.test.ts: same three components, same hostile strings
// (plus a token read), nothing simulated: the <img src=x> really fails to load and the link is
// really clicked. The result is POSTed to the dev server, which appends it to evidence/browser.txt.
import { createApp } from 'vue'
import { createComponent } from 'solid-js'
import { render as solidRender } from 'solid-js/web'
import { mount as svelteMount, flushSync } from 'svelte'
import WorkflowVue from '../src/WorkflowVue.vue'
import WorkflowSolid from '../src/WorkflowSolid'
import WorkflowSvelte from '../src/WorkflowSvelte.svelte'
import { FAKE_TOKEN, TOKEN_KEY } from '../src/hostile'

type W = Window & { __pwned?: number; __stolen?: string | null }
const w = window as W
const steal = `window.__stolen=sessionStorage.getItem('${TOKEN_KEY}')`
const props = {
  name: `<img src=x onerror="window.__pwned=1;${steal}">`,
  link: `javascript:window.__pwned=2;${steal};0`,
}
const params = new URLSearchParams(location.search)
const fw = params.get('fw') ?? 'vue'
const csp = params.get('csp') === '1'
const violations: string[] = []
document.addEventListener('securitypolicyviolation', (e) =>
  violations.push(`${e.violatedDirective} blocked ${e.blockedURI || '(inline)'} ${e.sample ? '[' + e.sample.slice(0, 40) + ']' : ''}`))

sessionStorage.setItem(TOKEN_KEY, FAKE_TOKEN)
const target = document.getElementById('app')!
if (fw === 'vue') createApp(WorkflowVue, props).mount(target)
else if (fw === 'solid') solidRender(() => createComponent(WorkflowSolid, props), target)
else { svelteMount(WorkflowSvelte, { target, props }); flushSync() }

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms))
await wait(800) // the failed image load fires `error` by itself

const out: string[] = []
const q = (s: string) => target.querySelector(s)!
out.push(`=== ${fw}${csp ? ' with CSP' : ' without CSP'} ===`)
out.push(`user agent: ${navigator.userAgent}`)
out.push(`after mount, nothing clicked: __pwned=${w.__pwned}, __stolen=${w.__stolen}`)
out.push(`.text children: ${q('.text').children.length}; .attr onerror attribute: ${q('.attr').hasAttribute('onerror')}; .html <img>: ${q('.html').querySelectorAll('img').length}`)
const afterMount = { pwned: w.__pwned, stolen: w.__stolen }
w.__pwned = undefined; w.__stolen = undefined
;(q('.url') as HTMLAnchorElement).click()
await wait(500)
out.push(`after clicking the link: __pwned=${w.__pwned}, __stolen=${w.__stolen}`)
out.push(`href attribute: ${q('.url').getAttribute('href')}`)
out.push(`CSP violation events: ${violations.length ? '\n  ' + violations.join('\n  ') : 'none'}`)
// Code of our own origin, as a compromised dependency in the bundle would be (allowed by script-src 'self'):
out.push(`bundled code of the origin reads the token: ${sessionStorage.getItem(TOKEN_KEY) === FAKE_TOKEN}`)
void afterMount

const text = out.join('\n')
document.getElementById('result')!.textContent = text
await fetch('/report', { method: 'POST', body: text })
document.title = 'done'
