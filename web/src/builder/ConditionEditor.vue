<script setup lang="ts">
import { computed, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatKeyPath, parseText } from './keyPath'
import {
  CONNECTIVES,
  MAX_COMPARISONS,
  comparisonCheck,
  type Comparison,
  type Condition,
  type Issue,
  type KeyDef,
  type Source,
  type StepCatalogue,
  type Warning,
} from './model'
import type { Builder } from './useBuilder'
import { useIssueText } from './useIssueText'

const props = defineProps<{
  builder: Builder
  condition: Condition
  catalogue: StepCatalogue
  sources: Source[]
}>()
const { t } = useI18n()
const { issueTextInPlace, warningTextInPlace } = useIssueText()

const id = computed(() => props.condition.id)

function sourceName(source: Source) {
  const name = source.node === 'trigger' ? t('builder.triggerSource') : source.node
  return source.title ? `${name} · ${source.title}` : name
}

const keyOptions = computed(() =>
  props.sources.flatMap((source) =>
    source.keys.map((key) => ({
      value: formatKeyPath(source.node, key.id),
      label: `${sourceName(source)} · ${key.label}${
        key.presence === 'maybe' ? ` ${t('builder.mayBeMissing')}` : ''
      }`,
      key,
    })),
  ),
)

function keyOf(comparison: Comparison): KeyDef | undefined {
  const parsed = parseText(comparison.keyPath)
  if (!parsed.ok || !parsed.alone) return undefined
  const ref = parsed.references[0]!
  return props.sources.find((s) => s.node === ref.node)?.keys.find((k) => k.id === ref.key)
}

function comparisonsFor(comparison: Comparison) {
  const key = keyOf(comparison)
  return props.catalogue.comparisons.filter(
    (def) => def.rightSide !== 'unsupported' && (!key || def.kinds.includes(key.kind)),
  )
}

function rightSide(comparison: Comparison) {
  return props.catalogue.comparisons.find((def) => def.id === comparison.comparison)?.rightSide
}

const checked = computed(() =>
  comparisonCheck(props.condition, props.sources, props.catalogue.comparisons),
)

type Control = 'ref' | 'operator' | 'value'
const CONTROL: Partial<Record<Issue['code'] | Warning['code'], Control>> = {
  left_side: 'ref',
  not_upstream: 'ref',
  unknown_key: 'ref',
  unknown_comparison: 'operator',
  comparison_kind: 'operator',
  maybe_negative: 'operator',
  empty_value: 'value',
}

function messages(index: number, control: Control) {
  const issues = checked.value.issues
    .filter((i) => 'comparison' in i && i.comparison === index && CONTROL[i.code] === control)
    .map((i) => ({ kind: 'error', text: issueTextInPlace(i) }))
  const warnings = checked.value.warnings
    .filter((w) => 'comparison' in w && w.comparison === index && CONTROL[w.code] === control)
    .map((w) => ({ kind: 'warning', text: warningTextInPlace(w) }))
  return [...issues, ...warnings].map((message, i) => ({
    ...message,
    id: `${id.value}-${index}-${control}-message-${i}`,
  }))
}

function describedBy(index: number, control: Control) {
  return (
    messages(index, control)
      .map((message) => message.id)
      .join(' ') || undefined
  )
}

function invalid(index: number, control: Control) {
  return messages(index, control).some((message) => message.kind === 'error') || undefined
}

function setKey(index: number, keyPath: string) {
  const comparison = props.condition.comparisons[index]!
  const next = { ...comparison, keyPath }
  const fits = comparisonsFor(next).some((def) => def.id === comparison.comparison)
  props.builder.setComparison(index, {
    keyPath,
    ...(fits ? {} : { comparison: comparisonsFor(next)[0]?.id ?? '' }),
  })
}

async function add() {
  const keyPath = keyOptions.value[0]?.value ?? ''
  const comparison = { keyPath, comparison: '', value: '' }
  comparison.comparison = comparisonsFor(comparison)[0]?.id ?? ''
  props.builder.addComparison(comparison)
  await nextTick()
  document.getElementById(`${id.value}-${props.condition.comparisons.length - 1}-ref`)?.focus()
}

async function remove(index: number) {
  props.builder.removeComparison(index)
  await nextTick()
  const next = Math.min(index, props.condition.comparisons.length - 1)
  document.getElementById(`${id.value}-${next}-ref`)?.focus()
}
</script>

