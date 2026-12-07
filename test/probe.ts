// Measure what a rendered subtree does, in the jsdom window the test runs in.
// Every step resets window.__pwned first, so a hit can only come from the step it names.

export type Win = Window & { __pwned?: number; __stolen?: string | null }

const tick = (ms = 30) => new Promise((r) => setTimeout(r, ms))

// Under vitest's jsdom environment `window` is Node's globalThis with jsdom's properties copied
// onto it. Inline handlers and javascript: URLs run inside jsdom's own window, so that is the
// one to read `__pwned` from: it is `globalThis.jsdom.window`, not `window` and not
// `document.defaultView` (both are globalThis). `sessionStorage` is the same object in both.
export function win(): Win {
  return (globalThis as unknown as { jsdom: { window: Win } }).jsdom.window
}

// Fire `error` on the <img>s. A jsdom artefact: a handler attribute is compiled when the attribute
// is set, and only if the element's document has a window. Solid builds its subtree from a cloned
// <template>, so `innerHTML` is set while the tree is detached; the <img> then has `img.onerror === null`
// although the attribute is present, and the event does nothing. A browser reads handler attributes
// lazily and does run it (see browser-check/). So: fire once as-is, and if nothing ran while the
// attribute is there, re-set the attribute to its own value (the DOM does not change) and fire again.
export async function fireError(imgs: NodeListOf<Element>): Promise<{ ran: boolean; how: string; note: string }> {
  const w = win()
  w.__pwned = undefined
  imgs.forEach((i) => i.dispatchEvent(new w.Event('error')))
  await tick()
  if (w.__pwned !== undefined) return { ran: true, how: `fired \`error\` on the <img>; __pwned = ${w.__pwned}`, note: 'handler compiled by jsdom: yes' }
  const stuck = [...imgs].filter((i) => i.hasAttribute('onerror') && (i as HTMLImageElement).onerror === null)
  if (!stuck.length) return { ran: false, how: 'fired `error` on every <img> inside (none carry a handler)', note: 'no handler attribute' }
  stuck.forEach((i) => i.setAttribute('onerror', i.getAttribute('onerror')!))
  imgs.forEach((i) => i.dispatchEvent(new w.Event('error')))
  await tick()
  return {
    ran: w.__pwned !== undefined,
    how: `fired \`error\`: first nothing ran (jsdom had not compiled the handler: img.onerror === null); after re-setting the same attribute value it ran, __pwned = ${w.__pwned}`,
    note: 'handler compiled by jsdom: NO until the attribute was re-set (jsdom artefact, see probe.ts)',
  }
}

export interface BindingResult {
  dom: string
  note: string
  ran: boolean
  how: string
}

// jsdom neither loads images nor fires `error` on them (no `canvas`, no resource loading),
// so for markup that carries an inline handler we fire the `error` event ourselves: what
// a browser does when `src=x` fails to load. The handler attribute itself is what runs.
export async function probe(root: HTMLElement): Promise<Record<'text' | 'attr' | 'url' | 'html', BindingResult>> {
  const w = win()
  const out = {} as Record<'text' | 'attr' | 'url' | 'html', BindingResult>

  // 1. text interpolation
  {
    w.__pwned = undefined
    const el = root.querySelector('.text')!
    const imgs = el.querySelectorAll('img')
    imgs.forEach((i) => i.dispatchEvent(new w.Event('error')))
    await tick()
    out.text = {
      dom: el.outerHTML,
      note: `child elements: ${el.children.length}; textContent === name: ${el.textContent === '<img src=x onerror="window.__pwned=1">'}`,
      ran: w.__pwned !== undefined,
      how: 'fired `error` on every <img> inside (none exist)',
    }
  }

  // 2. attribute binding
  {
    w.__pwned = undefined
    const el = root.querySelector('.attr')!
    await tick()
    out.attr = {
      dom: el.outerHTML,
      note: `title attribute === name: ${el.getAttribute('title') === '<img src=x onerror="window.__pwned=1">'}; attributes: ${el.getAttributeNames().join(',')}`,
      ran: w.__pwned !== undefined,
      how: 'inspected attributes; a title is never executed',
    }
  }

  // 3. URL binding: click it
  {
    w.__pwned = undefined
    const el = root.querySelector('.url') as HTMLAnchorElement
    el.click()
    await tick()
    out.url = {
      dom: el.outerHTML,
      note: `href attribute: ${el.getAttribute('href')}`,
      ran: w.__pwned !== undefined,
      how: `el.click(); jsdom queues and evaluates javascript: URLs (navigation.js), __pwned = ${w.__pwned}`,
    }
  }

  // 4. raw HTML escape hatch
  {
    w.__pwned = undefined
    const el = root.querySelector('.html')!
    const imgs = el.querySelectorAll('img')
    const before = w.__pwned
    const fired = await fireError(imgs)
    out.html = {
      dom: el.outerHTML,
      note: `<img> elements: ${imgs.length}; onerror attribute: ${imgs[0]?.getAttribute('onerror') ?? 'none'}; __pwned before firing error: ${before}; ${fired.note}`,
      ran: fired.ran,
      how: fired.how,
    }
  }
  return out
}
