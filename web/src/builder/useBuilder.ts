import { ref } from 'vue'
import { renameNodes } from './keyPath'
import {
  emptyDraft,
  idsOf,
  nodeNames,
  type Comparison,
  type Connective,
  type Draft,
  type Lane,
  type Step,
} from './model'

export const REMOVED = 'node_0'

export interface Removal {
  moved: number
  dropped: number
}

export function useBuilder(initial?: (newId: () => string) => Draft) {
  let counter = 0
  const newId = () => `step-${++counter}`
  const draft = ref<Draft>(initial ? initial(newId) : emptyDraft(newId))

  function skipUsedIds() {
    counter = Math.max(
      counter,
      ...idsOf(draft.value).map((id) => Number(/^step-(\d+)$/.exec(id)?.[1] ?? 0)),
    )
  }
  skipUsedIds()

  function replace(next: Draft) {
    draft.value = next
    skipUsedIds()
  }

  function lanes(): Map<string, Lane> {
    const d = draft.value
    const found = new Map<string, Lane>([[d.trigger.id, 'main']])
    for (const step of d.reactions) found.set(step.id, 'main')
    for (const step of d.condition?.then ?? []) found.set(step.id, 'then')
    for (const step of d.condition?.else ?? []) found.set(step.id, 'else')
    return found
  }

  function renamesFor(
    lane: Lane,
    before: Map<string, string>,
    after: Map<string, string>,
    laneOf: Map<string, Lane>,
  ): Map<string, string> {
    const visible = [...laneOf].filter(([, l]) => l === 'main' || l === lane).map(([id]) => id)
    const renamed = new Map<string, string>()
    const kept = new Set<string>()
    for (const id of visible) {
      const old = before.get(id)!
      const next = after.get(id)
      if (next === old) kept.add(old)
      else if (next) renamed.set(old, next)
    }
    for (const id of visible) {
      const old = before.get(id)!
      if (!after.has(id) && !kept.has(old) && !renamed.has(old)) renamed.set(old, REMOVED)
    }
    return renamed
  }

  function renumber<T>(change: () => T): T {
    const before = nodeNames(draft.value)
    const laneOf = lanes()
    const result = change()
    const after = nodeNames(draft.value)
    const renames = new Map(
      (['main', 'then', 'else'] as const).map((lane) => [
        lane,
        renamesFor(lane, before, after, laneOf),
      ]),
    )
    const d = draft.value
    const c = d.condition
    for (const step of [d.trigger, ...d.reactions, ...(c ? [...c.then, ...c.else] : [])]) {
      const renamed = renames.get(laneOf.get(step.id) ?? 'main')!
      if (renamed.size === 0) continue
      for (const [param, value] of Object.entries(step.settings)) {
        step.settings[param] = renameNodes(value, renamed)
      }
    }
    for (const comparison of c?.comparisons ?? []) {
      comparison.keyPath = renameNodes(comparison.keyPath, renames.get('main')!)
    }
    return result
  }

  function list(lane: Lane): Step[] {
    const c = draft.value.condition
    if (lane === 'main') return draft.value.reactions
    if (!c) throw new Error(`there is no condition to hold a "${lane}" branch`)
    return c[lane]
  }

  function find(id: string): Step | undefined {
    const d = draft.value
    const c = d.condition
    return [d.trigger, ...d.reactions, ...(c ? [...c.then, ...c.else] : [])].find(
      (s) => s.id === id,
    )
  }

  function addReaction(lane: Lane, index: number): Step {
    const step: Step = { id: newId(), component: '', settings: {} }
    const steps = list(lane)
    renumber(() => steps.splice(Math.min(Math.max(index, 0), steps.length), 0, step))
    return step
  }

  function addCondition(first?: Comparison): string {
    if (draft.value.condition) throw new Error('a workflow holds at most one condition')
    const id = newId()
    draft.value.condition = {
      id,
      connective: 'all',
      comparisons: first ? [first] : [],
      then: [],
      else: [],
    }
    return id
  }

  function setConnective(connective: Connective) {
    if (draft.value.condition) draft.value.condition.connective = connective
  }

  function addComparison(comparison: Comparison) {
    draft.value.condition?.comparisons.push(comparison)
  }

  function setComparison(index: number, patch: Partial<Comparison>) {
    const comparison = draft.value.condition?.comparisons[index]
    if (comparison) Object.assign(comparison, patch)
  }

  function removeComparison(index: number) {
    draft.value.condition?.comparisons.splice(index, 1)
  }

  function removeReaction(id: string) {
    const d = draft.value
    const c = d.condition
    renumber(() => {
      for (const steps of [d.reactions, ...(c ? [c.then, c.else] : [])]) {
        const i = steps.findIndex((s) => s.id === id)
        if (i >= 0) steps.splice(i, 1)
      }
    })
  }

  function removeCondition(): Removal {
    const d = draft.value
    const c = d.condition
    if (!c) return { moved: 0, dropped: 0 }
    renumber(() => {
      d.reactions.push(...c.then)
      d.condition = null
    })
    return { moved: c.then.length, dropped: c.else.length }
  }

  function setComponent(id: string, component: string) {
    const step = find(id)
    if (step && step.component !== component) {
      step.component = component
      step.settings = {}
      delete step.labels
    }
  }

  function setSetting(id: string, param: string, value: string, label?: string) {
    const step = find(id)
    if (!step) return
    step.settings[param] = value
    if (label !== undefined) step.labels = { ...step.labels, [param]: label }
    else if (step.labels) delete step.labels[param]
  }

  return {
    draft,
    replace,
    find,
    addReaction,
    addCondition,
    setConnective,
    addComparison,
    setComparison,
    removeComparison,
    removeReaction,
    removeCondition,
    setComponent,
    setSetting,
  }
}

export type Builder = ReturnType<typeof useBuilder>
