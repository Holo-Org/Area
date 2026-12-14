<script setup lang="ts">
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { applyDocumentLocale, LOCALE_STORAGE_KEY, SUPPORTED_LOCALES, type Locale } from '@/i18n'

const { t, locale } = useI18n()

const names: Record<Locale, string> = { en: 'English', fr: 'Français' }

watch(
  locale,
  (value) => {
    applyDocumentLocale(value as Locale)
    localStorage.setItem(LOCALE_STORAGE_KEY, value)
  },
  { immediate: true },
)
</script>

<template>
  <label class="locale-switcher">
    {{ t('locale.label') }}
    <select v-model="locale">
      <option v-for="code in SUPPORTED_LOCALES" :key="code" :value="code" :lang="code">
        {{ names[code] }}
      </option>
    </select>
  </label>
</template>
