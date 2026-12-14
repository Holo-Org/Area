<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import BuilderForm from '@/builder/BuilderForm.vue'
import { sampleCatalogue, sampleConnected } from '@/builder/sample'
import { useBuilder } from '@/builder/useBuilder'

const { t } = useI18n()
const builder = useBuilder()
</script>

<template>
  <section>
    <h1>{{ t('builder.title') }}</h1>
    <p class="intro">{{ t('builder.intro') }}</p>
    <BuilderForm :builder="builder" :catalogue="sampleCatalogue" :connected="sampleConnected" />
  </section>
</template>

<style scoped>
.intro {
  margin-bottom: 1.5rem;
}
</style>
