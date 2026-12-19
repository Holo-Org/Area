<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import StepCard from './StepCard.vue'
import StepEditor from './StepEditor.vue'
import { detailOf, issuesOf, warningsOf, type Source, type Step, type StepCatalogue } from './model'
import { useIssueText } from './useIssueText'

const props = withDefaults(
  defineProps<{
    step: Step
    name: string
    kind: 'action' | 'reaction'
    catalogue: StepCatalogue
    connected: (service: string) => boolean
    open: boolean
    sources?: Source[]
  }>(),
  { sources: () => [] },
)
const emit = defineEmits<{
  toggle: []
  component: [id: string]
  setting: [param: string, value: string, label?: string]
  remove: []
}>()
const { t } = useI18n()
const { issueText, warningText } = useIssueText()

const choices = computed(() =>
  props.kind === 'action' ? props.catalogue.actions : props.catalogue.reactions,
)
const def = computed(() => choices.value.find((c) => c.id === props.step.component))
const issues = computed(() =>
  issuesOf(props.step, def.value, props.kind, props.connected, props.sources),
)
const warnings = computed(() => warningsOf(props.step, def.value, props.sources))

const fieldIssues = computed(() => {
  const found: Record<string, string[]> = {}
  for (const issue of issues.value) {
    if ('param' in issue && issue.code !== 'required') {
      found[issue.param] = [...(found[issue.param] ?? []), issueText(issue)]
    }
  }
  return found
})

const fieldWarnings = computed(() => {
  const found: Record<string, string[]> = {}
  for (const warning of warnings.value) {
    if ('param' in warning) {
      found[warning.param] = [...(found[warning.param] ?? []), warningText(warning)]
    }
  }
  return found
})
</script>

<template>
  <StepCard
    :id="step.id"
    :name="name"
    :kind="kind === 'action' ? 'trigger' : 'reaction'"
    :title="
      def?.label ??
      (kind === 'action' ? t('builder.issues.chooseAction') : t('builder.issues.chooseReaction'))
    "
    :service="def?.serviceName"
    :connected="def ? connected(def.service) : undefined"
    :detail="detailOf(step, def)"
    :issues="issues.map(issueText)"
    :warnings="warnings.map(warningText)"
    :open="open"
    @toggle="emit('toggle')"
  >
    <StepEditor
      :key="step.component"
      :step="step"
      :kind="kind"
      :choices="choices"
      :def="def"
      :removable="kind === 'reaction'"
      :sources="sources"
      :field-issues="fieldIssues"
      :field-warnings="fieldWarnings"
      @component="emit('component', $event)"
      @setting="(param, value, label) => emit('setting', param, value, label)"
      @remove="emit('remove')"
    />
  </StepCard>
</template>
