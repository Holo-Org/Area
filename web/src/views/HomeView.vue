<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useSession } from '@/session'

const { t } = useI18n()
const session = useSession()
</script>

<template>
  <section>
    <h1>{{ t('home.title') }}</h1>
    <p>{{ t('home.intro') }}</p>
    <RouterLink
      v-if="session.isSignedIn.value"
      :to="{ name: 'builder' }"
      class="button button-primary new-workflow"
    >
      {{ t('home.newWorkflow') }}
    </RouterLink>
  </section>
</template>

<style scoped>
.new-workflow {
  margin-top: 1.5rem;
}
</style>
