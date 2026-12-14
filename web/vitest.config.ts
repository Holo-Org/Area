import { fileURLToPath } from 'node:url'
import { mergeConfig, defineConfig } from 'vitest/config'
import viteConfig from './vite.config.ts'

export default defineConfig((configEnv) =>
  mergeConfig(
    viteConfig(configEnv),
    defineConfig({
      server: {
        fs: {
          // Vite's defaults without **/.git/**: jj-vet runs the tests from a copy inside .git.
          deny: ['.env', '.env.*', '*.{crt,pem,key,p12,pfx,cer,der}', '.npmrc', '.yarnrc.yml'],
        },
      },
      test: {
        environment: 'jsdom',
        root: fileURLToPath(new URL('./', import.meta.url)),
      },
    }),
  ),
)
