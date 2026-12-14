<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import ServerAddressForm from '@/components/ServerAddressForm.vue'
import { isNativeApp } from '@/platform'
import { THEMES, useTheme, type Theme } from '@/theme'

const { t } = useI18n()
const theme = useTheme()
const native = isNativeApp()

const themeLabels: Record<Theme, 'options.light' | 'options.dark'> = {
  light: 'options.light',
  dark: 'options.dark',
}
</script>

<template>
  <section>
    <h1>{{ t('options.title') }}</h1>
    <fieldset class="theme-choice">
      <legend>{{ t('options.theme') }}</legend>
      <label v-for="value in THEMES" :key="value">
        <input v-model="theme" type="radio" name="theme" :value="value" />
        {{ t(themeLabels[value]) }}
      </label>
    </fieldset>
    <ServerAddressForm v-if="native" />
  </section>
</template>

<style scoped>
.theme-choice {
  display: flex;
  gap: 1.5rem;
  margin-top: 1rem;
  padding: 0.75rem 1rem 1rem;
  border: 1px solid var(--color-border);
  border-radius: 6px;
}

.theme-choice legend {
  padding: 0 0.25rem;
  color: var(--color-heading);
}

.theme-choice label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}
</style>
