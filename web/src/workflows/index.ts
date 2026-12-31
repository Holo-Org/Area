import { computed, inject, ref, type App, type ComputedRef, type InjectionKey, type Ref } from 'vue'
import { ApiError, type ApiClient } from '@/api'
import type {
  RunQuery,
  RunsQuery,
  WorkflowErrorCode,
  WorkflowOverviewFieldsFragment,
} from '@/api/generated/graphql'
import type { Draft } from '@/builder/model'
import type { Session } from '@/session'
import { fromServer, overviewFrom, toInput, type Workflow, type WorkflowOverview } from './convert'
import {
  createWorkflowMutation,
  deleteWorkflowMutation,
  runQuery,
  runsQuery,
  setWorkflowEnabledMutation,
  updateWorkflowMutation,
  workflowQuery,
  workflowsQuery,
} from './operations'

export type { Workflow, WorkflowOverview } from './convert'

// The server refuses a longer page of workflows, whose steps multiply its cost.
export const PAGE_SIZE = 8

export type Run = RunsQuery['runs'][number]
export type RunDetails = NonNullable<RunQuery['run']>

export interface WorkflowError {
  code: WorkflowErrorCode
  path: string
  message: string
}

export type SaveOutcome =
  | { kind: 'saved'; workflow: WorkflowOverview }
  | { kind: 'invalid'; errors: WorkflowError[] }
  | { kind: 'notFound' }

export interface InterruptedChange {
  name: string
  enabled: boolean
}

export type LoadState = 'idle' | 'loading' | 'ready' | 'failed'

export interface WorkflowStore {
  list: ComputedRef<readonly WorkflowOverview[]>
  state: ComputedRef<LoadState>
  error: Readonly<Ref<unknown>>
  load(): Promise<void>
  get(id: string): Promise<Workflow | undefined>
  find(id: string): WorkflowOverview | undefined
  create(name: string, draft: Draft): Promise<SaveOutcome>
  update(id: string, name: string, draft: Draft): Promise<SaveOutcome>
  /** Shows the new state at once, and the old one again when the server does not take it. */
  setEnabled(id: string, enabled: boolean): Promise<SaveOutcome>
  /** Returns, once, the change that the end of this account's session kept from being made. */
  takeInterrupted(): InterruptedChange | undefined
  isChanging(id: string): boolean
  remove(id: string): Promise<void>
  runs(id: string, first: number, before?: string): Promise<Run[]>
  run(id: string): Promise<RunDetails | undefined>
}

const WORKFLOWS_KEY: InjectionKey<WorkflowStore> = Symbol('workflows')

type SaveResult =
  | { __typename: 'WorkflowSaved'; workflow: WorkflowOverviewFieldsFragment }
  | { __typename: 'InvalidWorkflow'; errors: WorkflowError[] }
  | { __typename: 'WorkflowNotFound' }

export function createWorkflowStore({
  api,
  account,
}: Pick<Session, 'account'> & { api: ApiClient }) {
  const fetched = ref<WorkflowOverview[]>([])
  const loadState = ref<LoadState>('idle')
  const error = ref<unknown>(null)
  const changing = ref<Record<string, boolean>>({})
  const owner = ref<string>()
  let interrupted: InterruptedChange | undefined
  let changes = 0

  const isOwners = computed(
    () => owner.value !== undefined && owner.value === account.value?.username,
  )

  function forget(id: string) {
    changes++
    fetched.value = fetched.value.filter((w) => w.id !== id)
  }

  function keep(workflow: WorkflowOverviewFieldsFragment): WorkflowOverview {
    changes++
    const converted = overviewFrom(workflow)
    const known = fetched.value.some((w) => w.id === converted.id)
    fetched.value = known
      ? fetched.value.map((w) => (w.id === converted.id ? converted : w))
      : [...fetched.value, converted]
    return converted
  }

  function outcomeOf(id: string | undefined, result: SaveResult): SaveOutcome {
    switch (result.__typename) {
      case 'WorkflowSaved':
        return { kind: 'saved', workflow: keep(result.workflow) }
      case 'InvalidWorkflow':
        return { kind: 'invalid', errors: result.errors }
      default:
        if (id !== undefined) forget(id)
        return { kind: 'notFound' }
    }
  }

  async function fetchAll(): Promise<WorkflowOverview[]> {
    const all: WorkflowOverview[] = []
    let after: string | null = null
    for (;;) {
      const page: WorkflowOverviewFieldsFragment[] = (
        await api.request(workflowsQuery, { first: PAGE_SIZE, after })
      ).workflows
      all.push(...page.map(overviewFrom))
      if (page.length < PAGE_SIZE) return all
      after = page[page.length - 1]!.id
    }
  }

  const store: WorkflowStore = {
    list: computed(() =>
      isOwners.value
        ? fetched.value.map((w) => ({ ...w, enabled: changing.value[w.id] ?? w.enabled }))
        : [],
    ),
    state: computed(() => (isOwners.value ? loadState.value : 'idle')),
    error,
    async load() {
      if (!isOwners.value) {
        owner.value = account.value?.username
        fetched.value = []
        loadState.value = 'idle'
      }
      const asked = owner.value
      if (loadState.value !== 'ready') loadState.value = 'loading'
      try {
        let all: WorkflowOverview[]
        let seen: number
        do {
          seen = changes
          all = await fetchAll()
          if (owner.value !== asked) return
        } while (seen !== changes)
        fetched.value = all
        error.value = null
        loadState.value = 'ready'
      } catch (cause) {
        if (owner.value !== asked) return
        error.value = cause
        if (loadState.value !== 'ready') loadState.value = 'failed'
      }
    },
    async get(id) {
      const { workflow } = await api.request(workflowQuery, { id })
      return workflow ? fromServer(workflow) : undefined
    },
    find(id) {
      return store.list.value.find((workflow) => workflow.id === id)
    },
    async create(name, draft) {
      const input = toInput(name, draft)
      const { createWorkflow: result } = await api.request(createWorkflowMutation, { input })
      return outcomeOf(undefined, result)
    },
    async update(id, name, draft) {
      const input = toInput(name, draft)
      const { updateWorkflow: result } = await api.request(updateWorkflowMutation, { id, input })
      return outcomeOf(id, result)
    },
    async setEnabled(id, enabled) {
      changing.value = { ...changing.value, [id]: enabled }
      try {
        const { setWorkflowEnabled: result } = await api.request(setWorkflowEnabledMutation, {
          id,
          enabled,
        })
        return outcomeOf(id, result)
      } catch (cause) {
        const name = fetched.value.find((w) => w.id === id)?.name
        if (name && cause instanceof ApiError && cause.kind === 'unauthenticated') {
          interrupted = { name, enabled }
        }
        throw cause
      } finally {
        changing.value = Object.fromEntries(
          Object.entries(changing.value).filter(([key]) => key !== id),
        )
      }
    },
    takeInterrupted() {
      const taken = isOwners.value ? interrupted : undefined
      interrupted = undefined
      return taken
    },
    isChanging(id) {
      return id in changing.value
    },
    async remove(id) {
      await api.request(deleteWorkflowMutation, { id })
      forget(id)
    },
    async runs(workflow, first, before) {
      return (await api.request(runsQuery, { workflow, first, before: before ?? null })).runs
    },
    async run(id) {
      return (await api.request(runQuery, { id })).run ?? undefined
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
