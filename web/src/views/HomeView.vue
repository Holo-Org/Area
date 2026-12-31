<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useApiErrorText } from '@/api/useApiErrorText'
import { useCatalogue } from '@/builder/useCatalogue'
import WorkflowCard from '@/components/WorkflowCard.vue'
import { isNativeApp } from '@/platform'
import { useSession } from '@/session'
import { useWorkflows, type InterruptedChange, type WorkflowError } from '@/workflows'
import { usePolling } from '@/workflows/usePolling'
import { useWorkflowErrorText } from '@/workflows/useWorkflowErrorText'

interface Problem {
  title: string
  errors?: string[]
  edit?: { id: string; name: string }
}

const { t } = useI18n()
const session = useSession()
const route = useRoute()
const workflows = useWorkflows()
const { catalogue } = useCatalogue()
const apiErrorText = useApiErrorText()
const workflowErrorText = useWorkflowErrorText()

function refresh() {
  if (session.isSignedIn.value) void workflows.load()
}

onMounted(refresh)
usePolling(refresh)

function notApplied({ name, enabled }: InterruptedChange, reason: string): Problem {
  return { title: t(enabled ? 'workflows.stillOff' : 'workflows.stillOn', { name, reason }) }
}

const native = isNativeApp()
const interrupted = workflows.takeInterrupted()
const problem = ref(interrupted && notApplied(interrupted, t('workflows.interrupted')))
const deleted = ref('')
const notice = computed(() => {
  if (deleted.value) return t('workflows.card.deleted', { name: deleted.value })
  const id = route.query.saved
  const saved = typeof id === 'string' ? workflows.find(id) : undefined
  if (!saved) return ''
  return t(saved.enabled ? 'workflows.saved' : 'workflows.savedOff', { name: saved.name })
})

async function textsOf(id: string, errors: WorkflowError[]): Promise<string[]> {
  const draft = (await workflows.get(id))?.draft
  return errors.map((error) =>
    draft ? workflowErrorText(error, draft, catalogue.value) : error.message,
  )
}

async function toggle(id: string, enabled: boolean) {
  const name = workflows.find(id)?.name ?? ''
  problem.value = undefined
  try {
    const outcome = await workflows.setEnabled(id, enabled)
    if (outcome.kind === 'notFound') problem.value = { title: t('workflows.gone', { name }) }
    if (outcome.kind === 'invalid') {
      problem.value = {
        title: t('workflows.cannotTurnOn', { name }),
        errors: await textsOf(id, outcome.errors),
        edit: { id, name },
      }
    }
  } catch (error) {
    problem.value = notApplied({ name, enabled }, apiErrorText(error))
  }
}

async function remove(id: string) {
  const name = workflows.find(id)?.name ?? ''
  problem.value = undefined
  try {
    await workflows.remove(id)
    deleted.value = name
  } catch (error) {
    problem.value = { title: t('workflows.notDeleted', { name, reason: apiErrorText(error) }) }
  }
}
</script>

<template>
  <section class="home">
    <h1>{{ t('home.title') }}</h1>
    <template v-if="session.isSignedIn.value">
      <p v-if="session.account.value?.emailConfirmed === false" class="notice">
        {{ t('home.unconfirmed') }}
        <RouterLink :to="{ name: 'confirm' }">{{ t('home.confirmNow') }}</RouterLink>
      </p>
      <RouterLink v-else-if="!native" :to="{ name: 'builder' }" class="button button-primary new">
        {{ t('home.newWorkflow') }}
      </RouterLink>
      <p role="status" :class="{ notice }">{{ notice }}</p>
      <div v-if="problem" role="alert" class="notice">
        <p>{{ problem.title }}</p>
        <ul v-if="problem.errors">
          <li v-for="text in problem.errors" :key="text">{{ text }}</li>
        </ul>
        <p v-if="problem.edit && native">{{ t('workflows.editOnWeb') }}</p>
        <RouterLink
          v-else-if="problem.edit"
          :to="{ name: 'workflow-edit', params: { id: problem.edit.id } }"
        >
          {{ t('workflows.card.editNamed', { name: problem.edit.name }) }}
        </RouterLink>
      </div>
      <p v-if="workflows.state.value === 'loading'">{{ t('workflows.loading') }}</p>
      <div v-else-if="workflows.state.value === 'failed'" role="alert" class="failed">
        <p>{{ t('workflows.loadFailed', { reason: apiErrorText(workflows.error.value) }) }}</p>
        <button type="button" class="button button-secondary" @click="refresh">
          {{ t('workflows.retry') }}
        </button>
      </div>
      <ul v-else-if="workflows.list.value.length" class="list">
        <li v-for="workflow in workflows.list.value" :key="workflow.id">
          <WorkflowCard
            :workflow="workflow"
            :changing="workflows.isChanging(workflow.id)"
            @toggle="(enabled) => toggle(workflow.id, enabled)"
            @remove="remove(workflow.id)"
          />
        </li>
      </ul>
      <p v-else class="empty">{{ t(native ? 'workflows.emptyInApp' : 'workflows.empty') }}</p>
    </template>
    <p v-else>{{ t('home.intro') }}</p>
  </section>
</template>

<style scoped>
.failed {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem 1rem;
}

.home {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.new {
  align-self: flex-start;
}

.notice {
  padding: 0.6rem 1rem;
  border-left: 4px solid var(--color-heading);
  border-radius: 4px;
  background: var(--color-background-mute);
  color: var(--color-heading);
}

.notice ul {
  padding-left: 1.2rem;
}

.list {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  padding: 0;
  list-style: none;
}

.empty {
  padding: 1rem;
  border: 1px dashed var(--color-border-hover);
  border-radius: 6px;
  text-align: center;
}
</style>
