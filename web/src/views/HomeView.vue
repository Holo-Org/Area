<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useApiErrorText } from '@/api/useApiErrorText'
import WorkflowCard from '@/components/WorkflowCard.vue'
import { useSession } from '@/session'
import { useWorkflows } from '@/workflows'
import { usePolling } from '@/workflows/usePolling'

const { t } = useI18n()
const session = useSession()
const route = useRoute()
const workflows = useWorkflows()
const apiErrorText = useApiErrorText()

function refresh() {
  if (session.isSignedIn.value) void workflows.refresh()
}

onMounted(refresh)
usePolling(refresh)

const deleted = ref('')
const notice = computed(() => {
  if (deleted.value) return t('workflows.card.deleted', { name: deleted.value })
  const id = route.query.saved
  const saved = typeof id === 'string' ? workflows.find(id) : undefined
  if (!saved) return ''
  return t(saved.enabled ? 'workflows.saved' : 'workflows.savedOff', { name: saved.name })
})

function remove(id: string) {
  deleted.value = workflows.find(id)?.name ?? ''
  workflows.remove(id)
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
      <div class="top">
        <RouterLink
          v-if="session.account.value?.emailConfirmed !== false"
          :to="{ name: 'builder' }"
          class="button button-primary"
        >
          {{ t('home.newWorkflow') }}
        </RouterLink>
        <p class="note">{{ t('workflows.note') }}</p>
      </div>
      <p role="status" :class="{ notice }">{{ notice }}</p>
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
            :last-run="workflows.runsOf(workflow.id)[0]"
            :last-checked="workflows.lastCheckedOf(workflow.id)"
            @toggle="(enabled) => workflows.setEnabled(workflow.id, enabled)"
            @remove="remove(workflow.id)"
          />
        </li>
      </ul>
      <p v-else class="empty">{{ t('workflows.empty') }}</p>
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

.top {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem 1rem;
}

.notice {
  padding: 0.6rem 1rem;
  border-left: 4px solid var(--color-heading);
  border-radius: 4px;
  background: var(--color-background-mute);
  color: var(--color-heading);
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
