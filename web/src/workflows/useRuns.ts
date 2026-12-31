import { onMounted, ref, shallowRef } from 'vue'
import { useWorkflows, type LoadState, type Run } from '.'

export const RUNS_PAGE = 20

export function useRuns(workflow: string) {
  const workflows = useWorkflows()
  const runs = shallowRef<Run[]>([])
  const state = ref<LoadState>('loading')
  const error = ref<unknown>(null)
  const hasOlder = ref(false)

  async function attempt(fetch: () => Promise<void>) {
    try {
      await fetch()
      state.value = 'ready'
      error.value = null
    } catch (cause) {
      error.value = cause
      if (state.value !== 'ready') state.value = 'failed'
    }
  }

  function load() {
    if (state.value === 'failed') state.value = 'loading'
    return attempt(async () => {
      const newest = await workflows.runs(workflow, RUNS_PAGE)
      const ids = new Set(newest.map((run) => run.id))
      const joined = runs.value.some((run) => ids.has(run.id))
      if (joined) {
        runs.value = [...newest, ...runs.value.filter((run) => !ids.has(run.id))]
      } else {
        runs.value = newest
        hasOlder.value = newest.length === RUNS_PAGE
      }
    })
  }

  function loadOlder() {
    return attempt(async () => {
      const oldest = runs.value[runs.value.length - 1]?.id
      const older = await workflows.runs(workflow, RUNS_PAGE, oldest)
      const ids = new Set(runs.value.map((run) => run.id))
      runs.value = [...runs.value, ...older.filter((run) => !ids.has(run.id))]
      hasOlder.value = older.length === RUNS_PAGE
    })
  }

  onMounted(load)
  return { runs, state, error, hasOlder, load, loadOlder }
}
