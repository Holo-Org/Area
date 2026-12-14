import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, screen, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import { ACCOUNT_STORAGE_KEY, createAppSession, SESSION_STORAGE_KEY } from '@/session'
import { CODE, fakeServer } from './fakeServer'
import { renderAt, signedIn } from './renderApp'

const platform = vi.hoisted(() => ({ native: false }))
vi.mock('@/platform', () => ({ isNativeApp: () => platform.native }))

const PASSWORD = 'correct horse battery staple'

describe('the session', () => {
  beforeEach(() => sessionStorage.clear())

  it('keeps the token and the account in sessionStorage, and clears them on sign-out', async () => {
    const server = fakeServer()
    server.add('ada', 'ada@example.com', PASSWORD)
    const session = createAppSession(server.connect)
    expect(await session.signIn('ada@example.com', PASSWORD)).toMatchObject({ kind: 'signedIn' })
    expect(sessionStorage.getItem(SESSION_STORAGE_KEY)).toMatch(/^token-ada/)
    expect(createAppSession(server.connect).account.value?.username).toBe('ada')
    await session.signOut()
    expect(sessionStorage.getItem(SESSION_STORAGE_KEY)).toBeNull()
    expect(sessionStorage.getItem(ACCOUNT_STORAGE_KEY)).toBeNull()
    expect(server.calls[server.calls.length - 1]).toMatchObject({
      operation: 'SignOut',
      token: expect.stringMatching(/^token-ada/),
    })
  })

  it('ends when the server no longer knows the token', async () => {
    const server = fakeServer()
    server.add('ada', 'ada@example.com', PASSWORD, false)
    const session = createAppSession(server.connect)
    await session.signIn('ada', PASSWORD)
    const ended = vi.fn()
    session.onEnded(ended)
    server.revokeAll()
    await expect(session.confirmEmail(CODE)).rejects.toMatchObject({ kind: 'unauthenticated' })
    expect(session.isSignedIn.value).toBe(false)
    expect(ended).toHaveBeenCalledTimes(1)
  })
})

