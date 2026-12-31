<script setup lang="ts">
import { onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useSession } from '@/session'
import { dropEveryDraft } from '@/workflows/keptDraft'

const { t } = useI18n()
const router = useRouter()
const session = useSession()

async function signOut() {
  await session.signOut()
  dropEveryDraft()
  await router.push({ name: 'home' })
}

onMounted(() => {
  session.refresh().catch(() => undefined)
})

const connections = [
  { id: 'github', name: 'GitHub' },
  { id: 'discord', name: 'Discord' },
  { id: 'todoist', name: 'Todoist' },
]
</script>

<template>
  <section>
    <h1>{{ t('profile.title') }}</h1>
    <p>{{ t('profile.intro') }}</p>

    <div class="account">
      <p v-if="session.account.value">
        {{
          t('profile.signedInAs', {
            username: session.account.value.username,
            email: session.account.value.email,
          })
        }}
      </p>
      <p v-if="session.account.value && !session.account.value.emailConfirmed">
        <RouterLink :to="{ name: 'confirm' }">{{ t('profile.confirm') }}</RouterLink>
      </p>
      <button type="button" class="button button-secondary" @click="signOut">
        {{ t('profile.signOut') }}
      </button>
    </div>

    <section class="connections" aria-labelledby="connections-title">
      <h2 id="connections-title">{{ t('connections.title') }}</h2>
      <ul>
        <li v-for="service in connections" :key="service.id" class="connection">
          <span class="service">{{ service.name }}</span>
          <span class="status">
            {{ t('connections.disconnected') }}
          </span>
          <button
            type="button"
            class="connect"
            :aria-label="t('connections.connectTo', { service: service.name })"
          >
            {{ t('connections.connect') }}
          </button>
        </li>
      </ul>
    </section>
  </section>
</template>

<style scoped>
.account {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-top: 1.5rem;
  padding: 0.75rem 1rem;
  border: 1px solid var(--color-border);
  border-radius: 6px;
}

.connections {
  margin-top: 2rem;
}

.connections h2 {
  margin-bottom: 0.75rem;
  color: var(--color-heading);
}

.connections ul {
  padding: 0;
  list-style: none;
  border: 1px solid var(--color-border);
  border-radius: 6px;
}

.connection {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 0.75rem 1rem;
}

.connection + .connection {
  border-top: 1px solid var(--color-border);
}

.service {
  flex: 1;
  color: var(--color-heading);
  font-weight: 600;
}

.status {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  opacity: 0.75;
}

.status::before {
  width: 0.6rem;
  height: 0.6rem;
  border-radius: 50%;
  background-color: var(--color-border-hover);
  content: '';
}

.connect {
  padding: 0.4rem 1rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 6px;
  color: var(--color-heading);
  background: none;
  font: inherit;
  cursor: pointer;
  transition: background-color 0.15s;
}

.connect:hover,
.connect:focus-visible {
  background-color: var(--color-border);
}
</style>
