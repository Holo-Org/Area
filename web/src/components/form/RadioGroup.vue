<script setup lang="ts">
import { useId } from 'vue'
import type { Option } from '@/components/form/SelectField.vue'

defineProps<{ legend: string; options: Option[] }>()
const model = defineModel<string>({ required: true })

const name = useId()
</script>

<template>
  <fieldset class="radio-group">
    <legend>{{ legend }}</legend>
    <label v-for="option in options" :key="option.value">
      <input v-model="model" type="radio" :name="name" :value="option.value" />
      {{ option.label }}
    </label>
  </fieldset>
</template>

<style scoped>
.radio-group {
  display: flex;
  flex-wrap: wrap;
  gap: 1.5rem;
  padding: 0.75rem 1rem 1rem;
  border: 1px solid var(--color-border);
  border-radius: 6px;
}

.radio-group legend {
  padding: 0 0.25rem;
  color: var(--color-heading);
}

.radio-group label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}
</style>
