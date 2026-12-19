import { render } from '@testing-library/vue'
import { createMemoryHistory } from 'vue-router'
import App from '@/App.vue'
import { createAppI18n } from '@/i18n'
import { createAppRouter } from '@/router'
import { createServerAddress } from '@/server'
import { ACCOUNT_STORAGE_KEY, createAppSession, SESSION_STORAGE_KEY } from '@/session'
import { createAppTheme } from '@/theme'
import { createWorkflowStore } from '@/workflows'
import { createCatalogueStore } from '@/builder/useCatalogue'
import { fakeServer, type FakeServer } from './fakeServer'

export interface RenderOptions {
  locale?: 'en' | 'fr'
  email?: string
  confirmed?: boolean
  server?: FakeServer
}

export async function renderAt(
  path: string,
  { locale = 'en', email, confirmed = true, server = fakeServer() }: RenderOptions = {},
) {
  if (email) {
    const account =
      server.account(email) ??
      server.add(email.split('@')[0]!, email, 'a long enough password', confirmed)
    sessionStorage.setItem(SESSION_STORAGE_KEY, server.open(account))
    sessionStorage.setItem(
      ACCOUNT_STORAGE_KEY,
      JSON.stringify({ username: account.username, email, emailConfirmed: confirmed }),
    )
  }
  const session = createAppSession(server.connect)
  const router = createAppRouter(session, createMemoryHistory())
  router.push(path)
  await router.isReady()
  const view = render(App, {
    global: {
      plugins: [
        session,
        router,
        createAppI18n(locale),
        createAppTheme('light'),
        createServerAddress(),
        createWorkflowStore(session.api),
        createCatalogueStore(session.api),
      ],
    },
  })
  return Object.assign(router, { container: view.container })
}

export const signedIn = { email: 'ada@example.com' }
