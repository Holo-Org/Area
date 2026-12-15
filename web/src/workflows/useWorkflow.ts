import { computed, onMounted, ref } from 'vue'
import { useWorkflows } from '.'

export type WorkflowLoad = 'loading' | 'ready' | 'missing' | 'failed'

export function useWorkflow(id: string, { fresh = false } = {}) {
  const workflows = useWorkflows()
  const state = ref<WorkflowLoad>(!fresh && workflows.find(id) ? 'ready' : 'loading')
  const error = ref<unknown>(null)
  const workflow = computed(() => workflows.find(id))

  async function load() {
    if (fresh || !workflow.value) state.value = 'loading'
    try {
      const found = await workflows.get(id)
      state.value = found ? 'ready' : 'missing'
      error.value = null
    } catch (cause) {
      error.value = cause
      if (state.value === 'loading') state.value = 'failed'
    }
  }

  onMounted(load)
  return { workflow, state, error, load }
}