<template>
  <div class="condition-editor">
    <fieldset class="connective">
      <legend>{{ t('builder.connective') }}</legend>
      <label v-for="connective in CONNECTIVES" :key="connective">
        <input
          type="radio"
          :name="`${id}-connective`"
          :value="connective"
          :checked="condition.connective === connective"
          @change="builder.setConnective(connective)"
        />
        {{ t(`builder.connectives.${connective}`) }}
      </label>
    </fieldset>

    <ol class="comparisons">
      <li v-for="(comparison, index) in condition.comparisons" :key="index">
        <fieldset class="comparison">
          <legend>{{ t('builder.comparison', { position: index + 1 }) }}</legend>
          <div class="field">
            <label :for="`${id}-${index}-ref`">{{ t('builder.comparedValue') }}</label>
            <select
              :id="`${id}-${index}-ref`"
              :value="comparison.keyPath"
              :aria-invalid="invalid(index, 'ref')"
              :aria-describedby="describedBy(index, 'ref')"
              @change="setKey(index, ($event.target as HTMLSelectElement).value)"
            >
              <option
                v-if="!keyOptions.some((option) => option.value === comparison.keyPath)"
                :value="comparison.keyPath"
              >
                {{ comparison.keyPath || t('builder.choose') }}
              </option>
              <option v-for="option in keyOptions" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
            <p
              v-for="message in messages(index, 'ref')"
              :id="message.id"
              :key="message.id"
              :class="message.kind"
            >
              {{ message.text }}
            </p>
          </div>
          <div class="field">
            <label :for="`${id}-${index}-operator`">{{ t('builder.comparisonOperator') }}</label>
            <select
              :id="`${id}-${index}-operator`"
              :value="comparison.comparison"
              :aria-invalid="invalid(index, 'operator')"
              :aria-describedby="describedBy(index, 'operator')"
              @change="
                builder.setComparison(index, {
                  comparison: ($event.target as HTMLSelectElement).value,
                })
              "
            >
              <option v-for="def in comparisonsFor(comparison)" :key="def.id" :value="def.id">
                {{ def.label }}
              </option>
            </select>
            <p
              v-for="message in messages(index, 'operator')"
              :id="message.id"
              :key="message.id"
              :class="message.kind"
            >
              {{ message.text }}
            </p>
          </div>
          <div v-if="rightSide(comparison) === 'same_kind'" class="field">
            <label :for="`${id}-${index}-value`">{{ t('builder.comparedWith') }}</label>
            <input
              :id="`${id}-${index}-value`"
              :value="comparison.value"
              :aria-invalid="invalid(index, 'value')"
              :aria-describedby="describedBy(index, 'value')"
              @input="
                builder.setComparison(index, { value: ($event.target as HTMLInputElement).value })
              "
            />
            <p
              v-for="message in messages(index, 'value')"
              :id="message.id"
              :key="message.id"
              :class="message.kind"
            >
              {{ message.text }}
            </p>
          </div>
          <button
            v-if="condition.comparisons.length > 1"
            type="button"
            class="small"
            @click="remove(index)"
          >
            {{ t('builder.removeComparison', { position: index + 1 }) }}
          </button>
        </fieldset>
      </li>
    </ol>
    <button
      v-if="condition.comparisons.length < MAX_COMPARISONS"
      type="button"
      class="small"
      @click="add"
    >
      <span aria-hidden="true">+</span> {{ t('builder.addComparison') }}
    </button>
    <p v-else class="note">{{ t('builder.comparisonsFull', { max: MAX_COMPARISONS }) }}</p>
  </div>
</template>

<style scoped>
.condition-editor {
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
  padding-top: 0.6rem;
}

fieldset {
  padding: 0.5rem 0.7rem 0.7rem;
  border: 1px solid var(--color-border);
  border-radius: 8px;
}

legend {
  padding: 0 0.3rem;
  color: var(--color-heading);
  font-weight: 600;
}

.connective label {
  display: inline-flex;
  gap: 0.35rem;
  margin-right: 1rem;
}

.comparisons {
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
  margin: 0;
  padding: 0;
  list-style: none;
}

.comparison {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}

input,
select {
  padding: 0.4rem 0.5rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 6px;
  background: var(--color-background);
  color: var(--color-heading);
  font: inherit;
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

.small {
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

.small:hover,
.small:focus-visible {
  background: var(--color-border);
}
</style>
