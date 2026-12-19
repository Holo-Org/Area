<script setup lang="ts">
import { useForm } from '@tanstack/vue-form'
import { inject, nextTick, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import LookupField from './LookupField.vue'
import { formatKeyPath } from './keyPath'
import { LOOKUP_KEY, noLookup } from './lookup'
import {
  isMissing,
  type ComponentDef,
  type KeyDef,
  type ParamDef,
  type Source,
  type Step,
} from './model'

const props = defineProps<{
  step: Step
  kind: 'action' | 'reaction'
  choices: ComponentDef[]
  def?: ComponentDef
  removable: boolean
  sources: Source[]
  fieldIssues: Record<string, string[]>
  fieldWarnings: Record<string, string[]>
}>()
const emit = defineEmits<{
  component: [id: string]
  setting: [param: string, value: string, label?: string]
  remove: []
}>()
const { t } = useI18n()
const lookup = inject(LOOKUP_KEY, noLookup)

type Control = 'text' | 'textarea' | 'number' | 'date' | 'datetime' | 'checkbox' | 'select'
type FieldType = Control | 'lookup' | 'unsupported'

function fieldType(param: ParamDef): FieldType {
  switch (param.kind) {
    case 'long_text':
      return 'textarea'
    case 'choice':
      return param.lookedUp ? 'lookup' : 'select'
    case 'boolean':
      return param.acceptsKeyPaths ? 'text' : 'checkbox'
    case 'number':
    case 'date':
    case 'datetime':
      return param.acceptsKeyPaths ? 'text' : param.kind
    case 'text':
    case 'url':
      return 'text'
    default:
      return 'unsupported'
  }
}

const INPUT_TYPES: Partial<Record<FieldType, string>> = {
  number: 'number',
  date: 'date',
  datetime: 'datetime-local',
}

function update(param: ParamDef, value: string, handleChange: (value: string) => void) {
  handleChange(value)
  emit('setting', param.id, value)
}

const form = useForm({ defaultValues: { ...props.step.settings } as Record<string, string> })

// The builder renames the key paths in a step's settings when another step is added or
// removed, so the form follows the settings it is given.
watch(
  () => ({ ...props.step.settings }),
  (settings) => {
    for (const [param, value] of Object.entries(settings)) {
      if (form.getFieldValue(param) !== value) form.setFieldValue(param, value)
    }
  },
)

function fieldId(param: ParamDef) {
  return `${props.step.id}-${param.id}`
}

function messageIds(param: ParamDef, errors: unknown[]) {
  const id = fieldId(param)
  return [
    ...(errors.length ? [`${id}-error`] : []),
    ...(props.fieldIssues[param.id] ?? []).map((_, i) => `${id}-issue-${i}`),
    ...(props.fieldWarnings[param.id] ?? []).map((_, i) => `${id}-warning-${i}`),
  ]
}

function takesValues(param: ParamDef) {
  return (
    param.acceptsKeyPaths &&
    !param.destination &&
    props.sources.some((source) => source.keys.length > 0)
  )
}

function sourceName(source: Source) {
  const name = source.node === 'trigger' ? t('builder.triggerSource') : source.node
  return source.title ? `${name} · ${source.title}` : name
}

async function insert(
  param: ParamDef,
  source: Source,
  key: KeyDef,
  handleChange: (value: string) => void,
) {
  const element = document.getElementById(fieldId(param)) as HTMLInputElement | null
  const value = element?.value ?? props.step.settings[param.id] ?? ''
  const from = element?.selectionStart ?? value.length
  const to = element?.selectionEnd ?? value.length
  const text = formatKeyPath(source.node, key.id)
  const next = value.slice(0, from) + text + value.slice(to)
  handleChange(next)
  emit('setting', param.id, next)
  await nextTick()
  element?.focus()
  element?.setSelectionRange(from + text.length, from + text.length)
}

function required(label: string, param: NonNullable<typeof props.def>['params'][number]) {
  return ({ value }: { value: string | undefined }) =>
    isMissing(param, value) ? t('builder.issues.required', { param: label }) : undefined
}
</script>

<template>
  <div class="editor">
    <p v-if="choices.length === 0" :id="`${step.id}-component`" class="none" tabindex="-1">
      {{ kind === 'action' ? t('builder.noAction') : t('builder.noReaction') }}
    </p>
    <div v-else class="field">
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
            <p
              v-if="fieldType(param) === 'unsupported'"
              :id="`${step.id}-${param.id}`"
              class="unsupported"
            >
              {{ t('builder.unsupported') }}
            </p>
            <LookupField
              v-else-if="fieldType(param) === 'lookup'"
              :id="`${step.id}-${param.id}`"
              :value="field.state.value ?? ''"
              :chosen="step.labels?.[param.id]"
              :required="param.required"
              :invalid="
                field.state.meta.errors.length > 0 || (fieldIssues[param.id] ?? []).length > 0
              "
              :described-by="messageIds(param, field.state.meta.errors).join(' ') || undefined"
              :search="(text: string) => lookup(def!.id, param.id, text)"
              @pick="
                (option) => {
                  field.handleChange(option.value)
                  emit('setting', param.id, option.value, option.label)
                }
              "
              @clear="update(param, '', field.handleChange)"
              @blur="field.handleBlur"
            />
            <select
              v-else-if="fieldType(param) === 'select'"
              :id="`${step.id}-${param.id}`"
              :value="field.state.value ?? ''"
              :required="param.required"
              :aria-invalid="
                field.state.meta.errors.length > 0 || (fieldIssues[param.id] ?? []).length > 0
              "
              :aria-describedby="messageIds(param, field.state.meta.errors).join(' ') || undefined"
              @change="
                update(param, ($event.target as HTMLSelectElement).value, field.handleChange)
              "
              @blur="field.handleBlur"
            >
              <option value="">{{ t('builder.choose') }}</option>
              <option
                v-for="option in param.options ?? []"
                :key="option.value"
                :value="option.value"
              >
                {{ option.label }}
              </option>
            </select>
            <input
              v-else-if="fieldType(param) === 'checkbox'"
              :id="`${step.id}-${param.id}`"
              type="checkbox"
              class="checkbox"
              :checked="field.state.value === 'true'"
              :aria-describedby="messageIds(param, field.state.meta.errors).join(' ') || undefined"
              @change="
                update(
                  param,
                  ($event.target as HTMLInputElement).checked ? 'true' : 'false',
                  field.handleChange,
                )
              "
              @blur="field.handleBlur"
            />
            <component
              :is="fieldType(param) === 'textarea' ? 'textarea' : 'input'"
              v-else
              :id="`${step.id}-${param.id}`"
              :type="INPUT_TYPES[fieldType(param)]"
              :inputmode="param.kind === 'url' && !param.acceptsKeyPaths ? 'url' : undefined"
              :value="field.state.value ?? ''"
              :required="param.required"
              :aria-invalid="
                field.state.meta.errors.length > 0 || (fieldIssues[param.id] ?? []).length > 0
              "
              :aria-describedby="messageIds(param, field.state.meta.errors).join(' ') || undefined"
              @input="
                (e: Event) =>
                  update(param, (e.target as HTMLInputElement).value, field.handleChange)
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
            <p
              v-for="(text, i) in fieldIssues[param.id] ?? []"
              :id="`${step.id}-${param.id}-issue-${i}`"
              :key="`issue-${i}`"
              class="error"
            >
              {{ text }}
            </p>
            <p
              v-for="(text, i) in fieldWarnings[param.id] ?? []"
              :id="`${step.id}-${param.id}-warning-${i}`"
              :key="`warning-${i}`"
              class="warning"
            >
              {{ text }}
            </p>
            <div
              v-if="takesValues(param)"
              class="insert"
              role="group"
              :aria-label="t('builder.insert')"
            >
              <p class="insert-title" aria-hidden="true">{{ t('builder.insert') }}</p>
              <div
                v-for="source in sources.filter((candidate) => candidate.keys.length)"
                :key="source.node"
                class="insert-source"
              >
                <span class="insert-name">{{ sourceName(source) }}</span>
                <button
                  v-for="key in source.keys"
                  :key="key.id"
                  type="button"
                  :aria-label="
                    t('builder.insertInto', {
                      key: key.label,
                      source: sourceName(source),
                      param: param.label,
                    })
                  "
                  @click="insert(param, source, key, field.handleChange)"
                >
                  {{ key.label
                  }}<span v-if="key.presence === 'maybe'" class="maybe" aria-hidden="true">?</span>
                </button>
              </div>
            </div>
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

.checkbox {
  align-self: flex-start;
  width: 1.1rem;
  height: 1.1rem;
}

.none {
  font-weight: 600;
}

.unsupported {
  font-size: 0.9rem;
  font-style: italic;
}

.error {
  color: var(--color-heading);
  font-size: 0.85rem;
  font-weight: 600;
}

.warning {
  padding: 0.3rem 0.5rem;
  border-left: 3px solid var(--color-border-hover);
  font-size: 0.85rem;
}

.insert {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  font-size: 0.85rem;
}

.insert-source {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.3rem;
}

.insert-name {
  margin-right: 0.2rem;
}

.insert button {
  padding: 0.05rem 0.5rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 999px;
  background: none;
  color: var(--color-heading);
  font: inherit;
  cursor: pointer;
}

.insert button:hover,
.insert button:focus-visible {
  background: var(--color-border);
}

.maybe {
  margin-left: 0.15rem;
  font-weight: 700;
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
