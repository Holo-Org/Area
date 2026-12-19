import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, screen } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import axe from 'axe-core'
import type { Locale } from '@/i18n'
import { renderAt, signedIn } from './renderApp'

const platform = vi.hoisted(() => ({ native: false }))
vi.mock('@/platform', () => ({ isNativeApp: () => platform.native }))

interface Screen {
  name: string
  path: string
  signedIn?: boolean
  confirmed?: boolean
  native?: boolean
  act?: () => Promise<void>
}

const SCREENS: Screen[] = [
  { name: 'home, signed out', path: '/' },
  { name: 'home, signed in', path: '/', signedIn: true },
  { name: 'log-in', path: '/login?mode=login' },
  {
    name: 'sign-up, with its errors',
    path: '/login?mode=signup',
    act: async () => {
      await userEvent.click(screen.getByRole('button', { name: /Sign up|S'inscrire/ }))
    },
  },
  { name: 'profile', path: '/profile', signedIn: true },
  {
    name: 'confirmation, with a wrong code',
    path: '/confirm',
    signedIn: true,
    confirmed: false,
    act: async () => {
      await userEvent.type(screen.getByRole('textbox'), '000000')
      await userEvent.click(screen.getByRole('button', { name: /^(Confirm|Confirmer)$/ }))
      await screen.findByRole('alert')
    },
  },
  { name: 'options', path: '/options' },
  {
    name: 'options in the Android app, with a cleartext address',
    path: '/options',
    native: true,
    act: async () => {
      await userEvent.type(screen.getByRole('textbox'), 'http://203.0.113.5:8080')
    },
  },
  {
    name: 'workflow builder, with a condition',
    path: '/workflows/new',
    signedIn: true,
    act: async () => {
      const add = () => screen.getAllByRole('button', { name: /^(Add a step|Ajouter une étape)/ })
      await screen.findAllByRole('button', { name: /^(Add a step|Ajouter une étape)/ })
      await userEvent.click(add()[0]!)
      const reaction = screen.queryByRole('button', { name: /^(Reaction|Réaction)$/ })
      if (reaction) await userEvent.click(reaction)
      await userEvent.click(add()[1]!)
      await userEvent.click(screen.getByRole('button', { name: 'Condition' }))
      await userEvent.click(
        screen.getAllByRole('heading', { level: 3 })[0]!.querySelector('button')!,
      )
    },
  },
  { name: 'not found', path: '/no/such/page' },
]

async function violations() {
  const results = await axe.run(document.body, {
    rules: { 'color-contrast': { enabled: false } },
  })
  return results.violations.map((violation) => ({
    rule: violation.id,
    nodes: violation.nodes.map((node) => node.target.join(' ')),
  }))
}

describe.each<Locale>(['en', 'fr'])('accessibility in %s', (locale) => {
  beforeEach(() => {
    localStorage.clear()
    sessionStorage.clear()
    platform.native = false
  })
  afterEach(cleanup)

  it.each(SCREENS)('finds no axe violation on $name', async (page) => {
    platform.native = page.native ?? false
    await renderAt(page.path, {
      locale,
      ...(page.signedIn ? signedIn : {}),
      confirmed: page.confirmed ?? true,
    })
    await screen.findByRole('heading', { level: 1 })
    await page.act?.()

    expect(await violations()).toEqual([])
  })
})
