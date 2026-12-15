import { computed, inject, ref, type App, type ComputedRef, type InjectionKey, type Ref } from 'vue'
import type { ApiClient } from '@/api'
import type { WorkflowErrorCode, WorkflowFieldsFragment } from '@/api/generated/graphql'
import type { Draft, StepCatalogue } from '@/builder/model'
import { fromServer, toInput, type Workflow } from './convert'
import {
  createWorkflowMutation,
  updateWorkflowMutation,
  workflowQuery,
  workflowsQuery,
} from './operations'
import { simulateRun, type Run, type SimulateOptions, type TriggerEvent } from './runs'

export type { Workflow } from './convert'

export const ENABLED_STORAGE_KEY = 'area.enabled'
export const REMOVED_STORAGE_KEY = 'area.removed'
export const RUNS_STORAGE_KEY = 'area.runs'
export const CHECKS_STORAGE_KEY = 'area.checks'

export const PAGE_SIZE = 100

export interface WorkflowError {
  code: WorkflowErrorCode
  path: string
  message: string
}

export type SaveOutcome =
  | { kind: 'saved'; workflow: Workflow }
  | { kind: 'invalid'; errors: WorkflowError[] }
  | { kind: 'notFound' }

export type LoadState = 'idle' | 'loading' | 'ready' | 'failed'

export interface WorkflowStore {
  list: ComputedRef<readonly Workflow[]>
  state: Readonly<Ref<LoadState>>
  error: Readonly<Ref<unknown>>
  load(): Promise<void>
  get(id: string): Promise<Workflow | undefined>
  find(id: string): Workflow | undefined
  create(name: string, draft: Draft): Promise<SaveOutcome>
  update(id: string, name: string, draft: Draft): Promise<SaveOutcome>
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
  refresh(): Promise<void>
}

const WORKFLOWS_KEY: InjectionKey<WorkflowStore> = Symbol('workflows')

function copy<T>(value: T): T {
  return JSON.parse(JSON.stringify(value))
}

function isRun(value: unknown): value is Run {
  const r = value as Run
  return typeof r === 'object' && r !== null && typeof r.workflowId === 'string'
}

function isString(value: unknown): value is string {
  return typeof value === 'string'
}

function loadList<T>(storage: Storage, key: string, keep: (value: unknown) => value is T): T[] {
  try {
    const saved = JSON.parse(storage.getItem(key) ?? '[]')
    return Array.isArray(saved) ? saved.filter(keep) : []
  } catch {
    return []
  }
}

function loadRecord<T>(storage: Storage, key: string, keep: (value: unknown) => boolean) {
  try {
    const saved = JSON.parse(storage.getItem(key) ?? '{}')
    if (!saved || typeof saved !== 'object' || Array.isArray(saved)) return {}
    return Object.fromEntries(Object.entries(saved).filter(([, value]) => keep(value))) as Record<
      string,
      T
    >
  } catch {
    return {}
  }
}

