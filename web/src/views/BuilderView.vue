<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import BuilderForm from '@/builder/BuilderForm.vue'
import TextField from '@/components/form/TextField.vue'
import { blockingIssues, hasReaction } from '@/builder/model'
import { useBuilder } from '@/builder/useBuilder'
import { useCatalogue } from '@/builder/useCatalogue'
import { useWorkflows } from '@/workflows'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workflows = useWorkflows()
const { catalogue, connected } = useCatalogue()

const id = typeof route.params.id === 'string' ? route.params.id : undefined
const saved = id ? workflows.find(id) : undefined
const missing = id !== undefined && !saved
const builder = useBuilder(saved ? () => JSON.parse(JSON.stringify(saved.draft)) : undefined)
const name = ref(saved?.name ?? '')
const nameError = ref('')
const problem = ref('')
const problemRef = ref<HTMLElement>()
const nameField = ref<InstanceType<typeof TextField>>()

const title = computed(() =>
  saved ? t('workflows.editTitle', { name: saved.name }) : t('builder.title'),
)

async function save() {
  nameError.value = name.value.trim() ? '' : t('workflows.nameRequired')
  const issues = blockingIssues(builder.draft.value, catalogue.value)
  const count = issues.length + (hasReaction(builder.draft.value) ? 0 : 1)
  problem.value = count ? t('workflows.notReady', { count }, count) : ''
  if (nameError.value || problem.value) {
    await nextTick()
    if (nameError.value) nameField.value?.input?.focus()
    else problemRef.value?.focus()
    return
  }
  const draft = builder.draft.value
  const workflow = saved
    ? workflows.update(saved.id, name.value.trim(), draft)
    : workflows.add(name.value.trim(), draft)
  if (workflow) await router.push({ name: 'home', query: { saved: workflow.id } })
}
</script>

<template>
  <section v-if="missing">
    <h1>{{ t('workflows.missing') }}</h1>
    <RouterLink :to="{ name: 'home' }">{{ t('workflows.back') }}</RouterLink>
  </section>
  <section v-else>
    <h1>{{ title }}</h1>
    <p class="intro">{{ t('builder.intro') }}</p>
    <form class="name" novalidate @submit.prevent="save">
      <TextField
        id="workflow-name"
        ref="nameField"
        v-model="name"
        :label="t('workflows.name')"
        :error="nameError || undefined"
        autocomplete="off"
        required
      />
    </form>
    <BuilderForm :builder="builder" :catalogue="catalogue" :connected="connected" />
    <div class="save">
      <p v-if="problem" ref="problemRef" class="error" tabindex="-1">{{ problem }}</p>
      <button type="button" class="button button-primary" @click="save">
        {{ t('workflows.save') }}
      </button>
      <RouterLink :to="{ name: 'home' }">{{ t('workflows.back') }}</RouterLink>
    </div>
  </section>
</template>

<style scoped>
.intro {
  margin-bottom: 1.5rem;
}

.name {
  max-width: 28rem;
  margin-bottom: 1.5rem;
}

.error {
  color: var(--color-heading);
  font-weight: 600;
}

.save {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem 1.25rem;
  margin-top: 1.5rem;
}

.save .error {
  flex-basis: 100%;
}
</style>
