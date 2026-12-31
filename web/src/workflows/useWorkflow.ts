import { onMounted, ref, shallowRef } from 'vue'
import { useWorkflows, type Workflow } from '.'

export type WorkflowLoad = 'loading' | 'ready' | 'missing' | 'failed'

export function useWorkflow(id: string) {
  const workflows = useWorkflows()
  const state = ref<WorkflowLoad>('loading')
  const error = ref<unknown>(null)
  const workflow = shallowRef<Workflow>()

  async function load() {
    if (state.value === 'failed') state.value = 'loading'
    try {
      workflow.value = await workflows.get(id)
      state.value = workflow.value ? 'ready' : 'missing'
      error.value = null
    } catch (cause) {
      error.value = cause
      if (state.value === 'loading') state.value = 'failed'
    }
  }

  onMounted(load)
  return { workflow, state, error, load }
}
