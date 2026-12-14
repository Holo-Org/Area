import { render } from '@testing-library/vue'
import { createMemoryHistory } from 'vue-router'
import App from '@/App.vue'
import { createAppI18n } from '@/i18n'
import { createAppRouter } from '@/router'
import { createServerAddress } from '@/server'
import { createAppSession, SESSION_STORAGE_KEY } from '@/session'
import { createAppTheme } from '@/theme'
import { createWorkflowStore } from '@/workflows'

export async function renderAt(
  path: string,
  { locale = 'en', email }: { locale?: 'en' | 'fr'; email?: string } = {},
) {
  if (email) sessionStorage.setItem(SESSION_STORAGE_KEY, email)
  const session = createAppSession()
  const router = createAppRouter(session, createMemoryHistory())
  router.push(path)
  await router.isReady()
  render(App, {
    global: {
      plugins: [
        session,
        router,
        createAppI18n(locale),
        createAppTheme('light'),
        createServerAddress(),
        createWorkflowStore(),
      ],
    },
  })
  return router
}

export const signedIn = { email: 'ada@example.com' }
