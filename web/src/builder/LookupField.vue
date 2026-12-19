<script setup lang="ts">
import { nextTick, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ApiError } from '@/api'
import { useApiErrorText } from '@/api/useApiErrorText'
import type { OptionDef } from './model'

const SEARCH_DELAY_MS = 250

const props = defineProps<{
  id: string
  value: string
  chosen?: string
  required: boolean
  invalid: boolean
  describedBy?: string
  search: (text: string) => Promise<OptionDef[]>
}>()
const emit = defineEmits<{ pick: [option: OptionDef]; clear: []; blur: [] }>()
const { t } = useI18n()
const apiErrorText = useApiErrorText()

const text = ref('')
const found = ref<OptionDef[]>([])
const status = ref('')
const failed = ref('')
const searched = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined
let asked = 0

async function run(query: string) {
  const mine = ++asked
  status.value = t('builder.lookup.searching')
  try {
    const options = await props.search(query)
    if (mine !== asked) return
    found.value = options
    failed.value = ''
    searched.value = true
    status.value = t('builder.lookup.found', { count: options.length }, options.length)
  } catch (error) {
    if (mine !== asked) return
    found.value = []
    failed.value =
      error instanceof ApiError && error.kind === 'graphql'
        ? t('builder.lookup.refused')
        : t('builder.lookup.failed', { reason: apiErrorText(error) })
    status.value = ''
  }
}

function onInput(event: Event) {
  text.value = (event.target as HTMLInputElement).value
  clearTimeout(timer)
  timer = setTimeout(() => void run(text.value.trim()), SEARCH_DELAY_MS)
}

function onFocus() {
  if (!searched.value) void run(text.value.trim())
}

async function pick(option: OptionDef) {
  emit('pick', option)
  found.value = []
  searched.value = false
  text.value = ''
  status.value = t('builder.lookup.chosen', { label: option.label })
  await nextTick()
  document.getElementById(`${props.id}-change`)?.focus()
}

async function change() {
  emit('clear')
  await nextTick()
  document.getElementById(props.id)?.focus()
}

onUnmounted(() => clearTimeout(timer))
</script>

<template>
  <div class="lookup">
    <template v-if="value">
      <p :id="id" class="chosen" tabindex="-1">{{ chosen ?? value }}</p>
      <button :id="`${id}-change`" type="button" class="change" @click="change">
        {{ t('builder.lookup.change') }}
      </button>
    </template>
    <template v-else>
      <input
        :id="id"
        type="search"
        autocomplete="off"
        :value="text"
        :placeholder="t('builder.lookup.placeholder')"
        :required="required"
        :aria-invalid="invalid"
        :aria-describedby="describedBy"
        :aria-controls="`${id}-options`"
        @input="onInput"
        @focus="onFocus"
        @blur="emit('blur')"
      />
      <ul v-if="found.length" :id="`${id}-options`" class="options">
        <li v-for="option in found" :key="option.value">
          <button type="button" @click="pick(option)">{{ option.label }}</button>
        </li>
      </ul>
      <p v-if="failed" class="error">{{ failed }}</p>
    </template>
    <p class="visually-hidden" role="status">{{ status }}</p>
  </div>
</template>

<style scoped>
.lookup {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem 0.75rem;
}

.lookup input {
  flex: 1 1 100%;
}

.chosen {
  color: var(--color-heading);
  font-weight: 600;
}

.options {
  display: flex;
  flex: 1 1 100%;
  flex-direction: column;
  gap: 0.2rem;
  margin: 0;
  padding: 0;
  list-style: none;
}

.options button,
.change {
  padding: 0.2rem 0.6rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 6px;
  background: none;
  color: var(--color-heading);
  font: inherit;
  text-align: left;
  cursor: pointer;
}

.options button:hover,
.options button:focus-visible,
.change:hover,
.change:focus-visible {
  background: var(--color-border);
}

.error {
  flex-basis: 100%;
  color: var(--color-heading);
  font-size: 0.85rem;
  font-weight: 600;
}
</style>
