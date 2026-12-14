<script setup lang="ts">
import { computed, ref, useId } from 'vue'

defineOptions({ inheritAttrs: false })

const props = withDefaults(
  defineProps<{
    label: string
    id?: string
    multiline?: boolean
    optionalLabel?: string
    hint?: string
    error?: string
    warning?: string
    describedBy?: string
  }>(),
  {
    id: undefined,
    multiline: false,
    optionalLabel: undefined,
    hint: undefined,
    error: undefined,
    warning: undefined,
    describedBy: undefined,
  },
)
const model = defineModel<string>({ default: '' })

const generatedId = useId()
const fieldId = computed(() => props.id ?? generatedId)
const hintId = computed(() => `${fieldId.value}-hint`)
const errorId = computed(() => `${fieldId.value}-error`)
const warningId = computed(() => `${fieldId.value}-warning`)
const describedBy = computed(
  () =>
    [
      props.describedBy,
      props.hint && hintId.value,
      props.error && errorId.value,
      props.warning && warningId.value,
    ]
      .filter(Boolean)
      .join(' ') || undefined,
)
const input = ref<HTMLInputElement | HTMLTextAreaElement>()

defineExpose({ input })
</script>

<template>
  <div class="field">
    <label :for="fieldId">
      {{ label }}
      <span v-if="optionalLabel" class="optional">{{ optionalLabel }}</span>
    </label>
    <p v-if="hint" :id="hintId" class="field-hint">{{ hint }}</p>
    <textarea
      v-if="multiline"
      :id="fieldId"
      ref="input"
      rows="3"
      v-bind="$attrs"
      :aria-invalid="error ? 'true' : undefined"
      :aria-describedby="describedBy"
      :value="model"
      @input="model = ($event.target as HTMLTextAreaElement).value"
    ></textarea>
    <input
      v-else
      :id="fieldId"
      ref="input"
      type="text"
      v-bind="$attrs"
      :aria-invalid="error ? 'true' : undefined"
      :aria-describedby="describedBy"
      :value="model"
      @input="model = ($event.target as HTMLInputElement).value"
    />
    <p v-if="error" :id="errorId" class="field-error">{{ error }}</p>
    <div aria-live="polite">
      <p v-if="warning" :id="warningId" class="field-warning">{{ warning }}</p>
    </div>
    <slot />
  </div>
</template>

<style scoped>
.optional {
  margin-left: 0.3rem;
  font-size: 0.85rem;
  opacity: 0.7;
}
</style>
