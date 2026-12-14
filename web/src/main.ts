import './assets/main.css'

import { createApp } from 'vue'
import App from './App.vue'
import { createAppI18n } from './i18n'
import { createAppRouter } from './router'
import { createAppSession } from './session'
import { createAppTheme } from './theme'

const session = createAppSession()

createApp(App)
  .use(session)
  .use(createAppRouter(session))
  .use(createAppI18n())
  .use(createAppTheme())
  .mount('#app')
