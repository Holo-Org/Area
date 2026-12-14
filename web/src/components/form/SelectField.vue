<script setup lang="ts">
import { computed, useId } from 'vue'

defineOptions({ inheritAttrs: false })

export interface Option {
  value: string
  label: string
}

const props = withDefaults(
  defineProps<{ label: string; options: Option[]; id?: string; error?: string }>(),
  { id: undefined, error: undefined },
)
const model = defineModel<string>({ required: true })

const generatedId = useId()
const fieldId = computed(() => props.id ?? generatedId)
const errorId = computed(() => `${fieldId.value}-error`)
</script>

<template>
  <div class="field">
    <label :for="fieldId">{{ label }}</label>
    <select
      :id="fieldId"
      v-model="model"
      v-bind="$attrs"
      :aria-invalid="error ? 'true' : undefined"
      :aria-describedby="error ? errorId : undefined"
    >
      <option v-for="option in options" :key="option.value" :value="option.value">
        {{ option.label }}
      </option>
    </select>
    <p v-if="error" :id="errorId" class="field-error">{{ error }}</p>
  </div>
</template>
