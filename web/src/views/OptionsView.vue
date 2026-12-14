<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ServerAddressForm from '@/components/ServerAddressForm.vue'
import { isNativeApp } from '@/platform'
import RadioGroup from '@/components/form/RadioGroup.vue'
import { THEMES, useTheme, type Theme } from '@/theme'

const { t } = useI18n()
const theme = useTheme()
const native = isNativeApp()

const themeLabels: Record<Theme, 'options.light' | 'options.dark'> = {
  light: 'options.light',
  dark: 'options.dark',
}

const themeOptions = computed(() =>
  THEMES.map((value) => ({ value, label: t(themeLabels[value]) })),
)
</script>

<template>
  <section>
    <h1>{{ t('options.title') }}</h1>
    <RadioGroup
      :model-value="theme"
      class="theme-choice"
      :legend="t('options.theme')"
      :options="themeOptions"
      @update:model-value="(value: string) => (theme = value as Theme)"
    />
    <ServerAddressForm v-if="native" />
  </section>
</template>

<style scoped>
.theme-choice {
  margin-top: 1rem;
}
</style>
