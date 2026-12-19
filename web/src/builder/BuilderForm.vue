<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AddStep from './AddStep.vue'
import ConditionEditor from './ConditionEditor.vue'
import StepCard from './StepCard.vue'
import StepItem from './StepItem.vue'
import { formatKeyPath } from './keyPath'
import {
  MAX_NODES,
  comparisonCheck,
  conditionIssues,
  hasReaction,
  nodeCount,
  nodeNames,
  upstreamOf,
  workflowIssues,
  type Lane,
  type StepCatalogue,
} from './model'
import type { Builder } from './useBuilder'
import { useIssueText } from './useIssueText'

const props = defineProps<{
  builder: Builder
  catalogue: StepCatalogue
  connected: (service: string) => boolean
}>()
const { t } = useI18n()
const { issueText, warningText } = useIssueText()

const draft = props.builder.draft
const names = computed(() => nodeNames(draft.value))
const full = computed(() => nodeCount(draft.value) >= MAX_NODES)
const tooMany = computed(() => workflowIssues(draft.value).map(issueText))

function sourcesOf(id: string) {
  return upstreamOf(draft.value, id, props.catalogue)
}

const conditionSources = computed(() =>
  draft.value.condition ? sourcesOf(draft.value.condition.id) : [],
)
const conditionProblems = computed(() =>
  draft.value.condition
    ? conditionIssues(draft.value.condition, conditionSources.value, props.catalogue.comparisons)
    : [],
)
const conditionWarnings = computed(() =>
  draft.value.condition
    ? comparisonCheck(draft.value.condition, conditionSources.value, props.catalogue.comparisons)
        .warnings
    : [],
)

function firstComparison() {
  const trigger = upstreamOf(draft.value, '', props.catalogue)[0]
  const key = trigger?.keys[0]
  const keyPath = key ? formatKeyPath(trigger.node, key.id) : ''
  const comparison = props.catalogue.comparisons.find(
    (def) => def.rightSide !== 'unsupported' && (!key || def.kinds.includes(key.kind)),
  )
  return { keyPath, comparison: comparison?.id ?? '', value: '' }
}
const open = ref(new Set<string>())
const status = ref('')

function toggle(id: string) {
  if (open.value.has(id)) open.value.delete(id)
  else open.value.add(id)
}

async function focusFirstField(id: string) {
  await nextTick()
  document.getElementById(`${id}-component`)?.focus()
}

function add(lane: Lane, index: number, kind: 'reaction' | 'condition') {
  if (kind === 'condition') {
    const id = props.builder.addCondition(firstComparison())
    open.value.add(id)
    status.value = t('builder.status.conditionAdded')
    void nextTick().then(() =>
      document.querySelector<HTMLElement>(`[data-step-id="${id}"]`)?.focus(),
    )
    return
  }
  const step = props.builder.addReaction(lane, index)
  open.value.add(step.id)
  status.value = t('builder.status.stepAdded')
  void focusFirstField(step.id)
}

function remove(id: string) {
  props.builder.removeReaction(id)
  open.value.delete(id)
  status.value = t('builder.status.stepRemoved')
}

function removeCondition() {
  const id = draft.value.condition?.id
  const { moved, dropped } = props.builder.removeCondition()
  if (id) open.value.delete(id)
  status.value = t('builder.status.conditionRemoved', { moved, dropped }, dropped)
}

function nameOf(id: string): string {
  return names.value.get(id) ?? ''
}

const branches = computed(() => {
  const c = draft.value.condition
  return c
    ? ([
        ['then', t('builder.ifTrue'), c.then],
        ['else', t('builder.otherwise'), c.else],
      ] as const)
    : []
})
</script>

