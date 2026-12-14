<script setup lang="ts">
import { ref, useId } from 'vue'

export interface FormError {
  key: string
  message: string
}

defineProps<{ title: string; errors: FormError[] }>()
const emit = defineEmits<{ pick: [key: string] }>()

const titleId = useId()
const root = ref<HTMLElement>()

defineExpose({ focus: () => root.value?.focus() })
</script>

<template>
  <div
    v-if="errors.length"
    ref="root"
    class="error-summary"
    role="alert"
    tabindex="-1"
    :aria-labelledby="titleId"
  >
    <p :id="titleId" class="error-summary-title">{{ title }}</p>
    <ul>
      <li v-for="error in errors" :key="error.key">
        <button type="button" class="error-link" @click="emit('pick', error.key)">
          {{ error.message }}
        </button>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.error-summary {
  padding: 0.75rem 1rem;
  border: 2px solid var(--color-danger);
  border-radius: 6px;
}

.error-summary-title {
  color: var(--color-heading);
  font-weight: 700;
}

ul {
  margin: 0.4rem 0 0;
  padding-left: 1.2rem;
}

.error-link {
  padding: 0;
  border: none;
  color: var(--color-danger);
  background: none;
  font: inherit;
  font-weight: 600;
  text-align: left;
  text-decoration: underline;
  cursor: pointer;
}
</style>
