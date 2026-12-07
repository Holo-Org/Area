import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import solid from 'vite-plugin-solid'
import { svelte } from '@sveltejs/vite-plugin-svelte'

export default defineConfig({
  plugins: [vue(), solid({ ssr: true }), svelte({ compilerOptions: { dev: true } })],
  test: {
    environment: 'node',
    include: ['test/ssr.test.ts', 'test/compile.test.ts'],
  },
})
