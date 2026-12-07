import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import solid from 'vite-plugin-solid'
import { svelte } from '@sveltejs/vite-plugin-svelte'

// jsdom, runScripts "dangerously" (vitest's default) so inline handlers and javascript: URLs can run.
export default defineConfig({
  plugins: [vue(), solid(), svelte({ compilerOptions: { dev: true } })],
  resolve: { conditions: ['browser'] },
  test: {
    environment: 'jsdom',
    include: ['test/client.test.ts', 'test/token.test.ts'],
    fileParallelism: false,
  },
})
