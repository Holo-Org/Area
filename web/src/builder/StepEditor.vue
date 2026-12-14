<script setup lang="ts">
import { useForm } from '@tanstack/vue-form'
import { useI18n } from 'vue-i18n'
import { isMissing, type ComponentDef, type Step } from './model'

const props = defineProps<{
  step: Step
  kind: 'action' | 'reaction'
  /** The components the step can be, for the select. */
  choices: ComponentDef[]
  /** The chosen component's definition: its parameters make the fields. */
  def?: ComponentDef
  /** The trigger stays: a workflow always has one. */
  removable: boolean
}>()
const emit = defineEmits<{
  component: [id: string]
  setting: [param: string, value: string]
  remove: []
}>()
const { t } = useI18n()

// One form per card. The draft stays the single source of truth: each edit is
// reported to it as it happens, so that the closed card is always up to date.
// The card is keyed by its component, so that choosing another one starts a new
// form with the new parameters.
const form = useForm({ defaultValues: { ...props.step.settings } as Record<string, string> })

function required(label: string, param: NonNullable<typeof props.def>['params'][number]) {
  return ({ value }: { value: string | undefined }) =>
    isMissing(param, value) ? t('builder.issues.required', { param: label }) : undefined
}
</script>

<template>
  <div class="editor">
    <div class="field">
      <label :for="`${step.id}-component`">
        {{ kind === 'action' ? t('builder.action') : t('builder.reaction') }}
      </label>
      <select
        :id="`${step.id}-component`"
        :value="step.component"
        @change="emit('component', ($event.target as HTMLSelectElement).value)"
      >
        <option value="">{{ t('builder.choose') }}</option>
        <option v-for="c in choices" :key="c.id" :value="c.id">{{ c.label }}</option>
      </select>
    </div>

    <template v-if="def">
      <form.Field
        v-for="param in def.params"
        :key="`${def.id}-${param.id}`"
        :name="param.id"
        :validators="{
          onChange: required(param.label, param),
          onBlur: required(param.label, param),
        }"
      >
        <template #default="{ field }">
          <div class="field">
            <label :for="`${step.id}-${param.id}`">
              {{ param.label }}
              <span class="hint">{{
                param.required ? t('builder.required') : t('builder.optional')
              }}</span>
            </label>
            <component
              :is="param.long ? 'textarea' : 'input'"
              :id="`${step.id}-${param.id}`"
              :value="field.state.value ?? ''"
              :required="param.required"
              :aria-invalid="field.state.meta.errors.length > 0"
              :aria-describedby="
                field.state.meta.errors.length ? `${step.id}-${param.id}-error` : undefined
              "
              @input="
                (e: Event) => {
                  const value = (e.target as HTMLInputElement).value
                  field.handleChange(value)
                  emit('setting', param.id, value)
                }
              "
              @blur="field.handleBlur"
            />
            <p
              v-if="field.state.meta.errors.length"
              :id="`${step.id}-${param.id}-error`"
              class="error"
            >
              {{ field.state.meta.errors[0] }}
            </p>
          </div>
        </template>
      </form.Field>
    </template>

    <button v-if="removable" type="button" class="remove" @click="emit('remove')">
      {{ t('builder.remove') }}
    </button>
  </div>
</template>

<style scoped>
.editor {
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
  padding-top: 0.6rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}

.hint {
  margin-left: 0.4rem;
  font-size: 0.8rem;
}

input,
select,
textarea {
  padding: 0.4rem 0.5rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 6px;
  background: var(--color-background);
  color: var(--color-heading);
  font: inherit;
}

textarea {
  min-height: 4.5rem;
  resize: vertical;
}

.error {
  color: var(--color-heading);
  font-size: 0.85rem;
  font-weight: 600;
}

.remove {
  align-self: flex-start;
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
</style>
