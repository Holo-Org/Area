<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { nodeNames, type Step } from '@/builder/model'
import { useCatalogue } from '@/builder/useCatalogue'
import SelectField from '@/components/form/SelectField.vue'
import TextField from '@/components/form/TextField.vue'
import { useWorkflows } from '@/workflows'
import type { RunReason, RunStep, TriggerEvent } from '@/workflows/runs'
import { usePolling } from '@/workflows/usePolling'
import { useWorkflow } from '@/workflows/useWorkflow'
import { useApiErrorText } from '@/api/useApiErrorText'
import { useRunText } from '@/workflows/useRunText'

const { t } = useI18n()
const route = useRoute()
const workflows = useWorkflows()
const { catalogue } = useCatalogue()
const { componentLabel, comparisonText, outcomeText, dateText, checkedText } = useRunText()
const apiErrorText = useApiErrorText()

const id = String(route.params.id)
const loaded = useWorkflow(id)
const workflow = loaded.workflow
usePolling(() => void loaded.load())
const trigger = computed(() =>
  catalogue.value.actions.find((def) => def.id === workflow.value?.draft.trigger.component),
)
const keys = computed(() => trigger.value?.keys ?? [])
const runs = computed(() => workflows.runsOf(id))
const lastChecked = computed(() => checkedText(workflows.lastCheckedOf(id)))
const status = ref('')

const SAMPLES: TriggerEvent = {
  requested_reviewer: 'ada',
  pr_title: 'Fix the login form',
}

function sampleEvent(): TriggerEvent {
  const repository = workflow.value?.draft.trigger.settings.repository || 'owner/repository'
  const samples: TriggerEvent = { ...SAMPLES, pr_url: `https://github.com/${repository}/pull/42` }
  return Object.fromEntries(keys.value.map((key) => [key.id, samples[key.id] ?? '']))
}

const event = ref<TriggerEvent>(sampleEvent())
watch(trigger, () => (event.value = sampleEvent()))
const failAt = ref('')

const failOptions = computed(() => {
  const draft = workflow.value?.draft
  if (!draft) return []
  const names = nodeNames(draft)
  const c = draft.condition
  const steps: Step[] = [...draft.reactions, ...(c ? [...c.then, ...c.else] : [])]
  return steps.map((step) => ({
    value: step.id,
    label: `${names.get(step.id)} · ${componentLabel(step.component)}`,
  }))
})
const failChoices = computed(() => [
  { value: '', label: t('workflows.history.failNone') },
  ...failOptions.value,
])

function simulate() {
  const sent = Object.fromEntries(
    keys.value
      .filter((key) => key.presence === 'always' || event.value[key.id]?.trim())
      .map((key) => [key.id, event.value[key.id] ?? '']),
  )
  const options = failAt.value ? { failAt: failAt.value } : {}
  const run = workflows.simulate(id, sent, catalogue.value, options)
  if (run) status.value = t('workflows.history.simulated', { outcome: outcomeText(run) })
}

function check() {
  if (workflows.check(id)) status.value = t('workflows.checks.nothingNew')
}

function reasonText(reason: RunReason) {
  return reason.kind === 'missing'
    ? t('workflows.history.reasons.missing', { node: reason.node, value: reason.reference })
    : t('workflows.history.reasons.failed', {
        node: reason.node,
        service: componentLabel(reason.component),
      })
}

function keyLabel(component: string, key: string) {
  return trigger.value?.id === component
    ? (trigger.value.keys.find((k) => k.id === key)?.label ?? key)
    : key
}

function paramLabel(component: string, param: string) {
  const def = catalogue.value.reactions.find((d) => d.id === component)
  return def?.params.find((p) => p.id === param)?.label ?? param
}

type ReactionStep = Extract<RunStep, { kind: 'reaction' }>

const MARKS: Record<ReactionStep['status'], string> = {
  done: '✓',
  skipped: '–',
  stopped: '■',
  failed: '✗',
  notReached: '·',
}

function laneText(step: ReactionStep) {
  if (step.lane === 'then') return `${t('builder.ifTrue')} · `
  if (step.lane === 'else') return `${t('builder.otherwise')} · `
  return ''
}
</script>

