// One way to mount the same component per framework, in a jsdom document.
import { createApp } from 'vue'
import { createComponent } from 'solid-js'
import { render as solidRender } from 'solid-js/web'
import { mount as svelteMount, unmount as svelteUnmount, flushSync } from 'svelte'
import WorkflowVue from '../src/WorkflowVue.vue'
import WorkflowSolid from '../src/WorkflowSolid'
import WorkflowSvelte from '../src/WorkflowSvelte.svelte'

type Props = { name: string; link: string }

export const mounts: Record<string, (target: HTMLElement, props: Props) => () => void> = {
  vue(target, props) {
    const app = createApp(WorkflowVue, props)
    app.mount(target)
    return () => app.unmount()
  },
  solid(target, props) {
    const dispose = solidRender(() => createComponent(WorkflowSolid, props), target)
    return dispose
  },
  svelte(target, props) {
    const c = svelteMount(WorkflowSvelte, { target, props })
    flushSync()
    return () => svelteUnmount(c)
  },
}
