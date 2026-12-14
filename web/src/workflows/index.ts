import { computed, inject, ref, type App, type ComputedRef, type InjectionKey } from 'vue'
import type { Draft, StepCatalogue } from '@/builder/model'
import { simulateRun, type Run, type SimulateOptions, type TriggerEvent } from './runs'

export const WORKFLOWS_STORAGE_KEY = 'area.workflows'
export const RUNS_STORAGE_KEY = 'area.runs'
export const CHECKS_STORAGE_KEY = 'area.checks'

export interface Workflow {
  id: string
  name: string
  enabled: boolean
  draft: Draft
}

export interface WorkflowStore {
  list: ComputedRef<readonly Workflow[]>
  add(name: string, draft: Draft): Workflow
  find(id: string): Workflow | undefined
  update(id: string, name: string, draft: Draft): Workflow | undefined
  remove(id: string): void
  setEnabled(id: string, enabled: boolean): void
  runsOf(id: string): Run[]
  simulate(
    id: string,
    event: TriggerEvent,
    catalogue: StepCatalogue,
    options?: SimulateOptions,
  ): Run | undefined
  lastCheckedOf(id: string): string | undefined
  check(id: string): boolean
  refresh(): void
}

const WORKFLOWS_KEY: InjectionKey<WorkflowStore> = Symbol('workflows')

function copy<T>(value: T): T {
  return JSON.parse(JSON.stringify(value))
}

function isWorkflow(value: unknown): value is Workflow {
  const w = value as Workflow
  return (
    typeof w === 'object' &&
    w !== null &&
    typeof w.id === 'string' &&
    typeof w.name === 'string' &&
    typeof w.enabled === 'boolean' &&
    typeof w.draft?.trigger?.id === 'string' &&
    Array.isArray(w.draft.reactions)
  )
}

function isRun(value: unknown): value is Run {
  const r = value as Run
  return typeof r === 'object' && r !== null && typeof r.workflowId === 'string'
}

function loadList<T>(storage: Storage, key: string, keep: (value: unknown) => value is T): T[] {
  try {
    const saved = JSON.parse(storage.getItem(key) ?? '[]')
    return Array.isArray(saved) ? saved.filter(keep) : []
  } catch {
    return []
  }
}

function loadChecks(storage: Storage): Record<string, string> {
  try {
    const saved = JSON.parse(storage.getItem(CHECKS_STORAGE_KEY) ?? '{}')
    return saved && typeof saved === 'object' && !Array.isArray(saved) ? saved : {}
  } catch {
    return {}
  }
}

export function createWorkflowStore(storage: Storage = sessionStorage) {
  const list = ref<Workflow[]>([])
  const runs = ref<Run[]>([])
  const checks = ref<Record<string, string>>({})
  let counter = 0

  function load() {
    list.value = loadList(storage, WORKFLOWS_STORAGE_KEY, isWorkflow)
    runs.value = loadList(storage, RUNS_STORAGE_KEY, isRun)
    checks.value = loadChecks(storage)
  }

  function save() {
    storage.setItem(WORKFLOWS_STORAGE_KEY, JSON.stringify(list.value))
    storage.setItem(RUNS_STORAGE_KEY, JSON.stringify(runs.value))
    storage.setItem(CHECKS_STORAGE_KEY, JSON.stringify(checks.value))
  }

  function newId() {
    return `${Date.now().toString(36)}-${(counter++).toString(36)}`
  }

  function markChecked(id: string, at: Date) {
    checks.value = { ...checks.value, [id]: at.toISOString() }
  }

  load()

  const store: WorkflowStore = {
    list: computed(() => list.value),
    add(name, draft) {
      const workflow: Workflow = { id: newId(), name, enabled: false, draft: copy(draft) }
      list.value = [...list.value, workflow]
      save()
      return workflow
    },
    find(id) {
      return list.value.find((workflow) => workflow.id === id)
    },
    update(id, name, draft) {
      const current = store.find(id)
      if (!current) return undefined
      const updated: Workflow = { ...current, name, draft: copy(draft) }
      list.value = list.value.map((workflow) => (workflow.id === id ? updated : workflow))
      save()
      return updated
    },
    remove(id) {
      list.value = list.value.filter((workflow) => workflow.id !== id)
      runs.value = runs.value.filter((run) => run.workflowId !== id)
      checks.value = Object.fromEntries(Object.entries(checks.value).filter(([key]) => key !== id))
      save()
    },
    setEnabled(id, enabled) {
      list.value = list.value.map((workflow) =>
        workflow.id === id ? { ...workflow, enabled } : workflow,
      )
      save()
    },
    runsOf(id) {
      return runs.value.filter((run) => run.workflowId === id).reverse()
    },
    simulate(id, event, catalogue, options = {}) {
      const workflow = store.find(id)
      if (!workflow?.enabled) return undefined
      const at = new Date()
      const run = simulateRun(id, workflow.draft, copy(event), catalogue, at, newId(), options)
      runs.value = [...runs.value, run]
      markChecked(id, at)
      save()
      return run
    },
    lastCheckedOf(id) {
      return checks.value[id]
    },
    check(id) {
      if (!store.find(id)?.enabled) return false
      markChecked(id, new Date())
      save()
      return true
    },
    refresh: load,
  }

  return {
    ...store,
    install(app: App) {
      app.provide(WORKFLOWS_KEY, store)
    },
  }
}

export function useWorkflows(): WorkflowStore {
  const store = inject(WORKFLOWS_KEY)
  if (!store) throw new Error('useWorkflows needs the plugin from createWorkflowStore')
  return store
}
