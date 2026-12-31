<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { isNativeApp } from '@/platform'
import type { WorkflowOverview } from '@/workflows'
import { useRunText } from '@/workflows/useRunText'

const props = defineProps<{ workflow: WorkflowOverview; changing?: boolean }>()
const emit = defineEmits<{ toggle: [enabled: boolean]; remove: [] }>()
const { t } = useI18n()
const { componentLabel, comparisonText, outcomeText, dateText, checkedText } = useRunText()

const native = isNativeApp()
const toggleId = computed(() => `toggle-${props.workflow.id}`)
const labels = (components: string[]) => components.map(componentLabel)

const confirming = ref(false)
const keepButton = ref<HTMLButtonElement>()
const deleteButton = ref<HTMLButtonElement>()

async function ask(asking: boolean) {
  confirming.value = asking
  await nextTick()
  const button = asking ? keepButton.value : deleteButton.value
  button?.focus()
}

const conditionText = computed(() => {
  const c = props.workflow.condition
  if (!c) return ''
  const texts = c.comparisons.map(comparisonText)
  return texts.length > 1
    ? `${t(`builder.connectives.${c.connective}`)}: ${texts.join('; ')}`
    : (texts[0] ?? '')
})

const branches = computed(() => {
  const c = props.workflow.condition
  if (!c) return []
  return [
    { title: t('builder.ifTrue'), steps: labels(c.then) },
    { title: t('builder.otherwise'), steps: labels(c.else) },
  ]
})

const lastRunText = computed(() => {
  const { lastRun, lastCheckedAt } = props.workflow
  return lastRun
    ? t('workflows.card.lastRun', {
        when: dateText(lastRun.startedAt),
        outcome: outcomeText(lastRun),
      })
    : `${t('workflows.card.noRun')} ${checkedText(lastCheckedAt)}`
})
</script>

<template>
  <article class="card" :class="{ off: !workflow.enabled }">
    <header class="head">
      <h2>{{ workflow.name }}</h2>
      <label :for="toggleId" class="toggle">
        <input
          :id="toggleId"
          type="checkbox"
          :checked="workflow.enabled"
          :aria-disabled="changing"
          @click="changing && $event.preventDefault()"
          @change="emit('toggle', ($event.target as HTMLInputElement).checked)"
        />
        {{ t('workflows.card.enabled') }}
        <span class="visually-hidden">{{ workflow.name }}</span>
      </label>
    </header>
    <dl>
      <dt>{{ t('workflows.card.when') }}</dt>
      <dd>{{ componentLabel(workflow.trigger) }}</dd>
      <template v-if="workflow.reactions.length">
        <dt>{{ t('workflows.card.then') }}</dt>
        <dd>
          <ul>
            <li v-for="(label, i) in labels(workflow.reactions)" :key="i">{{ label }}</li>
          </ul>
        </dd>
      </template>
      <template v-if="workflow.condition">
        <dt>{{ t('workflows.card.if') }}</dt>
        <dd class="condition">{{ conditionText }}</dd>
        <template v-for="branch in branches" :key="branch.title">
          <dt>{{ branch.title }}</dt>
          <dd>
            <ul v-if="branch.steps.length">
              <li v-for="(label, i) in branch.steps" :key="i">{{ label }}</li>
            </ul>
            <template v-else>{{ t('workflows.card.nothing') }}</template>
          </dd>
        </template>
      </template>
    </dl>
    <p class="last-run">{{ lastRunText }}</p>
    <div v-if="confirming" class="actions" role="group" :aria-labelledby="`${toggleId}-question`">
      <p :id="`${toggleId}-question`" class="question">
        {{ t('workflows.card.deleteQuestion', { name: workflow.name }) }}
      </p>
      <button type="button" class="button button-primary" @click="emit('remove')">
        {{ t('workflows.card.deleteForGood') }}
      </button>
      <button ref="keepButton" type="button" class="button button-secondary" @click="ask(false)">
        {{ t('workflows.card.keep') }}
      </button>
    </div>
    <div v-else class="actions">
      <RouterLink
        :to="{ name: 'workflow-history', params: { id: workflow.id } }"
        class="button button-secondary"
        :aria-label="t('workflows.card.historyNamed', { name: workflow.name })"
      >
        {{ t('workflows.card.history') }}
      </RouterLink>
      <RouterLink
        v-if="!native"
        :to="{ name: 'workflow-edit', params: { id: workflow.id } }"
        class="button button-secondary"
        :aria-label="t('workflows.card.editNamed', { name: workflow.name })"
      >
        {{ t('workflows.card.edit') }}
      </RouterLink>
      <button
        ref="deleteButton"
        type="button"
        class="button button-secondary"
        :aria-label="t('workflows.card.deleteNamed', { name: workflow.name })"
        @click="ask(true)"
      >
        {{ t('workflows.card.delete') }}
      </button>
    </div>
  </article>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  padding: 1rem;
  border: 1px solid var(--color-border);
  border-radius: 8px;
}

.card.off dl {
  opacity: 0.65;
}

.head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.head h2 {
  color: var(--color-heading);
  font-size: 1.15rem;
  font-weight: 700;
}

.toggle {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-weight: 600;
}

.toggle input {
  width: 1.2rem;
  height: 1.2rem;
}

dl {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 0.3rem 1rem;
}

dt {
  color: var(--color-heading);
  font-weight: 600;
}

dd ul {
  padding-left: 1.1rem;
}

.condition {
  overflow-wrap: anywhere;
}

.last-run {
  font-size: 0.9rem;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.question {
  flex-basis: 100%;
  color: var(--color-heading);
  font-weight: 600;
}
</style>
