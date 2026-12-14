<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'

defineProps<{
  /** Says where the step goes, for a reader who cannot see the list's layout. */
  label: string
  /** A condition can only close the main list, and only once. */
  allowCondition: boolean
}>()
const emit = defineEmits<{ add: [kind: 'reaction' | 'condition'] }>()
const { t } = useI18n()
const choosing = ref(false)
const toggle = ref<HTMLButtonElement>()

function close() {
  choosing.value = false
  toggle.value?.focus()
}

function pick(kind: 'reaction' | 'condition') {
  choosing.value = false
  emit('add', kind)
}
</script>

<template>
  <div class="add">
    <button
      ref="toggle"
      type="button"
      class="add-button"
      :aria-label="label"
      :aria-expanded="allowCondition ? choosing : undefined"
      @click="allowCondition ? (choosing = !choosing) : pick('reaction')"
      @keydown.esc="close"
    >
      <span aria-hidden="true">+</span> {{ t('builder.add') }}
    </button>
    <ul v-if="choosing" class="add-choices">
      <li>
        <button type="button" @click="pick('reaction')" @keydown.esc="close">
          {{ t('builder.addReaction') }}
        </button>
      </li>
      <li>
        <button type="button" @click="pick('condition')" @keydown.esc="close">
          {{ t('builder.addCondition') }}
        </button>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.add {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 0.35rem 0;
}

.add::before {
  width: 2px;
  height: 0.9rem;
  margin-bottom: 0.2rem;
  background: var(--color-border-hover);
  content: '';
}

.add-button,
.add-choices button {
  padding: 0.15rem 0.8rem;
  border: 1px dashed var(--color-border-hover);
  border-radius: 999px;
  background: none;
  color: var(--color-heading);
  font: inherit;
  font-size: 0.9rem;
  cursor: pointer;
}

.add-button:hover,
.add-button:focus-visible,
.add-choices button:hover,
.add-choices button:focus-visible {
  background: var(--color-border);
}

.add-choices {
  display: flex;
  gap: 0.5rem;
  margin: 0.4rem 0 0;
  padding: 0;
  list-style: none;
}
</style>
