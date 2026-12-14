<script setup lang="ts">
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { applyDocumentLocale, LOCALE_STORAGE_KEY, SUPPORTED_LOCALES, type Locale } from '@/i18n'
import enFlag from '@/assets/flags/en.svg'
import frFlag from '@/assets/flags/fr.svg'

const { t, locale } = useI18n()

const languages: Record<Locale, { name: string; flag: string }> = {
  en: { name: 'English', flag: enFlag },
  fr: { name: 'Français', flag: frFlag },
}

applyDocumentLocale(locale.value as Locale)

watch(locale, (value) => {
  applyDocumentLocale(value as Locale)
  localStorage.setItem(LOCALE_STORAGE_KEY, value)
})
</script>

<template>
  <div role="group" :aria-label="t('locale.label')" class="locale-switcher">
    <button
      v-for="code in SUPPORTED_LOCALES"
      :key="code"
      type="button"
      :lang="code"
      :aria-label="languages[code].name"
      :aria-pressed="locale === code"
      :title="languages[code].name"
      class="flag"
      @click="locale = code"
    >
      <img :src="languages[code].flag" alt="" width="36" height="24" />
    </button>
  </div>
</template>

<style scoped>
.locale-switcher {
  display: flex;
  gap: 0.5rem;
}

.flag {
  display: flex;
  padding: 2px;
  border: 2px solid transparent;
  border-radius: 4px;
  background: none;
  cursor: pointer;
  opacity: 0.6;
}

.flag:hover,
.flag[aria-pressed='true'] {
  opacity: 1;
}

.flag[aria-pressed='true'] {
  border-color: var(--color-heading);
}

.flag img {
  display: block;
  border-radius: 2px;
  box-shadow: 0 0 0 1px var(--color-border);
}

@media (max-width: 600px) {
  .locale-switcher {
    gap: 0.25rem;
  }

  .flag img {
    width: 28px;
    height: auto;
  }
}
</style>
