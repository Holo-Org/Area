import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, screen, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import { toInput } from '@/workflows/convert'
import { fakeServer, type FakeServer } from './fakeServer'
import { renderAt, signedIn } from './renderApp'

vi.mock('@/platform', () => ({ isNativeApp: () => true }))

const PASSWORD = 'a long enough password'
let server: FakeServer

function seed() {
  return server.addWorkflow(
    signedIn.email,
    toInput('Reviews', {
      trigger: { id: 'step-1', component: 'github.review_requested', settings: {} },
      reactions: [{ id: 'step-2', component: 'todoist.create_task', settings: { content: '' } }],
      condition: null,
    }),
  )
}

async function logIn(login: string, password: string) {
  await userEvent.type(await screen.findByLabelText('Username or email address'), login)
  await userEvent.type(screen.getByLabelText('Password'), password)
  const form = document.querySelector('form')!
  await userEvent.click(within(form).getByRole('button', { name: 'Log in' }))
}

const toggle = async () => (await screen.findByRole('checkbox')) as HTMLInputElement

describe('the Android app', () => {
  beforeEach(() => {
    localStorage.clear()
    sessionStorage.clear()
    server = fakeServer()
    server.add('ada', signedIn.email, PASSWORD)
  })

  afterEach(cleanup)

  it('logs in, lists the workflows and turns one on', async () => {
    const id = seed()
    await renderAt('/login', { server })
    await logIn('ada', PASSWORD)
    expect(await screen.findByRole('heading', { level: 2, name: 'Reviews' })).toBeTruthy()
    await userEvent.click(await toggle())
    await vi.waitFor(() =>
      expect(server.workflowsOf(signedIn.email)).toMatchObject([{ id, enabled: true }]),
    )
    expect(screen.queryByRole('link', { name: 'Edit “Reviews”' })).toBeNull()
    expect(screen.queryByRole('link', { name: 'New workflow' })).toBeNull()
  })

  it('returns to the list after the session ends, with the toggle not applied', async () => {
    seed()
    const router = await renderAt('/', { server, ...signedIn })
    const box = await toggle()
    server.revokeAll()
    await userEvent.click(box)
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('login'))
    await logIn('ada', PASSWORD)
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/'))
    expect((await screen.findByRole('alert')).textContent).toBe(
      '“Reviews” is still off. Your session ended before the change was made.',
    )
    expect((await toggle()).checked).toBe(false)
    expect(server.workflowsOf(signedIn.email)).toMatchObject([{ enabled: false }])
    expect(server.calls.filter((c) => c.operation === 'SetWorkflowEnabled')).toHaveLength(1)
  })

  it('says nothing of an interrupted toggle to another account', async () => {
    seed()
    server.add('bob', 'bob@example.com', 'another long password')
    const router = await renderAt('/', { server, ...signedIn })
    const box = await toggle()
    server.revokeAll()
    await userEvent.click(box)
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('login'))
    await logIn('bob', 'another long password')
    expect(await screen.findByText(/^No workflow yet\./)).toBeTruthy()
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('says that workflows are built on the web', async () => {
    await renderAt('/', { server, ...signedIn })
    expect(
      await screen.findByText(/^No workflow yet\. Workflows are built on the web:/),
    ).toBeTruthy()
    cleanup()
    seed()
    await renderAt('/', { server, ...signedIn })
    const box = await toggle()
    server.refuseNext([
      { code: 'PARAMETER_REQUIRED', path: 'reactions[0].content', message: 'empty' },
    ])
    await userEvent.click(box)
    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toContain('Open AREA in a browser to edit it.')
    expect(within(alert).queryByRole('link')).toBeNull()
  })
})
