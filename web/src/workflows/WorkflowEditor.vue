<script setup lang="ts">
import { computed, nextTick, provide, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useApiErrorText } from '@/api/useApiErrorText'
import BuilderForm from '@/builder/BuilderForm.vue'
import ErrorSummary, { type FormError } from '@/components/form/ErrorSummary.vue'
import TextField from '@/components/form/TextField.vue'
import { blockingIssues, hasReaction, type Draft } from '@/builder/model'
import { useBuilder } from '@/builder/useBuilder'
import { useCatalogue } from '@/builder/useCatalogue'
import { LOOKUP_KEY } from '@/builder/lookup'
import { useSession } from '@/session'
import { useSessionExpiry } from '@/session/useSessionExpiry'
import { useWorkflows, type Workflow, type WorkflowError } from '@/workflows'
import { keptDraft } from './keptDraft'
import { placeOf, useWorkflowErrorText } from './useWorkflowErrorText'

const props = defineProps<{ saved?: Workflow }>()

const { t, locale } = useI18n()
const router = useRouter()
const workflows = useWorkflows()
const apiErrorText = useApiErrorText()
const workflowErrorText = useWorkflowErrorText()
const {
  catalogue,
  connected,
  state: catalogueState,
  error: catalogueError,
  reload,
  options,
} = useCatalogue()
provide(LOOKUP_KEY, options)

const builder = useBuilder(
  props.saved ? () => JSON.parse(JSON.stringify(props.saved!.draft)) : undefined,
)
const name = ref(props.saved?.name ?? '')

const content = () => JSON.stringify([name.value, builder.draft.value])
const untouched = content()
const kept = keptDraft(useSession().account.value?.username, props.saved?.id)
const restored = ref(false)

const before = kept.load()
if (before) {
  name.value = before.name
  builder.replace(before.draft)
  restored.value = true
}

watch(content, (now) => {
  if (now === untouched) kept.drop()
  else kept.keep(name.value, builder.draft.value)
})

function discard() {
  const [savedName, savedDraft] = JSON.parse(untouched) as [string, Draft]
  name.value = savedName
  builder.replace(savedDraft)
  restored.value = false
  void show(() => nameField.value?.input?.focus())
}

const root = ref<HTMLElement>()
const { warning, extend } = useSessionExpiry(root)
const endsAt = computed(() =>
  warning.value
    ? new Intl.DateTimeFormat(locale.value, { timeStyle: 'short' }).format(warning.value.at)
    : '',
)

const nameError = ref('')
const problem = ref('')
const problemRef = ref<HTMLElement>()
const nameField = ref<InstanceType<typeof TextField>>()
const summary = ref<InstanceType<typeof ErrorSummary>>()
const refused = ref<WorkflowError[]>([])
const saving = ref(false)

const title = computed(() =>
  props.saved ? t('workflows.editTitle', { name: props.saved.name }) : t('builder.title'),
)

const serverErrors = computed<FormError[]>(() =>
  refused.value
    .filter((error) => error.path !== 'name')
    .map((error, index) => ({
      key: String(index),
      message: workflowErrorText(error, builder.draft.value, catalogue.value),
    })),
)

function pick(key: string) {
  const error = refused.value.filter((e) => e.path !== 'name')[Number(key)]
  if (!error) return
  const place = placeOf(error.path, builder.draft.value)
  const id = place?.node === 'condition' ? builder.draft.value.condition?.id : place?.step?.id
  const target = id ? document.querySelector<HTMLElement>(`[data-step-id="${id}"]`) : null
  target?.focus()
}

async function show(focus: () => void) {
  await nextTick()
  focus()
}

async function send() {
  const draft = builder.draft.value
  const trimmed = name.value.trim()
  const outcome = props.saved
    ? await workflows.update(props.saved.id, trimmed, draft)
    : await workflows.create(trimmed, draft)
  switch (outcome.kind) {
    case 'saved':
      kept.drop()
      await router.push({ name: 'home', query: { saved: outcome.workflow.id } })
      return
    case 'notFound':
      problem.value = t('workflows.goneOnSave')
      await show(() => problemRef.value?.focus())
      return
    case 'invalid': {
      refused.value = outcome.errors
      const onName = outcome.errors.find((error) => error.path === 'name')
      nameError.value = onName ? workflowErrorText(onName, draft, catalogue.value) : ''
      if (serverErrors.value.length) {
        problem.value = t('workflows.refused', { count: serverErrors.value.length })
        await show(() => summary.value?.focus())
      } else {
        await show(() => nameField.value?.input?.focus())
      }
    }
  }
}

async function save() {
  if (saving.value) return
  refused.value = []
  nameError.value = name.value.trim() ? '' : t('workflows.nameRequired')
  const issues = blockingIssues(builder.draft.value, catalogue.value)
  const count = issues.length + (hasReaction(builder.draft.value) ? 0 : 1)
  problem.value = count ? t('workflows.notReady', { count }, count) : ''
  if (nameError.value || problem.value) {
    await show(() =>
      nameError.value ? nameField.value?.input?.focus() : problemRef.value?.focus(),
    )
    return
  }
  saving.value = true
  try {
    await send()
  } catch (error) {
    problem.value = t('workflows.saveFailed', { reason: apiErrorText(error) })
    await show(() => problemRef.value?.focus())
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section ref="root">
    <h1>{{ title }}</h1>
    <p class="intro">{{ t('builder.intro') }}</p>
    <div v-if="restored" role="status" class="notice">
      <p>{{ t('workflows.draft.restored') }}</p>
      <button type="button" class="button button-secondary" @click="discard">
        {{ t('workflows.draft.discard') }}
      </button>
    </div>
    <div v-if="warning" role="alert" class="notice">
      <p>
        {{ t(warning.extendable ? 'login.endsIdle' : 'login.endsForGood', { time: endsAt }) }}
      </p>
      <button
        v-if="warning.extendable"
        type="button"
        class="button button-secondary"
        @click="extend"
      >
        {{ t('login.stay') }}
      </button>
    </div>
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
    <p v-if="catalogueState === 'loading'" role="status">{{ t('builder.catalogue.loading') }}</p>
    <div v-else-if="catalogueState === 'failed'" role="alert" class="failed">
      <p>{{ t('builder.catalogue.failed', { reason: apiErrorText(catalogueError) }) }}</p>
      <button type="button" class="button button-secondary" @click="reload">
        {{ t('workflows.retry') }}
      </button>
    </div>
    <BuilderForm v-else :builder="builder" :catalogue="catalogue" :connected="connected" />
    <div v-if="catalogueState === 'ready'" class="save">
      <ErrorSummary
        v-if="serverErrors.length"
        ref="summary"
        :title="problem"
        :errors="serverErrors"
        @pick="pick"
      />
      <p v-else-if="problem" ref="problemRef" class="error" tabindex="-1">{{ problem }}</p>
      <button type="button" class="button button-primary" :aria-disabled="saving" @click="save">
        {{ saving ? t('workflows.saving') : t('workflows.save') }}
      </button>
      <RouterLink :to="{ name: 'home' }">{{ t('workflows.back') }}</RouterLink>
    </div>
  </section>
</template>

<style scoped>
.failed {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem 1rem;
}

.intro {
  margin-bottom: 1.5rem;
}

.notice {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem 1rem;
  margin-bottom: 1.5rem;
  padding: 0.6rem 1rem;
  border-left: 4px solid var(--color-heading);
  border-radius: 4px;
  background: var(--color-background-mute);
  color: var(--color-heading);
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

.save .error,
.save .error-summary {
  flex-basis: 100%;
}
</style>
