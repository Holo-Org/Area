<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useApiErrorText } from '@/api/useApiErrorText'
import WorkflowEditor from '@/workflows/WorkflowEditor.vue'
import { useWorkflow } from '@/workflows/useWorkflow'
import type { Workflow } from '@/workflows'

const { t } = useI18n()
const route = useRoute()
const apiErrorText = useApiErrorText()

const id = typeof route.params.id === 'string' ? route.params.id : undefined
const loaded = id ? useWorkflow(id, { fresh: true }) : undefined
const saved = ref<Workflow>()
if (loaded) {
  watch(loaded.state, (state) => {
    if (state === 'ready' && !saved.value) saved.value = loaded.workflow.value
  })
}
</script>

<template>
  <WorkflowEditor v-if="!loaded" />
  <WorkflowEditor v-else-if="saved" :saved="saved" />
  <section v-else-if="loaded.state.value === 'missing'">
    <h1>{{ t('workflows.missing') }}</h1>
    <RouterLink :to="{ name: 'home' }">{{ t('workflows.back') }}</RouterLink>
  </section>
  <section v-else-if="loaded.state.value === 'failed'">
    <h1>{{ t('builder.title') }}</h1>
    <p role="alert">
      {{ t('workflows.loadFailed', { reason: apiErrorText(loaded.error.value) }) }}
    </p>
    <button type="button" class="button button-secondary" @click="loaded.load">
      {{ t('workflows.retry') }}
    </button>
  </section>
  <p v-else role="status">{{ t('workflows.loading') }}</p>
</template>
