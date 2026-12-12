import './assets/main.css'

import { createApp } from 'vue'
import App from './App.vue'
import { createAppI18n } from './i18n'
import { createAppRouter } from './router'

createApp(App).use(createAppRouter()).use(createAppI18n()).mount('#app')
