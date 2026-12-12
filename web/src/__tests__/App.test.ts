import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { cleanup, render, screen } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import { createMemoryHistory } from 'vue-router'
import App from '@/App.vue'
import { createAppI18n, LOCALE_STORAGE_KEY } from '@/i18n'
import { createAppRouter } from '@/router'

async function renderAt(path: string, locale: 'en' | 'fr' = 'en') {
  const router = createAppRouter(createMemoryHistory())
  router.push(path)
  await router.isReady()
  return render(App, { global: { plugins: [router, createAppI18n(locale)] } })
}

describe('App', () => {
  beforeEach(() => localStorage.clear())
  afterEach(cleanup)

  it('shows the home page at /', async () => {
    await renderAt('/')
    expect(screen.getByRole('heading', { level: 1, name: 'Your workflows' })).toBeTruthy()
  })

  it('shows the not-found page on an unknown path, with a way back', async () => {
    await renderAt('/no/such/page')
    expect(await screen.findByRole('heading', { level: 1, name: 'Page not found' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Back to the home page' }).getAttribute('href')).toBe(
      '/',
    )
  })

  it('switches to French, updates <html lang> and remembers the choice', async () => {
    await renderAt('/')
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Language' }), 'fr')

    expect(await screen.findByRole('heading', { level: 1, name: 'Vos workflows' })).toBeTruthy()
    expect(document.documentElement.lang).toBe('fr')
    expect(localStorage.getItem(LOCALE_STORAGE_KEY)).toBe('fr')
  })
})
