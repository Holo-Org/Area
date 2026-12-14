<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import TextField from '@/components/form/TextField.vue'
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
const field = ref<InstanceType<typeof TextField>>()
const announcement = ref('')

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
  announcement.value = ''
})

async function save() {
  submitted.value = true
  announcement.value = ''
  if (!parsed.value.ok) {
    await nextTick()
    field.value?.input?.focus()
    // Focusing a field that already has the focus announces nothing.
    announcement.value = t(problemLabels[parsed.value.problem])
    return
  }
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
      <TextField
        ref="field"
        :id="`${id}-address`"
        v-model="draft"
        :label="t('server.address')"
        :error="problem ? t(problemLabels[problem]) : undefined"
        :warning="cleartext ? t('server.cleartext') : undefined"
        type="url"
        inputmode="url"
        autocomplete="url"
        autocapitalize="off"
        spellcheck="false"
        placeholder="https://area.example.org"
      />
      <button type="submit" class="button button-primary">{{ t('server.save') }}</button>
      <p class="visually-hidden" role="alert">{{ announcement }}</p>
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

form .button {
  align-self: flex-start;
  margin-top: 0.5rem;
}

.current {
  margin-top: 0.75rem;
  overflow-wrap: anywhere;
}
</style>
