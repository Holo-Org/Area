<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import BuilderForm from '@/builder/BuilderForm.vue'
import { sampleCatalogue, sampleConnected } from '@/builder/sample'
import { useBuilder } from '@/builder/useBuilder'
import type { Locale } from '@/i18n'

const { t, locale } = useI18n()
const builder = useBuilder()
const catalogue = computed(() => sampleCatalogue(locale.value as Locale))
</script>

<template>
  <section>
    <h1>{{ t('builder.title') }}</h1>
    <p class="intro">{{ t('builder.intro') }}</p>
    <BuilderForm :builder="builder" :catalogue="catalogue" :connected="sampleConnected" />
  </section>
</template>

<style scoped>
.intro {
  margin-bottom: 1.5rem;
}
</style>
