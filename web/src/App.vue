<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from '@/components/LocaleSwitcher.vue'

const { t } = useI18n()
</script>

<template>
  <header>
    <nav :aria-label="t('nav.label')">
      <RouterLink :to="{ name: 'home' }">{{ t('nav.home') }}</RouterLink>
    </nav>
    <LocaleSwitcher />
  </header>
  <main>
    <RouterView />
  </main>
</template>
