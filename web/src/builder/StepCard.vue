<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{
  id: string
  /** The node's name in a key path: "trigger", "node_2", "condition". */
  name: string
  title: string
  kind: 'trigger' | 'reaction' | 'condition'
  /** The service's name, for a step that has one. */
  service?: string
  connected?: boolean
  /** One line of what was typed, shown while the card is closed. */
  detail?: string
  /** What is left to fix, already in words, shown while the card is closed. */
  issues: string[]
  open: boolean
}>()
const emit = defineEmits<{ toggle: [] }>()
const { t } = useI18n()
const bodyId = computed(() => `${props.id}-body`)
</script>

<template>
  <div class="card" :class="[`card-${kind}`, { 'has-issues': issues.length > 0 }]">
    <h3 class="card-head">
      <button
        type="button"
        class="card-toggle"
        :aria-expanded="open"
        :aria-controls="bodyId"
        :data-step-id="id"
        @click="emit('toggle')"
      >
        <span class="badge">{{ name }}</span>
        <span class="card-title">{{ title }}</span>
        <span v-if="service" class="chip" :class="{ 'chip-off': !connected }">
          {{ service }}<template v-if="!connected"> · {{ t('builder.notConnected') }}</template>
        </span>
        <span class="chevron" aria-hidden="true">{{ open ? '▾' : '▸' }}</span>
      </button>
    </h3>
    <template v-if="!open">
      <p v-if="detail" class="card-detail">{{ detail }}</p>
      <ul v-if="issues.length" class="issues" :aria-label="t('builder.toFix')">
        <li v-for="issue in issues" :key="issue">{{ issue }}</li>
      </ul>
    </template>
    <div v-else :id="bodyId" class="card-body">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.card {
  background: var(--color-background-soft);
  border: 1px solid var(--color-border-hover);
  border-radius: 10px;
}

.card-condition {
  border-style: dashed;
}

.card-head {
  font-size: inherit;
}

.card-toggle {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  width: 100%;
  padding: 0.65rem 0.8rem;
  border: 0;
  background: none;
  color: var(--color-heading);
  font: inherit;
  text-align: left;
  cursor: pointer;
}

.card-title {
  flex: 1;
  font-weight: 600;
}

.badge {
  padding: 0 0.4rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 4px;
  font-family: ui-monospace, monospace;
  font-size: 0.8rem;
}

.chip {
  padding: 0 0.5rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 4px;
  font-size: 0.8rem;
}

.chip-off {
  border-style: dashed;
}

.card-detail {
  padding: 0 0.8rem 0.5rem;
  font-size: 0.9rem;
}

.issues {
  margin: 0;
  padding: 0 0.8rem 0.65rem 1.9rem;
  color: var(--color-heading);
  font-size: 0.9rem;
}

.card-body {
  padding: 0.2rem 0.8rem 0.9rem;
  border-top: 1px solid var(--color-border);
}
</style>