export function createWorkflowStore(api: ApiClient, storage: Storage = sessionStorage) {
  const fetched = ref<Workflow[]>([])
  const state = ref<LoadState>('idle')
  const error = ref<unknown>(null)
  const enabled = ref<Record<string, boolean>>({})
  const removed = ref<string[]>([])
  const runs = ref<Run[]>([])
  const checks = ref<Record<string, string>>({})
  let counter = 0

  function loadLocal() {
    enabled.value = loadRecord<boolean>(storage, ENABLED_STORAGE_KEY, (v) => typeof v === 'boolean')
    removed.value = loadList(storage, REMOVED_STORAGE_KEY, isString)
    runs.value = loadList(storage, RUNS_STORAGE_KEY, isRun)
    checks.value = loadRecord<string>(storage, CHECKS_STORAGE_KEY, isString)
  }

  function saveLocal() {
    storage.setItem(ENABLED_STORAGE_KEY, JSON.stringify(enabled.value))
    storage.setItem(REMOVED_STORAGE_KEY, JSON.stringify(removed.value))
    storage.setItem(RUNS_STORAGE_KEY, JSON.stringify(runs.value))
    storage.setItem(CHECKS_STORAGE_KEY, JSON.stringify(checks.value))
  }

  function withLocalState(workflow: Workflow): Workflow {
    const on = enabled.value[workflow.id]
    return on === undefined ? workflow : { ...workflow, enabled: on }
  }

  function keep(workflow: WorkflowFieldsFragment): Workflow {
    const converted = fromServer(workflow)
    const index = fetched.value.findIndex((w) => w.id === converted.id)
    fetched.value =
      index < 0
        ? [...fetched.value, converted]
        : fetched.value.map((w, i) => (i === index ? converted : w))
    return withLocalState(converted)
  }

  function newId() {
    return `${Date.now().toString(36)}-${(counter++).toString(36)}`
  }

  function markChecked(id: string, at: Date) {
    checks.value = { ...checks.value, [id]: at.toISOString() }
  }

  async function fetchAll(): Promise<WorkflowFieldsFragment[]> {
    const all: WorkflowFieldsFragment[] = []
    let after: string | null = null
    for (;;) {
      const page: WorkflowFieldsFragment[] = (
        await api.request(workflowsQuery, { first: PAGE_SIZE, after })
      ).workflows
      all.push(...page)
      if (page.length < PAGE_SIZE) return all
      after = page[page.length - 1]!.id
    }
  }

  loadLocal()

  const store: WorkflowStore = {
    list: computed(() =>
      fetched.value.filter((w) => !removed.value.includes(w.id)).map(withLocalState),
    ),
    state,
    error,
    async load() {
      loadLocal()
      if (state.value !== 'ready') state.value = 'loading'
      try {
        fetched.value = (await fetchAll()).map(fromServer)
        error.value = null
        state.value = 'ready'
      } catch (cause) {
        error.value = cause
        if (state.value !== 'ready') state.value = 'failed'
      }
    },
    async get(id) {
      if (removed.value.includes(id)) return undefined
      const { workflow } = await api.request(workflowQuery, { id })
      if (!workflow) {
        fetched.value = fetched.value.filter((w) => w.id !== id)
        return undefined
      }
      return keep(workflow)
    },
    find(id) {
      return store.list.value.find((workflow) => workflow.id === id)
    },
    async create(name, draft) {
      const { createWorkflow: result } = await api.request(createWorkflowMutation, {
        input: toInput(name, draft),
      })
      if (result.__typename === 'InvalidWorkflow') return { kind: 'invalid', errors: result.errors }
      return { kind: 'saved', workflow: keep(result.workflow) }
    },
    async update(id, name, draft) {
      const { updateWorkflow: result } = await api.request(updateWorkflowMutation, {
        id,
        input: toInput(name, draft),
      })
      switch (result.__typename) {
        case 'InvalidWorkflow':
          return { kind: 'invalid', errors: result.errors }
        case 'WorkflowNotFound':
          fetched.value = fetched.value.filter((w) => w.id !== id)
          return { kind: 'notFound' }
        default:
          return { kind: 'saved', workflow: keep(result.workflow) }
      }
    },
    remove(id) {
      removed.value = [...removed.value, id]
      runs.value = runs.value.filter((run) => run.workflowId !== id)
      checks.value = Object.fromEntries(Object.entries(checks.value).filter(([key]) => key !== id))
      enabled.value = Object.fromEntries(
        Object.entries(enabled.value).filter(([key]) => key !== id),
      )
      saveLocal()
    },
    setEnabled(id, on) {
      enabled.value = { ...enabled.value, [id]: on }
      saveLocal()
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
      saveLocal()
      return run
    },
    lastCheckedOf(id) {
      return checks.value[id]
    },
    check(id) {
      if (!store.find(id)?.enabled) return false
      markChecked(id, new Date())
      saveLocal()
      return true
    },
    refresh() {
      return store.load()
    },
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
