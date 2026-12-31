<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RunNodeState } from '@/api/generated/graphql'
import { useApiErrorText } from '@/api/useApiErrorText'
import { useWorkflows, type Run, type RunDetails } from '@/workflows'
import { useRunText } from '@/workflows/useRunText'

const props = defineProps<{ run: Run }>()
const { t } = useI18n()
const workflows = useWorkflows()
const apiErrorText = useApiErrorText()
const { componentLabel, comparisonText, outcomeText, problemText, dateText } = useRunText()

const open = ref(false)
const details = shallowRef<RunDetails>()
const error = ref<unknown>(null)
const stepsId = computed(() => `run-${props.run.id}-steps`)
const when = computed(() => dateText(props.run.startedAt, 'medium'))

async function load() {
  try {
    details.value = await workflows.run(props.run.id)
    error.value = null
  } catch (cause) {
    error.value = cause
  }
}

watch([open, () => props.run], () => {
  const { status } = props.run
  if (open.value && (status === 'RUNNING' || details.value?.status !== status)) void load()
})

const lanes = computed(() => {
  const nodes = details.value?.nodes ?? []
  const lane = (branch: RunDetails['nodes'][number]['branch']) =>
    nodes.filter((node) => node.branch === branch)
  return { before: lane(null), after: [...lane('THEN'), ...lane('ELSE')] }
})

const MARKS: Record<RunNodeState, string> = {
  DONE: '✓',
  SKIPPED: '–',
  STOPPED: '■',
  FAILED: '✗',
  NOT_REACHED: '·',
}

function nodeText({ name, component, branch }: RunDetails['nodes'][number]) {
  const lane = branch && t(branch === 'THEN' ? 'builder.ifTrue' : 'builder.otherwise')
  return [lane, name, componentLabel(component)].filter(Boolean).join(' · ')
}
</script>

<template>
  <article class="run" :class="run.status.toLowerCase()">
    <header class="head">
      <h3>{{ outcomeText(run) }}</h3>
      <time :datetime="run.startedAt">{{ when }}</time>
    </header>
    <p v-if="run.problem" class="problem">{{ problemText(run) }}</p>
    <button
      type="button"
      class="button button-secondary"
      :aria-expanded="open"
      :aria-controls="open ? stepsId : undefined"
      :aria-label="t('workflows.history.stepsOf', { when })"
      @click="open = !open"
    >
      {{ t('workflows.history.steps') }}
    </button>
    <div v-if="open" :id="stepsId">
      <div v-if="error" role="alert">
        <p>{{ t('workflows.history.stepsFailed', { reason: apiErrorText(error) }) }}</p>
        <button type="button" class="button button-secondary" @click="load">
          {{ t('workflows.retry') }}
        </button>
      </div>
      <p v-else-if="!details" role="status">{{ t('workflows.history.loading') }}</p>
      <ol v-else class="steps">
        <li v-for="node in lanes.before" :key="node.name" class="step">
          <span class="mark" aria-hidden="true">{{ MARKS[node.state] }}</span>
          <div>
            <strong>{{ nodeText(node) }}</strong>
            <p>{{ t(`workflows.history.states.${node.state}`) }}</p>
          </div>
        </li>
        <li v-if="details.condition" class="step">
          <span class="mark" aria-hidden="true">{{ details.condition.holds ? '✓' : '✗' }}</span>
          <div>
            <strong>
              {{ t('builder.condition') }} ·
              {{ t(`workflows.history.connectives.${details.condition.connective}`) }}
            </strong>
            <ul class="comparisons">
              <li v-for="(comparison, i) in details.condition.comparisons" :key="i">
                {{
                  t(comparison.holds ? 'workflows.history.holds' : 'workflows.history.fails', {
                    comparison: comparisonText(comparison),
                  })
                }}
              </li>
            </ul>
          </div>
        </li>
        <li v-for="node in lanes.after" :key="`${node.branch}-${node.name}`" class="step">
          <span class="mark" aria-hidden="true">{{ MARKS[node.state] }}</span>
          <div>
            <strong>{{ nodeText(node) }}</strong>
            <p>{{ t(`workflows.history.states.${node.state}`) }}</p>
          </div>
        </li>
      </ol>
    </div>
  </article>
</template>

<style scoped>
.run {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.5rem;
  padding: 1rem;
  border: 1px solid var(--color-border);
  border-left: 4px solid var(--color-heading);
  border-radius: 8px;
}

.run.stopped {
  border-left-style: dashed;
}

.run.failed {
  border-left-width: 8px;
  border-left-style: double;
}

.run.running {
  border-left-style: dotted;
}

.head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.5rem;
  width: 100%;
}

.head h3 {
  color: var(--color-heading);
  font-weight: 700;
}

.problem {
  font-weight: 600;
}

.steps {
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
  padding: 0;
  list-style: none;
}

.step {
  display: flex;
  gap: 0.6rem;
}

.mark {
  width: 1em;
  color: var(--color-heading);
  font-weight: 700;
}

.step strong {
  color: var(--color-heading);
}

.comparisons {
  padding-left: 1.2rem;
  font-size: 0.9rem;
  overflow-wrap: anywhere;
}
</style>
