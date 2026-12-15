<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import ErrorSummary, { type FormError } from '@/components/form/ErrorSummary.vue'
import TextField from '@/components/form/TextField.vue'
import { useApiErrorText } from '@/api/useApiErrorText'
import { loginRoute, safeReturn } from '@/router'
import { useSession } from '@/session'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const session = useSession()
const apiErrorText = useApiErrorText()

const CODE_ID = 'confirm-code'
const code = ref('')
const attempted = ref(false)
const pending = ref(false)
const answer = ref('')
const status = ref('')
const summary = ref<InstanceType<typeof ErrorSummary>>()

const email = computed(() => session.account.value?.email ?? '')
const confirmed = computed(() => session.account.value?.emailConfirmed === true)

const codeError = computed(() => {
  if (answer.value) return answer.value
  if (!attempted.value) return undefined
  const value = code.value.replace(/\s/g, '')
  if (value === '') return t('confirm.errors.missing')
  if (!/^\d{6}$/.test(value)) return t('confirm.errors.format')
  return undefined
})

const errors = computed<FormError[]>(() =>
  codeError.value ? [{ key: CODE_ID, message: codeError.value }] : [],
)

function focusField(id: string) {
  document.getElementById(id)?.focus()
}

async function showErrors() {
  await nextTick()
  summary.value?.focus()
}

async function leave() {
  await router.push(safeReturn(route.query.from) ?? { name: 'home' })
}

async function confirm() {
  if (pending.value) return
  attempted.value = true
  answer.value = ''
  if (errors.value.length) return showErrors()
  pending.value = true
  try {
    const outcome = await session.confirmEmail(code.value.replace(/\s/g, ''))
    if (outcome.kind === 'confirmed') return await leave()
    answer.value =
      outcome.kind === 'wrongCode'
        ? t('confirm.errors.wrong', { left: outcome.attemptsLeft }, outcome.attemptsLeft)
        : t('confirm.errors.expired')
  } catch (error) {
    answer.value = apiErrorText(error)
  } finally {
    pending.value = false
  }
  if (answer.value) await showErrors()
}

async function resend() {
  status.value = ''
  try {
    const outcome = await session.resendConfirmation()
    if (outcome.kind === 'alreadyConfirmed') return await leave()
    answer.value = ''
    status.value =
      outcome.kind === 'sent'
        ? t('confirm.sent', { email: outcome.email })
        : t('login.errors.wait', { seconds: outcome.retryAfter }, outcome.retryAfter)
  } catch (error) {
    status.value = apiErrorText(error)
  }
}

async function startOver() {
  await session.signOut()
  await router.push(loginRoute('signup'))
}
</script>

<template>
  <section class="confirm">
    <h1>{{ t('confirm.title') }}</h1>
    <template v-if="confirmed">
      <p>{{ t('confirm.done', { email }) }}</p>
      <RouterLink :to="{ name: 'home' }">{{ t('notFound.back') }}</RouterLink>
    </template>
    <template v-else>
      <p>{{ t('confirm.intro', { email }) }}</p>
      <form novalidate @submit.prevent="confirm">
        <ErrorSummary
          ref="summary"
          :title="t('form.summary', { count: errors.length }, errors.length)"
          :errors="errors"
          @pick="focusField"
        />
        <TextField
          :id="CODE_ID"
          v-model="code"
          :label="t('confirm.code')"
          :hint="t('confirm.codeHint')"
          :error="codeError"
          name="code"
          inputmode="numeric"
          autocomplete="one-time-code"
          required
        />
        <button type="submit" class="button button-primary" :aria-disabled="pending">
          {{ pending ? t('login.pending') : t('confirm.submit') }}
        </button>
      </form>
      <p role="status" class="status">{{ status }}</p>
      <div class="more">
        <p>
          {{ t('confirm.noCode') }}
          <button type="button" class="link" @click="resend">{{ t('confirm.resend') }}</button>
        </p>
        <p>
          {{ t('confirm.wrongAddress') }}
          <button type="button" class="link" @click="startOver">
            {{ t('confirm.startOver') }}
          </button>
        </p>
      </div>
    </template>
  </section>
</template>

<style scoped>
.confirm {
  max-width: 26rem;
  margin: 0 auto;
}

form {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  margin-top: 1.5rem;
}

form .button {
  margin-top: 0.5rem;
}

.status {
  margin-top: 1rem;
  color: var(--color-heading);
}

.more {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin-top: 1rem;
}

.link {
  padding: 0;
  border: 0;
  background: none;
  color: var(--color-heading);
  font: inherit;
  font-weight: 600;
  text-decoration: underline;
  cursor: pointer;
}
</style>
