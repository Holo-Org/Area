<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  PASSWORD_MAX_LENGTH,
  PASSWORD_MIN_LENGTH,
  PASSWORD_RULES,
  unmetPasswordRules,
  type PasswordRule,
} from '@/security/password'
import ErrorSummary, { type FormError } from '@/components/form/ErrorSummary.vue'
import TextField from '@/components/form/TextField.vue'
import { loginRoute, type LoginMode } from '@/router'
import { useSession } from '@/session'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const session = useSession()

const isSignUp = computed(() => route.query.mode === ('signup' satisfies LoginMode))
const email = ref('')
const password = ref('')
const errors = ref<FormError[]>([])
const summary = ref<InstanceType<typeof ErrorSummary>>()

const unmetRules = computed(() => unmetPasswordRules(password.value))
const ruleLabels: Record<PasswordRule, `login.passwordRules.${PasswordRule}`> = {
  minLength: 'login.passwordRules.minLength',
  maxLength: 'login.passwordRules.maxLength',
}

const FIELD_IDS = { email: 'login-email', password: 'login-password' } as const

// The pattern an <input type="email"> checks, from the HTML standard.
const EMAIL =
  /^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/

function emailError() {
  const value = email.value.trim()
  if (value === '') return t('login.errors.emailMissing')
  if (!EMAIL.test(value)) return t('login.errors.emailInvalid')
  return undefined
}

function passwordError() {
  if (password.value === '') return t('login.errors.passwordMissing')
  if (isSignUp.value && unmetRules.value.length > 0) return t('login.passwordRules.invalid')
  return undefined
}

function errorOf(key: string) {
  return errors.value.find((error) => error.key === key)?.message
}

watch(isSignUp, () => {
  errors.value = []
})

function focusField(id: string) {
  document.getElementById(id)?.focus()
}

async function submit() {
  const found: FormError[] = []
  const emailProblem = emailError()
  if (emailProblem) found.push({ key: FIELD_IDS.email, message: emailProblem })
  const passwordProblem = passwordError()
  if (passwordProblem) found.push({ key: FIELD_IDS.password, message: passwordProblem })
  errors.value = found
  if (found.length > 0) {
    await nextTick()
    summary.value?.focus()
    return
  }
  session.signIn(email.value.trim())
  password.value = ''
  router.push({ name: 'home' })
}
</script>

<template>
  <section class="login">
    <h1>{{ isSignUp ? t('login.signUpTitle') : t('login.logInTitle') }}</h1>
    <form novalidate @submit.prevent="submit">
      <ErrorSummary
        ref="summary"
        :title="t('form.summary', { count: errors.length }, errors.length)"
        :errors="errors"
        @pick="focusField"
      />
      <TextField
        :id="FIELD_IDS.email"
        v-model="email"
        :label="t('login.email')"
        :error="errorOf(FIELD_IDS.email)"
        type="email"
        name="email"
        autocomplete="email"
        required
      />
      <TextField
        :id="FIELD_IDS.password"
        v-model="password"
        :label="t('login.password')"
        :error="errorOf(FIELD_IDS.password)"
        :described-by="isSignUp ? 'login-password-rules' : undefined"
        type="password"
        name="password"
        :autocomplete="isSignUp ? 'new-password' : 'current-password'"
        required
      />
      <ul v-if="isSignUp" id="login-password-rules" class="rules">
        <li
          v-for="rule in PASSWORD_RULES"
          :key="rule"
          :class="unmetRules.includes(rule) ? 'unmet' : 'met'"
        >
          <span class="mark" aria-hidden="true">{{ unmetRules.includes(rule) ? '✗' : '✓' }}</span>
          {{ t(ruleLabels[rule], { min: PASSWORD_MIN_LENGTH, max: PASSWORD_MAX_LENGTH }) }}
          <span class="visually-hidden">
            {{
              unmetRules.includes(rule)
                ? t('login.passwordRules.unmet')
                : t('login.passwordRules.met')
            }}
          </span>
        </li>
      </ul>
      <button type="submit" class="button button-primary">
        {{ isSignUp ? t('nav.signUp') : t('nav.logIn') }}
      </button>
    </form>
    <p class="switch">
      <template v-if="isSignUp">
        {{ t('login.haveAccount') }}
        <RouterLink :to="loginRoute('login')">
          {{ t('nav.logIn') }}
        </RouterLink>
      </template>
      <template v-else>
        {{ t('login.noAccount') }}
        <RouterLink :to="loginRoute('signup')">
          {{ t('nav.signUp') }}
        </RouterLink>
      </template>
    </p>
  </section>
</template>

<style scoped>
.login {
  max-width: 24rem;
  margin: 0 auto;
}

form {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  margin-top: 1.5rem;
}

.rules {
  margin: -0.4rem 0 0;
  padding: 0;
  list-style: none;
  font-size: 0.9rem;
}

.rules li {
  display: flex;
  gap: 0.4rem;
}

.rules .mark {
  width: 1em;
  font-weight: 700;
}

.rules .met {
  color: var(--color-heading);
}

.rules .unmet {
  opacity: 0.7;
}

form .button {
  margin-top: 0.5rem;
}

.switch {
  margin-top: 1.5rem;
  text-align: center;
}

.switch a {
  color: var(--color-heading);
  font-weight: 600;
}
</style>
