import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, screen, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import { LOCALE_STORAGE_KEY } from '@/i18n'
import { SERVER_ADDRESS_STORAGE_KEY } from '@/server'
import { SESSION_STORAGE_KEY } from '@/session'
import { THEME_STORAGE_KEY } from '@/theme'
import { renderAt, signedIn } from './renderApp'

const platform = vi.hoisted(() => ({ native: false }))
vi.mock('@/platform', () => ({ isNativeApp: () => platform.native }))

describe('App', () => {
  beforeEach(() => {
    localStorage.clear()
    sessionStorage.clear()
    platform.native = false
  })
  afterEach(cleanup)

  it('skips to the main content from the first link', async () => {
    await renderAt('/')
    await userEvent.tab()
    const skip = screen.getByRole('link', { name: 'Skip to the main content' })
    expect(document.activeElement).toBe(skip)

    await userEvent.keyboard('{Enter}')
    expect(document.activeElement).toBe(screen.getByRole('main'))
  })

  it('moves the focus to the new page heading and names the tab after it', async () => {
    await renderAt('/')
    await vi.waitFor(() => expect(document.title).toBe('Your workflows · AREA'))

    await userEvent.click(screen.getByRole('link', { name: 'Options' }))
    const heading = await screen.findByRole('heading', { level: 1, name: 'Options' })
    await vi.waitFor(() => expect(document.activeElement).toBe(heading))
    expect(document.title).toBe('Options · AREA')
  })

  it('renames the tab when the language changes', async () => {
    await renderAt('/login?mode=login')
    await vi.waitFor(() => expect(document.title).toBe('Log in · AREA'))
    await userEvent.click(screen.getByRole('button', { name: 'Français' }))
    await vi.waitFor(() => expect(document.title).toBe('Se connecter · AREA'))
  })

  it('shows the home page at /', async () => {
    await renderAt('/')
    expect(screen.getByRole('heading', { level: 1, name: 'Your workflows' })).toBeTruthy()
  })

  it('offers sign-up and log-in instead of the profile when signed out', async () => {
    await renderAt('/')
    expect(screen.getByRole('link', { name: 'Sign up' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Log in' })).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Profile' })).toBeNull()
  })

  it('opens the login page in log-in or sign-up mode', async () => {
    await renderAt('/')
    await userEvent.click(screen.getByRole('link', { name: 'Log in' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Log in' })).toBeTruthy()

    await userEvent.click(within(screen.getByRole('banner')).getByRole('link', { name: 'Sign up' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Create an account' })).toBeTruthy()
  })

  it('signs in with any email and password, then shows the profile icon', async () => {
    const router = await renderAt('/login?mode=signup')
    await userEvent.type(await screen.findByLabelText('Email address'), 'ada@example.com')
    await userEvent.type(screen.getByLabelText('Password'), 'correct horse battery')
    await userEvent.click(screen.getByRole('button', { name: 'Sign up' }))

    expect(await screen.findByRole('link', { name: 'Profile' })).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Log in' })).toBeNull()
    expect(router.currentRoute.value.name).toBe('home')
    expect(sessionStorage.getItem(SESSION_STORAGE_KEY)).toBe('ada@example.com')
  })

  it('refuses a sign-up password that breaks a rule, and says which', async () => {
    const router = await renderAt('/login?mode=signup')
    await userEvent.type(await screen.findByLabelText('Email address'), 'ada@example.com')
    await userEvent.type(screen.getByLabelText('Password'), 'Short But Mixed1')

    const rules = within(screen.getByRole('list')).getAllByRole('listitem')
    expect(rules.map((rule) => rule.className)).toEqual(['met', 'met'])

    await userEvent.clear(screen.getByLabelText('Password'))
    await userEvent.type(screen.getByLabelText('Password'), 'Mixed Case 1!')
    expect(rules.map((rule) => rule.className)).toEqual(['unmet', 'met'])
    expect(rules[0]!.textContent).toContain('At least 15 characters')
    expect(rules[0]!.textContent).toContain('missing')
    expect(rules[1]!.textContent).toContain('At most 128 characters')

    await userEvent.click(screen.getByRole('button', { name: 'Sign up' }))
    expect(router.currentRoute.value.name).toBe('login')
    expect(sessionStorage.getItem(SESSION_STORAGE_KEY)).toBeNull()
  })

  it('does not apply the password rules when logging in', async () => {
    const router = await renderAt('/login?mode=login')
    await userEvent.type(await screen.findByLabelText('Email address'), 'ada@example.com')
    await userEvent.type(screen.getByLabelText('Password'), 'short')
    expect(screen.queryByRole('list')).toBeNull()

    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('home'))
  })

  it('does not sign in without a valid email and a password', async () => {
    const router = await renderAt('/login?mode=login')
    await userEvent.type(await screen.findByLabelText('Email address'), 'not-an-email')
    await userEvent.type(screen.getByLabelText('Password'), 'anything')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))

    expect(router.currentRoute.value.name).toBe('login')
    expect(sessionStorage.getItem(SESSION_STORAGE_KEY)).toBeNull()
  })

  it('refuses an email address the browser would refuse', async () => {
    const router = await renderAt('/login?mode=login')
    await userEvent.type(await screen.findByLabelText('Email address'), 'ada@example,com')
    await userEvent.type(screen.getByLabelText('Password'), 'anything')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))

    expect(screen.getByRole('alert').textContent).toContain('Enter an email address like')
    expect(router.currentRoute.value.name).toBe('login')
  })

  it('keeps the error summary as it was at submit while the fields change', async () => {
    await renderAt('/login?mode=login')
    await userEvent.click(await screen.findByRole('button', { name: 'Log in' }))
    const before = screen.getByRole('alert').textContent

    await userEvent.type(screen.getByLabelText('Email address'), 'a')
    expect(screen.getByRole('alert').textContent).toBe(before)
  })

  it('forgets the errors of one mode when switching to the other', async () => {
    await renderAt('/login?mode=login')
    await userEvent.click(await screen.findByRole('button', { name: 'Log in' }))
    expect(screen.getByRole('alert')).toBeTruthy()

    await userEvent.click(within(screen.getByRole('main')).getByRole('link', { name: 'Sign up' }))
    const heading = await screen.findByRole('heading', { level: 1, name: 'Create an account' })
    expect(screen.queryByRole('alert')).toBeNull()
    expect(screen.getByLabelText('Email address').getAttribute('aria-invalid')).toBeNull()
    await vi.waitFor(() => expect(document.activeElement).toBe(heading))
  })

  it('sends a signed-out visitor from /profile to the login page', async () => {
    const router = await renderAt('/profile')
    expect(router.currentRoute.value.name).toBe('login')
  })

  it('shows the profile page at /profile when signed in', async () => {
    await renderAt('/profile', signedIn)
    expect(await screen.findByRole('heading', { level: 1, name: 'Your profile' })).toBeTruthy()
    expect(screen.getByText('Signed in as ada@example.com')).toBeTruthy()
  })

  it('disconnects from the profile page', async () => {
    const router = await renderAt('/profile', signedIn)
    await userEvent.click(await screen.findByRole('button', { name: 'Disconnect' }))

    expect(await screen.findByRole('link', { name: 'Log in' })).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Profile' })).toBeNull()
    expect(router.currentRoute.value.name).toBe('home')
    expect(sessionStorage.getItem(SESSION_STORAGE_KEY)).toBeNull()
  })

  it('reaches the profile page from the navigation', async () => {
    await renderAt('/', signedIn)
    await userEvent.click(screen.getByRole('link', { name: 'Profile' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Your profile' })).toBeTruthy()
  })

  it('goes back home from the profile page with the logo', async () => {
    await renderAt('/profile', signedIn)
    await userEvent.click(await screen.findByRole('link', { name: 'AREA, home page' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Your workflows' })).toBeTruthy()
  })

  it('lists GitHub, Discord and Todoist as not connected on the profile page', async () => {
    await renderAt('/profile', signedIn)
    const rows = within(await screen.findByRole('list')).getAllByRole('listitem')

    expect(rows).toHaveLength(3)
    ;['GitHub', 'Discord', 'Todoist'].forEach((service, index) => {
      const row = within(rows[index]!)
      expect(row.getByText(service)).toBeTruthy()
      expect(row.getByText('Not connected')).toBeTruthy()
      expect(row.getByRole('button', { name: `Connect ${service}` })).toBeTruthy()
    })
  })

  it('has a connect button per service that changes nothing yet', async () => {
    await renderAt('/profile', signedIn)
    await userEvent.click(await screen.findByRole('button', { name: 'Connect GitHub' }))

    expect(screen.getByRole('button', { name: 'Connect Discord' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Connect Todoist' })).toBeTruthy()
    expect(screen.getAllByText('Not connected')).toHaveLength(3)
  })

  it('opens the options page from the gear', async () => {
    await renderAt('/')
    await userEvent.click(screen.getByRole('link', { name: 'Options' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Options' })).toBeTruthy()
  })

  it('switches to dark mode and back, and remembers the choice', async () => {
    await renderAt('/options')
    expect(document.documentElement.dataset.theme).toBe('light')

    await userEvent.click(await screen.findByRole('radio', { name: 'Dark' }))
    expect(document.documentElement.dataset.theme).toBe('dark')
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark')

    await userEvent.click(screen.getByRole('radio', { name: 'Light' }))
    expect(document.documentElement.dataset.theme).toBe('light')
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('light')
  })

  it('goes back home from the options page with the logo', async () => {
    await renderAt('/options')
    await userEvent.click(await screen.findByRole('link', { name: 'AREA, home page' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Your workflows' })).toBeTruthy()
  })

  it('asks for the server address only in the Android app', async () => {
    await renderAt('/options')
    expect(screen.queryByLabelText('Server address')).toBeNull()
    cleanup()

    platform.native = true
    await renderAt('/options')
    expect(await screen.findByLabelText('Server address')).toBeTruthy()
    expect(screen.getByText('No server set yet.')).toBeTruthy()
  })

  it('keeps the server address for the next start', async () => {
    platform.native = true
    await renderAt('/options')
    await userEvent.type(await screen.findByLabelText('Server address'), 'http://10.0.2.2:8080/')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(screen.getByText('Server address saved.')).toBeTruthy()
    expect(localStorage.getItem(SERVER_ADDRESS_STORAGE_KEY)).toBe('http://10.0.2.2:8080')
    cleanup()

    await renderAt('/options')
    expect((screen.getByLabelText('Server address') as HTMLInputElement).value).toBe(
      'http://10.0.2.2:8080',
    )
    expect(screen.getByText('Current server: http://10.0.2.2:8080')).toBeTruthy()
  })

  it('refuses an address without http or https', async () => {
    platform.native = true
    await renderAt('/options')
    await userEvent.type(await screen.findByLabelText('Server address'), 'area.example.org')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    const field = screen.getByLabelText('Server address')
    expect(document.activeElement).toBe(field)
    expect(field.getAttribute('aria-invalid')).toBe('true')
    expect(document.getElementById(field.getAttribute('aria-describedby')!)!.textContent).toBe(
      'Start the address with https:// or http://.',
    )
    expect(localStorage.getItem(SERVER_ADDRESS_STORAGE_KEY)).toBeNull()
  })

  it('announces a refused address even when Enter is pressed in the field', async () => {
    platform.native = true
    await renderAt('/options')
    await userEvent.type(await screen.findByLabelText('Server address'), 'area.example.org{Enter}')

    await vi.waitFor(() =>
      expect(screen.getByRole('alert').textContent).toBe(
        'Start the address with https:// or http://.',
      ),
    )
  })

  it('warns about cleartext http outside loopback and private networks', async () => {
    platform.native = true
    await renderAt('/options')
    const input = await screen.findByLabelText('Server address')

    await userEvent.type(input, 'http://192.168.1.20:8080')
    expect(screen.queryByText(/travel unencrypted/)).toBeNull()

    await userEvent.clear(input)
    await userEvent.type(input, 'http://area.example.org')
    expect(screen.getByText(/travel unencrypted/).closest('[aria-live="polite"]')).toBeTruthy()

    await userEvent.clear(input)
    await userEvent.type(input, 'https://area.example.org')
    expect(screen.queryByText(/travel unencrypted/)).toBeNull()
  })

  it('shows the not-found page on an unknown path, with a way back', async () => {
    await renderAt('/no/such/page')
    expect(await screen.findByRole('heading', { level: 1, name: 'Page not found' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Back to the home page' }).getAttribute('href')).toBe(
      '/',
    )
  })

  it('follows the browser language until one is chosen, without saving it', async () => {
    await renderAt('/', { locale: 'fr' })
    expect(document.documentElement.lang).toBe('fr')
    expect(localStorage.getItem(LOCALE_STORAGE_KEY)).toBeNull()
  })

  it('switches to French, updates <html lang> and remembers the choice', async () => {
    await renderAt('/')
    await userEvent.click(screen.getByRole('button', { name: 'Français' }))

    expect(await screen.findByRole('heading', { level: 1, name: 'Vos workflows' })).toBeTruthy()
    expect(document.documentElement.lang).toBe('fr')
    expect(localStorage.getItem(LOCALE_STORAGE_KEY)).toBe('fr')
    expect(screen.getByRole('button', { name: 'Français' }).getAttribute('aria-pressed')).toBe(
      'true',
    )
  })

  it('switches back to English with the other flag', async () => {
    await renderAt('/', { locale: 'fr' })
    await userEvent.click(screen.getByRole('button', { name: 'English' }))

    expect(await screen.findByRole('heading', { level: 1, name: 'Your workflows' })).toBeTruthy()
    expect(document.documentElement.lang).toBe('en')
    expect(screen.getByRole('button', { name: 'English' }).getAttribute('aria-pressed')).toBe(
      'true',
    )
  })
})
