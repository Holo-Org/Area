import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, screen } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import axe from 'axe-core'
import { DRAFTS_STORAGE_KEY } from '@/workflows/keptDraft'
import { fakeServer, type FakeServer } from './fakeServer'
import { renderAt as renderApp, signedIn } from './renderApp'

const MINUTE = 60_000
const PASSWORD = 'a long enough password'

let server: FakeServer

function setup() {
  return userEvent.setup({ advanceTimers: (ms) => vi.advanceTimersByTime(ms) })
}

async function openBuilder(options: { locale?: 'en' | 'fr'; email?: string } = {}) {
  const router = await renderApp('/workflows/new', { server, ...signedIn, ...options })
  await screen.findByRole('button', { name: /^trigger|^déclencheur/ })
  return router
}

const pass = (minutes: number) => vi.advanceTimersByTimeAsync(minutes * MINUTE)
const asked = () => server.calls.filter((call) => call.operation === 'Me').length
const nameField = () => screen.getByLabelText('Name') as HTMLInputElement

describe('a session while the builder is open', () => {
  beforeEach(() => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    localStorage.clear()
    sessionStorage.clear()
    server = fakeServer()
  })
  afterEach(() => {
    cleanup()
    vi.useRealTimers()
  })

  it('counts editing as activity, with one request every 5 minutes at most', async () => {
    await openBuilder()
    const user = setup()
    await user.type(nameField(), 'Re')
    expect(asked()).toBe(1)

    await pass(5)
    await user.type(nameField(), 'views')
    expect(asked()).toBe(2)

    await pass(4)
    await user.type(nameField(), ' today')
    expect(asked()).toBe(2)
  })

  it('does not ask again at each key while the server is down', async () => {
    await openBuilder()
    const user = setup()
    server.setDown(true)
    await pass(6)
    await user.type(nameField(), 'Reviews')
    expect(asked()).toBe(2)
  })

  it('warns 5 minutes before an idle session ends, and lets the user stay', async () => {
    const { container } = await openBuilder()
    await pass(24)
    expect(screen.queryByRole('alert')).toBeNull()

    await pass(1.2)
    expect(screen.getByRole('alert').textContent).toMatch(/logged out at .* unless you go on/)
    vi.useRealTimers()
    const { violations } = await axe.run(container, {
      rules: { 'color-contrast': { enabled: false } },
    })
    expect(violations.map((v) => v.id)).toEqual([])
    await userEvent.click(screen.getByRole('button', { name: 'Stay logged in' }))
    await vi.waitFor(() => expect(asked()).toBe(2))
  })

  it('takes the warning away once the session is extended', async () => {
    await openBuilder()
    await pass(26)
    await setup().click(screen.getByRole('button', { name: 'Stay logged in' }))
    await vi.waitFor(() => expect(screen.queryByRole('alert')).toBeNull())
  })

  it('warns without offering to stay when the 2 hours are nearly over', async () => {
    await openBuilder({ locale: 'fr' })
    const user = setup()
    for (let worked = 0; worked < 115; worked += 5) {
      await pass(5)
      await user.type(screen.getByLabelText('Nom'), 'a')
    }
    await pass(1)
    expect(screen.getByRole('alert').textContent).toMatch(/déconnecté à .*reconnectez-vous/)
    expect(screen.queryByRole('button', { name: 'Rester connecté' })).toBeNull()
  })

  it('goes to the log-in page when the session ends, and gives the draft back', async () => {
    const router = await openBuilder()
    const user = setup()
    await user.type(nameField(), 'Reviews')
    await user.click(screen.getByRole('button', { name: 'Add a step after trigger' }))
    const reaction = screen.queryByRole('button', { name: 'Reaction' })
    if (reaction) await user.click(reaction)
    await user.selectOptions(screen.getByLabelText('Reaction'), 'Todoist · Create a task')
    await user.type(screen.getByLabelText(/^Task/), 'Look')
    server.revokeAll()
    await pass(31)
    await screen.findByText(/Your session has ended/)
    expect(router.currentRoute.value.name).toBe('login')

    await user.type(screen.getByLabelText('Username or email address'), signedIn.email)
    await user.type(screen.getByLabelText('Password'), PASSWORD)
    await user.click(screen.getByRole('button', { name: 'Log in' }))

    await screen.findByText('These are the changes you had not saved.')
    expect(router.currentRoute.value.name).toBe('builder')
    expect(nameField().value).toBe('Reviews')
    await user.click(await screen.findByRole('button', { name: /^node_2/ }))
    expect((screen.getByLabelText(/^Task/) as HTMLInputElement).value).toBe('Look')

    await user.click(screen.getByRole('button', { name: 'Discard them' }))
    expect(nameField().value).toBe('')
    expect(document.activeElement).toBe(nameField())
    expect(screen.queryByText('These are the changes you had not saved.')).toBeNull()
    expect(screen.queryByRole('button', { name: /^node_2/ })).toBeNull()
  })

  it('shows a draft to the account that wrote it only', async () => {
    await openBuilder()
    await setup().type(nameField(), 'Reviews')
    cleanup()
    await openBuilder({ email: 'bob@example.com' })
    expect(nameField().value).toBe('')
    cleanup()
    await openBuilder()
    expect(nameField().value).toBe('Reviews')
  })

  it('forgets every draft when the user logs out', async () => {
    await openBuilder()
    const user = setup()
    await user.type(nameField(), 'Reviews')
    expect(sessionStorage.getItem(DRAFTS_STORAGE_KEY)).toContain('Reviews')
    cleanup()
    await renderApp('/profile', { server, ...signedIn })
    await user.click(await screen.findByRole('button', { name: 'Disconnect' }))
    expect(sessionStorage.getItem(DRAFTS_STORAGE_KEY)).toBeNull()
  })
})
