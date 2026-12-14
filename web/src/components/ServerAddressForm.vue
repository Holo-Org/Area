<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  parseServerAddress,
  sendsCleartextOutside,
  useServerAddress,
  type ServerAddressProblem,
} from '@/server'

const { t } = useI18n()
const server = useServerAddress()

const id = useId()
const draft = ref(server.address.value ?? '')
const submitted = ref(false)
const justSaved = ref<string | null>(null)

const parsed = computed(() => parseServerAddress(draft.value))
const problem = computed(() => (submitted.value && !parsed.value.ok ? parsed.value.problem : null))
const cleartext = computed(() => parsed.value.ok && sendsCleartextOutside(parsed.value.address))

const problemLabels: Record<ServerAddressProblem, `server.problems.${ServerAddressProblem}`> = {
  empty: 'server.problems.empty',
  scheme: 'server.problems.scheme',
  invalid: 'server.problems.invalid',
}

watch(draft, () => {
  submitted.value = false
})

function save() {
  submitted.value = true
  if (!parsed.value.ok) return
  server.save(parsed.value.address)
  draft.value = parsed.value.address
  justSaved.value = parsed.value.address
}
</script>

<template>
  <section class="server" :aria-labelledby="`${id}-title`">
    <h2 :id="`${id}-title`">{{ t('server.title') }}</h2>
    <p>{{ t('server.intro') }}</p>
    <form novalidate @submit.prevent="save">
      <label :for="`${id}-address`">{{ t('server.address') }}</label>
      <input
        :id="`${id}-address`"
        v-model="draft"
        type="url"
        inputmode="url"
        autocomplete="url"
        autocapitalize="off"
        spellcheck="false"
        placeholder="https://area.example.org"
        :aria-invalid="problem ? 'true' : undefined"
        :aria-describedby="`${id}-problem ${id}-cleartext`"
      />
      <p v-if="problem" :id="`${id}-problem`" class="problem" role="alert">
        {{ t(problemLabels[problem]) }}
      </p>
      <p v-if="cleartext" :id="`${id}-cleartext`" class="cleartext" role="status">
        <span aria-hidden="true">⚠</span> {{ t('server.cleartext') }}
      </p>
      <button type="submit" class="button button-primary">{{ t('server.save') }}</button>
    </form>
    <p class="current" role="status">
      <template v-if="justSaved === draft">{{ t('server.saved') }}</template>
      <template v-else-if="server.address.value">
        {{ t('server.current', { address: server.address.value }) }}
      </template>
      <template v-else>{{ t('server.none') }}</template>
    </p>
  </section>
</template>

<style scoped>
.server {
  margin-top: 2rem;
  max-width: 32rem;
}

h2 {
  color: var(--color-heading);
  font-size: 1.25rem;
}

form {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  margin-top: 1rem;
}

label {
  color: var(--color-heading);
}

input {
  padding: 0.6rem 0.75rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 6px;
  color: var(--color-heading);
  caret-color: var(--color-heading);
  background: var(--color-background);
  font: inherit;
}

input[aria-invalid='true'] {
  border-color: #c62828;
}

.problem {
  color: #c62828;
}

:root[data-theme='dark'] .problem {
  color: #ef9a9a;
}

.cleartext {
  padding: 0.6rem 0.75rem;
  border: 1px solid #b26a00;
  border-radius: 6px;
  color: var(--color-heading);
  background: rgb(255 167 38 / 15%);
}

form .button {
  align-self: flex-start;
  margin-top: 0.5rem;
}

.current {
  margin-top: 0.75rem;
  overflow-wrap: anywhere;
}
</style>
