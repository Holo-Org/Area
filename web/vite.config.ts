import { fileURLToPath, URL } from 'node:url'

import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  // Where the development server forwards API calls: the Go server's default address unless
  // AREA_SERVER_URL says otherwise, from the shell or from a .env.local file.
  const env = loadEnv(mode, process.cwd(), 'AREA_')
  const server = env.AREA_SERVER_URL || 'http://127.0.0.1:8080'

  return {
    plugins: [vue(), vueDevTools()],
    // vue-i18n's compile-time flags: Composition API only, no devtools in production.
    define: {
      __VUE_I18N_FULL_INSTALL__: true,
      __VUE_I18N_LEGACY_API__: false,
      __INTLIFY_PROD_DEVTOOLS__: false,
    },
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },
    // The browser only ever talks to the Vite origin in development, so the server needs no CORS.
    server: {
      proxy: {
        '/graphql': { target: server, changeOrigin: true },
      },
    },
  }
})