describe('the account screens', () => {
  beforeEach(() => {
    localStorage.clear()
    sessionStorage.clear()
    platform.native = false
  })
  afterEach(cleanup)

  async function fillSignUp(username: string, email: string, password: string) {
    await userEvent.type(await screen.findByLabelText('Username'), username)
    await userEvent.type(screen.getByLabelText('Email address'), email)
    await userEvent.type(screen.getByLabelText('Password'), password)
    await userEvent.click(screen.getByRole('button', { name: 'Sign up' }))
  }

  it('signs up, confirms the address with the mailed code, then reaches the builder', async () => {
    const server = fakeServer()
    const router = await renderAt('/login?mode=signup', { server })
    await fillSignUp('ada', 'ada@example.com', PASSWORD)

    expect(
      await screen.findByRole('heading', { level: 1, name: 'Confirm your email address' }),
    ).toBeTruthy()
    expect(
      screen.getByText('A 6-digit code was sent to ada@example.com. Type it below.'),
    ).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Profile' })).toBeTruthy()

    await userEvent.type(screen.getByLabelText('Code'), '000000')
    await userEvent.click(screen.getByRole('button', { name: 'Confirm' }))
    const wrong = await screen.findByText('This code is wrong. 3 attempts left.', {
      selector: 'button',
    })
    expect(document.activeElement).toBe(wrong.closest('[role="alert"]'))

    await userEvent.clear(screen.getByLabelText('Code'))
    await userEvent.type(screen.getByLabelText('Code'), CODE)
    await userEvent.click(screen.getByRole('button', { name: 'Confirm' }))
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('home'))

    await userEvent.click(await screen.findByRole('link', { name: 'New workflow' }))
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('builder'))
  })

  it('keeps an unconfirmed account away from the builder', async () => {
    const router = await renderAt('/workflows/new', { ...signedIn, confirmed: false })
    expect(router.currentRoute.value.name).toBe('confirm')
    cleanup()
    await renderAt('/', { ...signedIn, confirmed: false })
    expect(screen.getByText(/Confirm your email address to build workflows/)).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'New workflow' })).toBeNull()
  })

  it('sends a new code on request', async () => {
    await renderAt('/confirm', { ...signedIn, confirmed: false })
    await userEvent.click(await screen.findByRole('button', { name: 'Send a new code' }))
    expect(await screen.findByText(/A new code was sent to ada@example.com/)).toBeTruthy()
  })

  it('logs out to sign up again with another address', async () => {
    const router = await renderAt('/confirm', { ...signedIn, confirmed: false })
    await userEvent.click(
      await screen.findByRole('button', { name: 'Log out and sign up again with the right one' }),
    )
    await vi.waitFor(() => expect(router.currentRoute.value.query.mode).toBe('signup'))
    expect(sessionStorage.getItem(SESSION_STORAGE_KEY)).toBeNull()
  })

  it('logs in with a username or a confirmed address', async () => {
    const server = fakeServer()
    server.add('ada', 'ada@example.com', PASSWORD)
    const router = await renderAt('/login?mode=login', { server })
    await userEvent.type(
      await screen.findByLabelText('Username or email address'),
      'ada@example.com',
    )
    await userEvent.type(screen.getByLabelText('Password'), PASSWORD)
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('home'))
    expect(screen.getByRole('link', { name: 'Profile' })).toBeTruthy()
  })

  it('says when the username or address and the password do not match', async () => {
    const router = await renderAt('/login?mode=login')
    await userEvent.type(await screen.findByLabelText('Username or email address'), 'ada')
    await userEvent.type(screen.getByLabelText('Password'), 'short')
    expect(screen.queryByRole('list')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    const summary = await screen.findByRole('alert')
    expect(within(summary).getByText(/do not match/)).toBeTruthy()
    expect(screen.getByLabelText('Password').getAttribute('aria-invalid')).toBe('true')
    expect(router.currentRoute.value.name).toBe('login')
  })

  it('checks the fields before asking the server', async () => {
    const server = fakeServer()
    await renderAt('/login?mode=signup', { server })
    await fillSignUp('a', 'not-an-email', 'Mixed Case 1!')
    const summary = await screen.findByRole('alert')
    expect(within(summary).getAllByRole('button')).toHaveLength(3)
    expect(server.calls).toEqual([])
  })

  it('shows what the server refused under the field', async () => {
    const server = fakeServer()
    server.add('ada', 'other@example.com', PASSWORD)
    await renderAt('/login?mode=signup', { server })
    await fillSignUp('ada', 'ada@example.com', PASSWORD)
    expect(
      await screen.findByText('This username is taken. Choose another one.', {
        selector: '.field-error, p',
      }),
    ).toBeTruthy()
    expect(screen.getByLabelText('Username').getAttribute('aria-invalid')).toBe('true')

    await userEvent.clear(screen.getByLabelText('Username'))
    await userEvent.type(screen.getByLabelText('Username'), 'grace')
    await userEvent.clear(screen.getByLabelText('Password'))
    await userEvent.type(screen.getByLabelText('Password'), 'my password is long')
    await userEvent.click(screen.getByRole('button', { name: 'Sign up' }))
    expect(
      await screen.findByText('This password is too common. Choose another one.', {
        selector: 'p',
      }),
    ).toBeTruthy()
  })

  it('says when the server cannot be reached', async () => {
    const server = fakeServer()
    server.setDown(true)
    await renderAt('/login?mode=login', { server })
    await userEvent.type(await screen.findByLabelText('Username or email address'), 'ada')
    await userEvent.type(screen.getByLabelText('Password'), PASSWORD)
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    expect(await screen.findByText(/The server cannot be reached/, { selector: 'p' })).toBeTruthy()
  })

  it('asks to log in again when the session ends, then returns to the same page', async () => {
    const server = fakeServer()
    const router = await renderAt('/confirm', { ...signedIn, confirmed: false, server })
    server.revokeAll()
    await userEvent.click(await screen.findByRole('button', { name: 'Send a new code' }))

    await screen.findByRole('heading', { level: 1, name: 'Log in' })
    expect(router.currentRoute.value.query).toMatchObject({ from: '/confirm', ended: '1' })
    expect(screen.getByText(/Your session has ended/)).toBeTruthy()
    expect(sessionStorage.getItem(SESSION_STORAGE_KEY)).toBeNull()

    await userEvent.type(screen.getByLabelText('Username or email address'), 'ada')
    await userEvent.type(screen.getByLabelText('Password'), 'a long enough password')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/confirm'))
  })

  it('sends a signed-out visitor to log in, then to the page asked for', async () => {
    const server = fakeServer()
    server.add('ada', 'ada@example.com', PASSWORD)
    const router = await renderAt('/profile', { server })
    expect(router.currentRoute.value.query).toMatchObject({ from: '/profile' })
    await userEvent.type(await screen.findByLabelText('Username or email address'), 'ada')
    await userEvent.type(screen.getByLabelText('Password'), PASSWORD)
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('profile'))
  })

  it('never returns to another site after logging in', async () => {
    const server = fakeServer()
    server.add('ada', 'ada@example.com', PASSWORD)
    const router = await renderAt('/login?mode=login&from=//evil.example', { server })
    await userEvent.type(await screen.findByLabelText('Username or email address'), 'ada')
    await userEvent.type(screen.getByLabelText('Password'), PASSWORD)
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('home'))
  })

  it('refuses an email address the browser would refuse', async () => {
    const server = fakeServer()
    await renderAt('/login?mode=signup', { server })
    await fillSignUp('ada', 'ada@example,com', PASSWORD)
    expect(screen.getByRole('alert').textContent).toContain('Enter an email address like')
    expect(server.calls).toEqual([])
  })

  it('keeps the error summary as it was at submit while the fields change', async () => {
    await renderAt('/login?mode=login')
    await userEvent.click(await screen.findByRole('button', { name: 'Log in' }))
    const before = screen.getByRole('alert').textContent
    await userEvent.type(screen.getByLabelText('Username or email address'), 'a')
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

  it('reads in French', async () => {
    await renderAt('/login?mode=signup', { locale: 'fr' })
    expect(await screen.findByLabelText('Nom d’utilisateur')).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: "S'inscrire" }))
    expect(
      await screen.findByText('Saisissez un nom d’utilisateur.', { selector: 'button' }),
    ).toBeTruthy()
  })
})
