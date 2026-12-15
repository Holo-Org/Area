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
import { useApiErrorText } from '@/api/useApiErrorText'
import { loginRoute, safeReturn, type LoginMode } from '@/router'
import { useSession, type Account, type InputField, type InputReason } from '@/session'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const session = useSession()
const apiErrorText = useApiErrorText()

const isSignUp = computed(() => route.query.mode === ('signup' satisfies LoginMode))
const ended = computed(() => route.query.ended === '1')
const username = ref('')
const login = ref('')
const email = ref('')
const password = ref('')
const errors = ref<FormError[]>([])
const pending = ref(false)
const notice = ref('')
const summary = ref<InstanceType<typeof ErrorSummary>>()

const unmetRules = computed(() => unmetPasswordRules(password.value))
const ruleLabels: Record<PasswordRule, `login.passwordRules.${PasswordRule}`> = {
  minLength: 'login.passwordRules.minLength',
  maxLength: 'login.passwordRules.maxLength',
}

const FIELD_IDS = {
  username: 'login-username',
  login: 'login-login',
  email: 'login-email',
  password: 'login-password',
} as const

const USERNAME = /^[A-Za-z0-9][A-Za-z0-9_.-]{2,31}$/

const EMAIL =
  /^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/

watch(isSignUp, () => {
  errors.value = []
})

function usernameError() {
  const value = username.value.trim()
  if (value === '') return t('login.errors.usernameMissing')
  if (!USERNAME.test(value)) return t('login.errors.usernameInvalid')
  return undefined
}

function loginError() {
  return login.value.trim() === '' ? t('login.errors.loginMissing') : undefined
}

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

function errorOf(field: keyof typeof FIELD_IDS) {
  return errors.value.find((error) => error.key === FIELD_IDS[field])?.message
}

function check(): FormError[] {
  const fields: [keyof typeof FIELD_IDS, () => string | undefined][] = isSignUp.value
    ? [
        ['username', usernameError],
        ['email', emailError],
        ['password', passwordError],
      ]
    : [
        ['login', loginError],
        ['password', passwordError],
      ]
  return fields.flatMap(([field, error]) => {
    const message = error()
    return message ? [{ key: FIELD_IDS[field], message }] : []
  })
}

function focusField(id: string) {
  document.getElementById(id)?.focus()
}

async function report(field: keyof typeof FIELD_IDS, message: string) {
  errors.value = [{ key: FIELD_IDS[field], message }]
  await nextTick()
  summary.value?.focus()
}

function waitText(retryAfter: number) {
  return t('login.errors.wait', { seconds: retryAfter }, retryAfter)
}

function reasonText(field: InputField, reason: InputReason) {
  return t(`login.errors.reasons.${field}.${reason}`)
}

async function arrive(account: Account) {
  password.value = ''
  const from = safeReturn(route.query.from)
  if (!account.emailConfirmed && !from?.startsWith('/confirm')) {
    await router.push({ name: 'confirm', query: from ? { from } : {} })
  } else {
    await router.push(from ?? { name: 'home' })
  }
}

async function signIn(name: string) {
  const outcome = await session.signIn(name, password.value)
  if (outcome.kind === 'signedIn') return arrive(outcome.account)
  if (outcome.kind === 'invalidCredentials') {
    return report('password', t('login.errors.invalidCredentials'))
  }
  return report('password', waitText(outcome.retryAfter))
}

async function signUp() {
  const outcome = await session.register(username.value.trim(), email.value.trim(), password.value)
  switch (outcome.kind) {
    case 'registered': {
      const signedIn = await session.signIn(username.value.trim(), password.value)
      if (signedIn.kind === 'signedIn') return arrive(signedIn.account)
      notice.value = t('login.checkInbox', { email: outcome.email })
      password.value = ''
      return router.push(loginRoute('login'))
    }
    case 'usernameTaken':
      return report('username', t('login.errors.usernameTaken'))
    case 'invalidInput':
      return report(outcome.field, reasonText(outcome.field, outcome.reason))
    default:
      return report('password', waitText(outcome.retryAfter))
  }
}

async function submit() {
  if (pending.value) return
  errors.value = check()
  if (errors.value.length > 0) {
    await nextTick()
    summary.value?.focus()
    return
  }
  pending.value = true
  try {
    if (isSignUp.value) await signUp()
    else await signIn(login.value.trim())
  } catch (error) {
    await report(isSignUp.value ? 'username' : 'login', apiErrorText(error))
  } finally {
    pending.value = false
  }
}
</script>

<template>
  <section class="login">
    <h1>{{ isSignUp ? t('login.signUpTitle') : t('login.logInTitle') }}</h1>
    <p v-if="ended && !isSignUp" class="notice">{{ t('login.ended') }}</p>
    <p role="status" :class="{ notice: notice }">{{ notice }}</p>
    <form novalidate @submit.prevent="submit">
      <ErrorSummary
        ref="summary"
        :title="t('form.summary', { count: errors.length }, errors.length)"
        :errors="errors"
        @pick="focusField"
      />
      <template v-if="isSignUp">
        <TextField
          :id="FIELD_IDS.username"
          v-model="username"
          :label="t('login.username')"
          :hint="t('login.usernameHint')"
          :error="errorOf('username')"
          name="username"
          autocomplete="username"
          autocapitalize="none"
          spellcheck="false"
          required
        />
        <TextField
          :id="FIELD_IDS.email"
          v-model="email"
          :label="t('login.email')"
          :hint="t('login.emailHint')"
          :error="errorOf('email')"
          type="email"
          name="email"
          autocomplete="email"
          required
        />
      </template>
      <TextField
        v-else
        :id="FIELD_IDS.login"
        v-model="login"
        :label="t('login.login')"
        :error="errorOf('login')"
        name="username"
        autocomplete="username"
        autocapitalize="none"
        spellcheck="false"
        required
      />
      <TextField
        :id="FIELD_IDS.password"
        v-model="password"
        :label="t('login.password')"
        :error="errorOf('password')"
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
        <li class="advice">{{ t('login.passwordRules.advice') }}</li>
      </ul>
      <button type="submit" class="button button-primary" :aria-disabled="pending">
        {{ pending ? t('login.pending') : isSignUp ? t('nav.signUp') : t('nav.logIn') }}
      </button>
    </form>
    <p class="switch">
      <template v-if="isSignUp">
        {{ t('login.haveAccount') }}
        <RouterLink :to="loginRoute('login', safeReturn(route.query.from) ?? undefined)">
          {{ t('nav.logIn') }}
        </RouterLink>
      </template>
      <template v-else>
        {{ t('login.noAccount') }}
        <RouterLink :to="loginRoute('signup', safeReturn(route.query.from) ?? undefined)">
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

.rules .advice {
  margin-top: 0.25rem;
}

.notice {
  margin-top: 1rem;
  padding: 0.6rem 1rem;
  border-left: 4px solid var(--color-heading);
  border-radius: 4px;
  background: var(--color-background-mute);
  color: var(--color-heading);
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
