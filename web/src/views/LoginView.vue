<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  PASSWORD_MAX_LENGTH,
  PASSWORD_MIN_LENGTH,
  PASSWORD_RULES,
  unmetPasswordRules,
  type PasswordRule,
} from '@/security/password'
import { loginRoute, type LoginMode } from '@/router'
import { useSession } from '@/session'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const session = useSession()

const isSignUp = computed(() => route.query.mode === ('signup' satisfies LoginMode))
const email = ref('')
const password = ref('')
const passwordInput = ref<HTMLInputElement>()

const unmetRules = computed(() => unmetPasswordRules(password.value))
const ruleLabels: Record<PasswordRule, `login.passwordRules.${PasswordRule}`> = {
  minLength: 'login.passwordRules.minLength',
  maxLength: 'login.passwordRules.maxLength',
}

function submit(event: Event) {
  const form = event.target as HTMLFormElement
  const weak = isSignUp.value && unmetRules.value.length > 0
  passwordInput.value?.setCustomValidity(weak ? t('login.passwordRules.invalid') : '')
  if (!form.checkValidity()) {
    form.reportValidity()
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
    <form @submit.prevent="submit">
      <label for="login-email">{{ t('login.email') }}</label>
      <input
        id="login-email"
        v-model="email"
        type="email"
        name="email"
        autocomplete="email"
        required
      />
      <label for="login-password">{{ t('login.password') }}</label>
      <input
        id="login-password"
        ref="passwordInput"
        v-model="password"
        type="password"
        name="password"
        :autocomplete="isSignUp ? 'new-password' : 'current-password'"
        :aria-describedby="isSignUp ? 'login-password-rules' : undefined"
        required
        @input="passwordInput?.setCustomValidity('')"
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
  gap: 0.4rem;
  margin-top: 1.5rem;
}

label {
  color: var(--color-heading);
}

input {
  margin-bottom: 0.75rem;
  padding: 0.6rem 0.75rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 6px;
  color: var(--color-heading);
  caret-color: var(--color-heading);
  background: var(--color-background);
  font: inherit;
}

.rules {
  margin: -0.25rem 0 0.75rem;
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
