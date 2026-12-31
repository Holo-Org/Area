<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useApiErrorText } from '@/api/useApiErrorText'
import RunCard from '@/components/RunCard.vue'
import { usePolling } from '@/workflows/usePolling'
import { useRuns } from '@/workflows/useRuns'
import { useRunText } from '@/workflows/useRunText'
import { useWorkflow } from '@/workflows/useWorkflow'

const { t } = useI18n()
const route = useRoute()
const apiErrorText = useApiErrorText()
const { checkedText } = useRunText()

const id = String(route.params.id)
const { workflow, state, error, load } = useWorkflow(id)
const history = useRuns(id)
usePolling(() => {
  void load()
  void history.load()
})
const checked = computed(() => checkedText(workflow.value?.lastCheckedAt ?? null))
</script>

<template>
  <section v-if="workflow" class="page">
    <h1>{{ t('workflows.history.title', { name: workflow.name }) }}</h1>
    <p>{{ workflow.enabled ? checked : t('workflows.history.disabled') }}</p>
    <h2>{{ t('workflows.history.runs') }}</h2>
    <p v-if="history.state.value === 'loading'" role="status">
      {{ t('workflows.history.loading') }}
    </p>
    <div v-else-if="history.error.value" role="alert" class="failed">
      <p>
        {{ t('workflows.history.loadFailed', { reason: apiErrorText(history.error.value) }) }}
      </p>
      <button type="button" class="button button-secondary" @click="history.load">
        {{ t('workflows.retry') }}
      </button>
    </div>
    <template v-if="history.runs.value.length">
      <ol class="runs">
        <li v-for="run in history.runs.value" :key="run.id"><RunCard :run="run" /></li>
      </ol>
      <button
        v-if="history.hasOlder.value"
        type="button"
        class="button button-secondary older"
        @click="history.loadOlder"
      >
        {{ t('workflows.history.older') }}
      </button>
    </template>
    <p v-else-if="history.state.value === 'ready'" class="empty">
      {{ t('workflows.history.empty') }}
    </p>

    <RouterLink :to="{ name: 'home' }">{{ t('workflows.back') }}</RouterLink>
  </section>
  <section v-else-if="state === 'missing'">
    <h1>{{ t('workflows.missing') }}</h1>
    <RouterLink :to="{ name: 'home' }">{{ t('workflows.back') }}</RouterLink>
  </section>
  <section v-else-if="state === 'failed'">
    <h1>{{ t('workflows.history.runs') }}</h1>
    <p role="alert">{{ t('workflows.loadFailed', { reason: apiErrorText(error) }) }}</p>
    <button type="button" class="button button-secondary" @click="load">
      {{ t('workflows.retry') }}
    </button>
  </section>
  <p v-else role="status">{{ t('workflows.loading') }}</p>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

h2 {
  color: var(--color-heading);
}

.failed {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem 1rem;
}

.runs {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  padding: 0;
  list-style: none;
}

.older {
  align-self: center;
}

.empty {
  padding: 1rem;
  border: 1px dashed var(--color-border-hover);
  border-radius: 6px;
  text-align: center;
}
</style>
