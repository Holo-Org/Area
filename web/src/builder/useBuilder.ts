import { ref } from 'vue'
import { emptyDraft, type Draft, type Lane, type Step } from './model'

/** What removing the condition did to the reactions below it. */
export interface Removal {
  moved: number
  dropped: number
}

/** The draft of a workflow and what the builder does to it. */
export function useBuilder(initial?: (newId: () => string) => Draft) {
  let counter = 0
  const newId = () => `step-${++counter}`
  const draft = ref<Draft>(initial ? initial(newId) : emptyDraft(newId))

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

  /** Adds an empty reaction at the given place of a lane, and returns it. */
  function addReaction(lane: Lane, index: number): Step {
    const step: Step = { id: newId(), component: '', settings: {} }
    const steps = list(lane)
    steps.splice(Math.min(Math.max(index, 0), steps.length), 0, step)
    return step
  }

  /** A condition ends the main list: the reactions after it belong to a branch. */
  function addCondition(): string {
    if (draft.value.condition) throw new Error('a workflow holds at most one condition')
    const id = newId()
    draft.value.condition = { id, then: [], else: [] }
    return id
  }

  function removeReaction(id: string) {
    const d = draft.value
    const c = d.condition
    for (const steps of [d.reactions, ...(c ? [c.then, c.else] : [])]) {
      const i = steps.findIndex((s) => s.id === id)
      if (i >= 0) steps.splice(i, 1)
    }
  }

  /**
   * Removes the condition. What was "if true" now always runs, at the end of the
   * main list; "otherwise" is dropped, since nothing can lead there any more.
   */
  function removeCondition(): Removal {
    const d = draft.value
    const c = d.condition
    if (!c) return { moved: 0, dropped: 0 }
    d.reactions.push(...c.then)
    d.condition = null
    return { moved: c.then.length, dropped: c.else.length }
  }

  /** Choosing another component clears what was typed for the previous one. */
  function setComponent(id: string, component: string) {
    const step = find(id)
    if (step && step.component !== component) {
      step.component = component
      step.settings = {}
    }
  }

  function setSetting(id: string, param: string, value: string) {
    const step = find(id)
    if (step) step.settings[param] = value
  }

  return {
    draft,
    find,
    addReaction,
    addCondition,
    removeReaction,
    removeCondition,
    setComponent,
    setSetting,
  }
}

export type Builder = ReturnType<typeof useBuilder>