<template>
  <div class="builder">
    <p class="visually-hidden" role="status">{{ status }}</p>

    <h2 class="visually-hidden">{{ t('builder.steps') }}</h2>
    <ol class="steps">
      <li class="step">
        <StepItem
          :step="draft.trigger"
          :name="nameOf(draft.trigger.id)"
          kind="action"
          :catalogue="catalogue"
          :connected="connected"
          :open="open.has(draft.trigger.id)"
          @toggle="toggle(draft.trigger.id)"
          @component="builder.setComponent(draft.trigger.id, $event)"
          @setting="
            (param, value, label) => builder.setSetting(draft.trigger.id, param, value, label)
          "
        />
        <AddStep
          v-if="!full"
          :label="t('builder.addAfter', { step: nameOf(draft.trigger.id) })"
          :allow-condition="!draft.condition && draft.reactions.length === 0"
          @add="add('main', 0, $event)"
        />
      </li>

      <li v-for="(step, i) in draft.reactions" :key="step.id" class="step">
        <StepItem
          :step="step"
          :name="nameOf(step.id)"
          kind="reaction"
          :catalogue="catalogue"
          :connected="connected"
          :open="open.has(step.id)"
          :sources="sourcesOf(step.id)"
          @toggle="toggle(step.id)"
          @component="builder.setComponent(step.id, $event)"
          @setting="(param, value, label) => builder.setSetting(step.id, param, value, label)"
          @remove="remove(step.id)"
        />
        <AddStep
          v-if="!full"
          :label="t('builder.addAfter', { step: nameOf(step.id) })"
          :allow-condition="!draft.condition && i === draft.reactions.length - 1"
          @add="add('main', i + 1, $event)"
        />
      </li>

      <li v-if="draft.condition" class="step">
        <StepCard
          :id="draft.condition.id"
          name="condition"
          kind="condition"
          :title="t('builder.condition')"
          :issues="conditionProblems.map(issueText)"
          :warnings="conditionWarnings.map(warningText)"
          :open="open.has(draft.condition.id)"
          @toggle="toggle(draft.condition.id)"
        >
          <p class="note">{{ t('builder.conditionNote') }}</p>
          <ConditionEditor
            :builder="builder"
            :condition="draft.condition"
            :catalogue="catalogue"
            :sources="conditionSources"
          />
          <p
            v-if="conditionProblems.some((issue) => issue.code === 'both_branches_empty')"
            class="note"
          >
            {{ t('builder.issues.bothBranchesEmpty') }}
          </p>
          <button type="button" class="remove" @click="removeCondition">
            {{ t('builder.removeCondition') }}
          </button>
        </StepCard>
      </li>
    </ol>

    <p v-if="!hasReaction(draft)" class="hint-empty">{{ t('builder.issues.noReaction') }}</p>
    <p v-for="text in tooMany" :key="text" class="hint-empty">{{ text }}</p>
    <p v-if="full" class="hint-empty">{{ t('builder.full', { max: MAX_NODES }) }}</p>

    <div v-if="draft.condition" class="branches">
      <section v-for="[lane, title, steps] in branches" :key="lane" class="branch">
        <h2>{{ title }}</h2>
        <ol class="steps">
          <li v-for="(step, i) in steps" :key="step.id" class="step">
            <StepItem
              :step="step"
              :name="nameOf(step.id)"
              kind="reaction"
              :catalogue="catalogue"
              :connected="connected"
              :open="open.has(step.id)"
              :sources="sourcesOf(step.id)"
              @toggle="toggle(step.id)"
              @component="builder.setComponent(step.id, $event)"
              @setting="(param, value, label) => builder.setSetting(step.id, param, value, label)"
              @remove="remove(step.id)"
            />
            <AddStep
              v-if="!full"
              :label="t('builder.addAfter', { step: nameOf(step.id) })"
              :allow-condition="false"
              @add="add(lane, i + 1, $event)"
            />
          </li>
        </ol>
        <div v-if="steps.length === 0" class="empty">
          <p>{{ t('builder.emptyBranch') }}</p>
          <AddStep
            v-if="!full"
            :label="t('builder.addToBranch', { branch: title })"
            :allow-condition="false"
            @add="add(lane, 0, $event)"
          />
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.steps {
  margin: 0;
  padding: 0;
  list-style: none;
}

.builder > .steps,
.hint-empty {
  max-width: 36rem;
  margin: 0 auto;
}

.hint-empty {
  padding: 0.5rem 0;
  text-align: center;
}

.note {
  padding-top: 0.6rem;
}

.remove {
  margin-top: 0.7rem;
  padding: 0.2rem 0.7rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 6px;
  background: none;
  color: var(--color-heading);
  font: inherit;
  font-size: 0.9rem;
  cursor: pointer;
}

.remove:hover,
.remove:focus-visible {
  background: var(--color-border);
}

.branches {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem;
  margin-top: 0.5rem;
}

.branch {
  padding: 0.8rem;
  border-radius: 10px;
  background: var(--color-background-mute);
}

.branch h2 {
  margin-bottom: 0.6rem;
  color: var(--color-heading);
  font-size: 1rem;
  font-weight: 600;
  text-align: center;
}

.empty {
  padding: 0.9rem;
  border: 1.5px dashed var(--color-border-hover);
  border-radius: 10px;
  text-align: center;
}

@media (max-width: 700px) {
  .branches {
    grid-template-columns: 1fr;
  }
}
</style>