<template>
  <section v-if="workflow" class="page">
    <h1>{{ t('workflows.history.title', { name: workflow.name }) }}</h1>
    <p class="note">{{ t('workflows.history.note') }}</p>

    <form class="simulate" @submit.prevent="simulate">
      <fieldset>
        <legend>{{ t('workflows.history.simulate') }}</legend>
        <div class="event">
          <TextField
            v-for="key in keys"
            :id="`event-${key.id}`"
            :key="key.id"
            v-model="event[key.id]"
            :label="key.label"
            :hint="key.presence === 'maybe' ? t('workflows.history.maybeHint') : undefined"
          />
        </div>
        <SelectField
          v-if="failOptions.length"
          id="fail-at"
          v-model="failAt"
          :label="t('workflows.history.failAt')"
          :options="failChoices"
        />
        <p v-if="!workflow.enabled" id="run-disabled" class="disabled">
          {{ t('workflows.history.disabled') }}
        </p>
        <button
          type="submit"
          class="button button-primary"
          :disabled="!workflow.enabled"
          :aria-describedby="workflow.enabled ? undefined : 'run-disabled'"
        >
          {{ t('workflows.history.run') }}
        </button>
      </fieldset>
    </form>

    <p class="visually-hidden" role="status">{{ status }}</p>

    <h2>{{ t('workflows.history.runs') }}</h2>
    <div class="checked">
      <p>{{ lastChecked }}</p>
      <button
        type="button"
        class="button button-secondary"
        :disabled="!workflow.enabled"
        @click="check"
      >
        {{ t('workflows.checks.now') }}
      </button>
    </div>
    <ol v-if="runs.length" class="runs">
      <li v-for="run in runs" :key="run.id">
        <article class="run" :class="run.outcome">
          <header class="run-head">
            <h3>{{ outcomeText(run) }}</h3>
            <time :datetime="run.at">{{ dateText(run.at, 'medium') }}</time>
          </header>
          <p v-if="run.reason" class="reason">{{ reasonText(run.reason) }}</p>
          <ol class="steps">
            <li v-for="(step, index) in run.steps" :key="index" class="step">
              <template v-if="step.kind === 'trigger'">
                <span class="mark" aria-hidden="true">●</span>
                <div>
                  <strong>trigger · {{ componentLabel(step.component) }}</strong>
                  <dl>
                    <template v-for="(value, key) in step.event" :key="key">
                      <dt>{{ keyLabel(step.component, String(key)) }}</dt>
                      <dd>{{ value }}</dd>
                    </template>
                  </dl>
                </div>
              </template>
              <template v-else-if="step.kind === 'condition'">
                <span class="mark" aria-hidden="true">{{ step.holds ? '✓' : '✗' }}</span>
                <div>
                  <strong>
                    {{ t('builder.condition') }} ·
                    {{ t(`workflows.history.connectives.${step.connective}`) }}
                  </strong>
                  <p v-if="step.results.length === 0">
                    {{ t('workflows.history.conditionNotReached') }}
                  </p>
                  <ul v-else class="results">
                    <li v-for="(result, position) in step.results" :key="position">
                      {{ comparisonText(result.comparison) }}:
                      {{
                        result.holds ? t('workflows.history.holds') : t('workflows.history.fails')
                      }}
                      ({{
                        result.actual === null
                          ? t('workflows.history.wasMissing')
                          : t('workflows.history.was', { actual: result.actual })
                      }})
                    </li>
                  </ul>
                </div>
              </template>
              <template v-else>
                <span class="mark" aria-hidden="true">{{ MARKS[step.status] }}</span>
                <div>
                  <strong>
                    {{ laneText(step) }}{{ step.node }} · {{ componentLabel(step.component) }}
                  </strong>
                  <p :class="{ reason: step.status === 'stopped' || step.status === 'failed' }">
                    {{ t(`workflows.history.statuses.${step.status}`, { value: step.missing }) }}
                  </p>
                  <dl v-if="Object.keys(step.settings).length">
                    <template v-for="(value, param) in step.settings" :key="param">
                      <dt>{{ paramLabel(step.component, String(param)) }}</dt>
                      <dd>{{ value }}</dd>
                    </template>
                  </dl>
                </div>
              </template>
            </li>
          </ol>
        </article>
      </li>
    </ol>
    <p v-else class="empty">{{ t('workflows.history.empty') }} {{ lastChecked }}</p>

    <RouterLink :to="{ name: 'home' }">{{ t('workflows.back') }}</RouterLink>
  </section>
  <section v-else-if="loaded.state.value === 'missing'">
    <h1>{{ t('workflows.missing') }}</h1>
    <RouterLink :to="{ name: 'home' }">{{ t('workflows.back') }}</RouterLink>
  </section>
  <section v-else-if="loaded.state.value === 'failed'">
    <h1>{{ t('workflows.history.runs') }}</h1>
    <p role="alert">
      {{ t('workflows.loadFailed', { reason: apiErrorText(loaded.error.value) }) }}
    </p>
    <button type="button" class="button button-secondary" @click="loaded.load">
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

fieldset {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  padding: 0.75rem 1rem 1rem;
  border: 1px solid var(--color-border);
  border-radius: 8px;
}

legend {
  padding: 0 0.25rem;
  color: var(--color-heading);
  font-weight: 700;
}

.event {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
  gap: 0.75rem;
}

.disabled,
.reason {
  font-weight: 600;
}

fieldset .button {
  align-self: flex-start;
}

h2 {
  color: var(--color-heading);
}

.checked {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
}

.runs,
.steps {
  display: flex;
  flex-direction: column;
  padding: 0;
  list-style: none;
}

.runs {
  gap: 0.75rem;
}

.steps {
  gap: 0.6rem;
}

.run {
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

.run-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.5rem;
  margin-bottom: 0.5rem;
}

.run-head h3 {
  color: var(--color-heading);
  font-weight: 700;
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

.results {
  padding-left: 1.2rem;
  font-size: 0.9rem;
  overflow-wrap: anywhere;
}

dl {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 0.1rem 0.75rem;
  font-size: 0.9rem;
}

dd {
  overflow-wrap: anywhere;
}

.empty {
  padding: 1rem;
  border: 1px dashed var(--color-border-hover);
  border-radius: 6px;
  text-align: center;
}
</style>
