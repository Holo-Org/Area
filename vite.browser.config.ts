import { defineConfig, type Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
import solid from 'vite-plugin-solid'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { appendFileSync, mkdirSync, writeFileSync } from 'node:fs'
import { resolve } from 'node:path'

// Dev server for the real-browser check. `?csp=1` adds a CSP header with no 'unsafe-inline' and no
// 'unsafe-eval' (the shape ticket #39 asks for; NOT the policy the team will ship). POST /report
// appends what the page measured to evidence/browser.txt.
function report(): Plugin {
  const file = resolve('evidence/browser.txt')
  return {
    name: 'report',
    configureServer(server) {
      mkdirSync(resolve('evidence'), { recursive: true })
      writeFileSync(file, 'REAL BROWSER (Vite dev server, pages in browser-check/)\n\n')
      server.middlewares.use((req, res, next) => {
        if (req.url === '/report' && req.method === 'POST') {
          let body = ''
          req.on('data', (c) => (body += c))
          req.on('end', () => { appendFileSync(file, body + '\n\n'); res.end('ok') })
          return
        }
        if (req.url?.includes('csp=1') || req.headers.referer?.includes('csp=1')) {
          res.setHeader('Content-Security-Policy', "default-src 'self'; script-src 'self'; connect-src 'self' ws:; style-src 'self' 'unsafe-inline'")
        }
        next()
      })
    },
  }
}

export default defineConfig({
  root: 'browser-check',
  plugins: [vue(), solid(), svelte({ compilerOptions: { dev: true } }), report()],
  server: { port: 5199, strictPort: true, fs: { allow: ['..'] } },
})
