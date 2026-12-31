import './assets/main.css'

import { createApp } from 'vue'
import App from './App.vue'
import { createAppApi } from './api'
import { createAppI18n } from './i18n'
import { isNativeApp, openKeystoreStorage } from './platform'
import { createAppRouter } from './router'
import { createServerAddress } from './server'
import { createAppSession } from './session'
import { createAppTheme } from './theme'
import { createWorkflowStore } from './workflows'
import { createCatalogueStore } from './builder/useCatalogue'

const server = createServerAddress()
const session = createAppSession(
  (auth) => createAppApi({ address: server.address, ...auth }),
  isNativeApp() ? await openKeystoreStorage() : sessionStorage,
)

createApp(App)
  .use(session)
  .use(session.api)
  .use(createAppRouter(session))
  .use(createAppI18n())
  .use(createAppTheme())
  .use(server)
  .use(createWorkflowStore(session))
  .use(createCatalogueStore(session.api))
  .mount('#app')

session.refresh().catch(() => undefined)
