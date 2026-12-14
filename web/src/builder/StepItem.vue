<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import StepCard from './StepCard.vue'
import StepEditor from './StepEditor.vue'
import { detailOf, issuesOf, type Issue, type StepCatalogue, type Step } from './model'

const props = defineProps<{
  step: Step
  name: string
  kind: 'action' | 'reaction'
  catalogue: StepCatalogue
  connected: (service: string) => boolean
  open: boolean
}>()
const emit = defineEmits<{
  toggle: []
  component: [id: string]
  setting: [param: string, value: string]
  remove: []
}>()
const { t } = useI18n()

const choices = computed(() =>
  props.kind === 'action' ? props.catalogue.actions : props.catalogue.reactions,
)
const def = computed(() => choices.value.find((c) => c.id === props.step.component))
const issues = computed(() => issuesOf(props.step, def.value, props.kind, props.connected))

function say(issue: Issue): string {
  switch (issue.code) {
    case 'choose_action':
      return t('builder.issues.chooseAction')
    case 'choose_reaction':
      return t('builder.issues.chooseReaction')
    case 'required':
      return t('builder.issues.required', { param: issue.label })
    case 'not_connected':
      return t('builder.issues.notConnected', { service: issue.service })
    case 'both_branches_empty':
      return t('builder.issues.bothBranchesEmpty')
  }
}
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
    :issues="issues.map(say)"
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
      @component="emit('component', $event)"
      @setting="(param, value) => emit('setting', param, value)"
      @remove="emit('remove')"
    />
  </StepCard>
</template>
