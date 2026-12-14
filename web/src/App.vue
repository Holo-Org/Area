<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from '@/components/LocaleSwitcher.vue'
import { useSession } from '@/session'

const { t } = useI18n()
const session = useSession()
</script>

<template>
  <header>
    <RouterLink :to="{ name: 'home' }" :aria-label="t('nav.home')" class="icon-link logo-link">
      <svg
        viewBox="0 0 48 48"
        width="64"
        height="64"
        fill="none"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
        focusable="false"
      >
        <rect width="48" height="48" rx="12" fill="currentColor" />
        <g class="logo-symbol" stroke-width="3.5">
          <circle cx="12" cy="24" r="5.5" />
          <path d="M21 24H31M26.5 19L31.5 24L26.5 29" />
          <circle cx="37" cy="24" r="5" class="logo-reaction" />
        </g>
      </svg>
      <span class="logo-word" aria-hidden="true">AREA</span>
    </RouterLink>
    <div class="top-bar">
      <LocaleSwitcher />
      <nav :aria-label="t('nav.label')">
        <RouterLink
          v-if="session.isSignedIn.value"
          :to="{ name: 'profile' }"
          :aria-label="t('nav.profile')"
          class="icon-link"
        >
          <svg
            viewBox="0 0 24 24"
            width="64"
            height="64"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            aria-hidden="true"
            focusable="false"
          >
            <circle cx="12" cy="12" r="10" />
            <circle cx="12" cy="10" r="3.5" />
            <path d="M5.5 19a7.5 7.5 0 0 1 13 0" />
          </svg>
        </RouterLink>
        <template v-else>
          <RouterLink
            :to="{ name: 'login', query: { mode: 'signup' } }"
            class="button button-primary"
          >
            {{ t('nav.signUp') }}
          </RouterLink>
          <RouterLink
            :to="{ name: 'login', query: { mode: 'login' } }"
            class="button button-secondary"
          >
            {{ t('nav.logIn') }}
          </RouterLink>
        </template>
        <RouterLink
          :to="{ name: 'options' }"
          :aria-label="t('nav.options')"
          class="icon-link options-link"
        >
          <svg
            viewBox="0 0 24 24"
            width="64"
            height="64"
            fill="none"
            stroke="currentColor"
            aria-hidden="true"
            focusable="false"
          >
            <path
              d="M18.20 12.00L21.60 12.00M16.38 16.38L18.79 18.79M12.00 18.20L12.00 21.60M7.62 16.38L5.21 18.79M5.80 12.00L2.40 12.00M7.62 7.62L5.21 5.21M12.00 5.80L12.00 2.40M16.38 7.62L18.79 5.21"
              stroke-width="3.6"
            />
            <circle cx="12" cy="12" r="6.5" stroke-width="2" />
            <circle cx="12" cy="12" r="2.6" stroke-width="2" />
          </svg>
        </RouterLink>
      </nav>
    </div>
  </header>
  <main>
    <RouterView />
  </main>
</template>

<style scoped>
.top-bar {
  position: fixed;
  top: 1rem;
  right: 1rem;
  display: flex;
  align-items: center;
  gap: 1rem;
}

nav {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.logo-link {
  position: fixed;
  top: 1rem;
  left: 1rem;
  align-items: center;
  gap: 0.75rem;
  padding-right: 0.75rem;
  text-decoration: none;
}

.logo-symbol {
  stroke: var(--color-background);
}

.logo-reaction {
  fill: var(--color-background);
}

.logo-word {
  font-size: 2.75rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  line-height: 1;
}

@media (max-width: 600px) {
  .logo-word {
    display: none;
  }

  .logo-link svg {
    width: 48px;
    height: 48px;
  }

  .top-bar,
  nav {
    gap: 0.5rem;
  }
}

.options-link {
  position: fixed;
  right: 1rem;
  bottom: 1rem;
}
</style>
