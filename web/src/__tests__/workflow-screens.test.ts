import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, screen, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import axe from 'axe-core'
import type { Draft } from '@/builder/model'
import { toInput } from '@/workflows/convert'
import { POLL_INTERVAL_MS } from '@/workflows/usePolling'
import { RUNS_PAGE } from '@/workflows/useRuns'
import { fakeServer, type FakeServer } from './fakeServer'
import { renderAt as renderApp, signedIn } from './renderApp'

let server: FakeServer

async function renderAt(path: string, locale: 'en' | 'fr' = 'en') {
  const router = await renderApp(path, { locale, server, ...signedIn })
  return { router, container: router.container }
}

function reviews(): Draft {
  return {
    trigger: {
      id: 'step-1',
      component: 'github.review_requested',
      settings: { repository: 'holo/area' },
    },
    reactions: [
      {
        id: 'step-2',
        component: 'todoist.create_task',
        settings: { content: 'Review {{ trigger.pr_title }}' },
      },
    ],
    condition: {
      id: 'step-3',
      connective: 'all',
      comparisons: [
        { keyPath: '{{ trigger.pr_title }}', comparison: 'text.contains', value: 'urgent' },
      ],
      then: [
        {
          id: 'step-4',
          component: 'discord.post_message',
          settings: { channel: 'reviews', message: '{{ node_2.task_url }}' },
        },
      ],
      else: [],
    },
  }
}

function seed(enabled = false) {
  if (!server.account(signedIn.email)) server.add('ada', signedIn.email, 'a long enough password')
  return server.addWorkflow(signedIn.email, toInput('Urgent reviews', reviews()), enabled)
}

async function renderHistory(id: string, locale: 'en' | 'fr' = 'en') {
  const rendered = await renderAt(`/workflows/${id}`, locale)
  await screen.findByRole('heading', { level: 1 })
  return rendered
}

const stopped = {
  status: 'STOPPED',
  branch: 'THEN',
  problem: { __typename: 'RunProblem', node: 'node_3', missing: 'node_2.task_url' },
  nodes: [
    ['node_2', 'todoist.create_task', null, 'DONE'],
    ['node_3', 'discord.post_message', 'THEN', 'STOPPED'],
    ['node_4', 'discord.post_message', 'THEN', 'NOT_REACHED'],
    ['node_3', 'todoist.create_task', 'ELSE', 'SKIPPED'],
  ].map(([name, component, branch, state]) => ({
    __typename: 'RunNode',
    name,
    component,
    branch,
    state,
  })),
  condition: {
    __typename: 'RunCondition',
    connective: 'ANY',
    holds: true,
    comparisons: [
      ['{{ trigger.pr_title }}', 'text.contains', true],
      ['{{ trigger.pr_url }}', 'any.is_absent', false],
    ].map(([keyPath, comparison, holds]) => ({
      __typename: 'RunComparison',
      keyPath,
      comparison,
      holds,
    })),
  },
} as Parameters<FakeServer['addRun']>[1]

async function violations(container: Element) {
  const result = await axe.run(container, { rules: { 'color-contrast': { enabled: false } } })
  return result.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(' | ')}`)
}

describe('the workflow screens', () => {
  beforeEach(() => {
    localStorage.clear()
    sessionStorage.clear()
    server = fakeServer()
  })
  afterEach(() => {
    cleanup()
    vi.useRealTimers()
  })

  it('says there is no workflow yet', async () => {
    await renderAt('/')
    expect(await screen.findByText('No workflow yet.')).toBeTruthy()
    expect(screen.getByRole('link', { name: 'New workflow' })).toBeTruthy()
  })

  it('saves a new workflow, off, once it has a name and nothing to fix', async () => {
    const { router } = await renderAt('/workflows/new')
    const user = userEvent.setup()
    await user.click(await screen.findByRole('button', { name: 'Save the workflow' }))
    expect(screen.getByText('Give the workflow a name')).toBeTruthy()
    expect(document.activeElement).toBe(screen.getByLabelText('Name'))

    await user.type(screen.getByLabelText('Name'), 'Reviews')
    await user.click(screen.getByRole('button', { name: 'Save the workflow' }))
    const problem = screen.getByText(/cannot be saved yet: 2 problems/)
    expect(document.activeElement).toBe(problem)

    await user.click(screen.getByRole('button', { name: /^trigger/ }))
    await user.selectOptions(
      screen.getByLabelText('Action'),
      'GitHub · Review requested on a pull request',
    )
    await user.type(screen.getByLabelText(/^Repository/), 'holo/area')
    await user.click(screen.getByRole('button', { name: 'Add a step after trigger' }))
    const reaction = screen.queryByRole('button', { name: 'Reaction' })
    if (reaction) await user.click(reaction)
    await user.selectOptions(screen.getByLabelText('Reaction'), 'Todoist · Create a task')
    await user.type(screen.getByLabelText(/^Task/), 'Review')
    await user.click(screen.getByRole('button', { name: 'Save the workflow' }))

    expect(router.currentRoute.value.name).toBe('home')
    await screen.findByRole('heading', { level: 2, name: 'Reviews' })
    expect(screen.getByRole('status').textContent).toBe(
      '“Reviews” is saved. It stays off until you turn it on.',
    )
    expect((screen.getByRole('checkbox', { name: 'On Reviews' }) as HTMLInputElement).checked).toBe(
      false,
    )
    expect(server.workflowsOf(signedIn.email).map((w) => w.name)).toEqual(['Reviews'])
  })

  it('saves a Discord reaction with the channel picked from the server', async () => {
    await renderAt('/workflows/new')
    const user = userEvent.setup()
    await user.type(await screen.findByLabelText('Name'), 'Reviews')
    await user.click(screen.getByRole('button', { name: /^trigger/ }))
    await user.selectOptions(
      screen.getByLabelText('Action'),
      'GitHub · Review requested on a pull request',
    )
    await user.type(screen.getByLabelText(/^Repository/), 'holo/area')
    await user.click(screen.getByRole('button', { name: 'Add a step after trigger' }))
    const reaction = screen.queryByRole('button', { name: 'Reaction' })
    if (reaction) await user.click(reaction)
    await user.selectOptions(screen.getByLabelText('Reaction'), 'Discord · Post a channel message')
    await user.click(screen.getByLabelText(/^Channel/))
    await user.click(await screen.findByRole('button', { name: '#reviews' }))
    await user.type(screen.getByLabelText(/^Message/), 'Review asked')
    await user.click(screen.getByRole('button', { name: 'Save the workflow' }))

    await screen.findByRole('heading', { level: 2, name: 'Reviews' })
    const [saved] = server.workflowsOf(signedIn.email)
    expect(saved?.reactions[0]?.settings).toEqual([
      { __typename: 'Setting', parameter: 'channel', value: '101', label: '#reviews' },
      { __typename: 'Setting', parameter: 'message', value: 'Review asked', label: null },
    ])
  })

  it('builds from the catalogue in the user’s language', async () => {
    await renderAt('/workflows/new', 'fr')
    await userEvent.click(await screen.findByRole('button', { name: /^trigger/ }))
    expect(
      screen.getByRole('option', { name: 'GitHub · Relecture demandée sur une pull request' }),
    ).toBeTruthy()
    expect(server.calls.find((call) => call.operation === 'Catalogue')?.variables).toEqual({
      locale: 'FR',
    })
  })

  it('says when the services cannot be loaded, and tries again', async () => {
    server.setDown(true)
    await renderAt('/workflows/new')
    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toContain('The services could not be loaded.')
    expect(screen.queryByRole('button', { name: 'Save the workflow' })).toBeNull()
    server.setDown(false)
    await userEvent.click(within(alert).getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('button', { name: 'Save the workflow' })).toBeTruthy()
  })

  it('lists a workflow with its steps, and turns it on and off', async () => {
    const id = seed()
    await renderAt('/')
    const card = await screen.findByRole('article')
    expect(
      await within(card).findByText('GitHub · Review requested on a pull request'),
    ).toBeTruthy()
    expect(within(card).getByText('{{ trigger.pr_title }} contains “urgent”')).toBeTruthy()
    expect(within(card).getByText('No run yet. Service not checked yet.')).toBeTruthy()
    const toggle = screen.getByRole('checkbox', { name: 'On Urgent reviews' }) as HTMLInputElement
    for (const on of [true, false]) {
      await userEvent.click(toggle)
      expect(toggle.checked).toBe(on)
      await vi.waitFor(() => expect(toggle.getAttribute('aria-disabled')).toBe('false'))
      expect(server.workflowsOf(signedIn.email)).toMatchObject([{ id, enabled: on }])
    }
  })

  it('ignores a second click while the first one is on its way', async () => {
    seed()
    await renderAt('/')
    const toggle = (await screen.findByRole('checkbox')) as HTMLInputElement
    const release = server.hold('SetWorkflowEnabled')
    await userEvent.click(toggle)
    await userEvent.click(toggle)
    expect(toggle.checked).toBe(true)
    release()
    await vi.waitFor(() => expect(toggle.getAttribute('aria-disabled')).toBe('false'))
    expect(server.calls.filter((c) => c.operation === 'SetWorkflowEnabled')).toHaveLength(1)
  })

  it('says what is missing before a workflow can be turned on', async () => {
    const id = seed()
    const { router } = await renderAt('/')
    const toggle = (await screen.findByRole('checkbox')) as HTMLInputElement
    server.refuseNext([
      { code: 'PARAMETER_REQUIRED', path: 'then[0].message', message: 'empty' },
      { code: 'SETTING_REFUSED', path: 'then[0].channel', message: 'no' },
    ])
    await userEvent.click(toggle)
    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toContain('“Urgent reviews” cannot be turned on yet:')
    expect(
      within(alert)
        .getAllByRole('listitem')
        .map((li) => li.textContent),
    ).toEqual([
      'node_3, “Message”: fill this setting in',
      'node_3, “Channel”: the service does not accept this value for your account',
    ])
    expect(toggle.checked).toBe(false)
    await userEvent.click(within(alert).getByRole('link', { name: 'Edit “Urgent reviews”' }))
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe(`/workflows/${id}/edit`))
  })

  it('shows the real state when a change does not reach the server', async () => {
    const id = seed(true)
    await renderAt('/')
    const toggle = (await screen.findByRole('checkbox')) as HTMLInputElement
    server.setDown(true)
    await userEvent.click(toggle)
    expect((await screen.findByRole('alert')).textContent).toMatch(
      /^“Urgent reviews” is still on\. The server cannot be reached/,
    )
    expect(toggle.checked).toBe(true)
    server.setDown(false)
    server.dropWorkflow(id)
    await userEvent.click(toggle)
    expect(await screen.findByText('“Urgent reviews” no longer exists on the server.')).toBeTruthy()
    expect(screen.queryByRole('article')).toBeNull()
  })

  it('shows how each workflow last ended', async () => {
    const id = seed(true)
    server.change(id, { lastCheckedAt: '2026-12-15T09:00:00Z' })
    await renderAt('/')
    expect(await screen.findByText(/^No run yet\. Service last checked .*15/)).toBeTruthy()
    cleanup()
    server.addRun(id, { branch: 'ELSE' })
    await renderAt('/')
    expect(await screen.findByText(/^Last run .*: Completed through “Otherwise”\.$/)).toBeTruthy()
  })

  it('opens a saved workflow for editing, and keeps its state', async () => {
    const id = seed(true)
    const { router } = await renderAt(`/workflows/${id}/edit`)
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Edit “Urgent reviews”' }),
    ).toBeTruthy()
    await screen.findByRole('button', { name: 'Save the workflow' })
    const name = screen.getByLabelText('Name')
    await userEvent.clear(name)
    await userEvent.type(name, 'Reviews')
    await userEvent.click(screen.getByRole('button', { name: 'Save the workflow' }))
    expect(await screen.findByText('“Reviews” is saved.')).toBeTruthy()
    expect(router.currentRoute.value.name).toBe('home')
    expect(server.workflowsOf(signedIn.email)).toMatchObject([
      { id, name: 'Reviews', enabled: true },
    ])
  })

  it('lists the rules the server refused, and leads to each step', async () => {
    const id = seed()
    await renderAt(`/workflows/${id}/edit`)
    await screen.findByRole('heading', { level: 1, name: 'Edit “Urgent reviews”' })
    await screen.findByRole('button', { name: 'Save the workflow' })
    server.refuseNext([
      { code: 'NAME_TOO_LONG', path: 'name', message: 'too long' },
      { code: 'LABEL_REQUIRED', path: 'then[0].channel', message: 'label' },
      { code: 'COMPARISON_KIND' as never, path: 'condition.comparisons[0]', message: 'kind' },
      { code: 'SOMETHING_NEW' as never, path: 'workflow', message: 'Something new is wrong' },
    ])
    await userEvent.click(screen.getByRole('button', { name: 'Save the workflow' }))
    const summary = await screen.findByRole('alert')
    expect(document.activeElement).toBe(summary)
    expect(summary.textContent).toContain('Fix these 3 problems and save again')
    const links = within(summary)
      .getAllByRole('button')
      .map((b) => b.textContent?.trim())
    expect(links).toEqual([
      'node_3, “Channel”: choose this value from the list',
      'condition, comparison 1: choose a comparison for this value',
      'Something new is wrong',
    ])
    expect(screen.getByText('A name holds at most 100 characters')).toBeTruthy()
    await userEvent.click(within(summary).getAllByRole('button')[0]!)
    expect(document.activeElement?.getAttribute('data-step-id')).toBe('step-4')
  })

  it('says when the workflow could not be saved', async () => {
    const id = seed()
    await renderAt(`/workflows/${id}/edit`)
    await screen.findByRole('heading', { level: 1, name: 'Edit “Urgent reviews”' })
    await screen.findByRole('button', { name: 'Save the workflow' })
    server.setDown(true)
    await userEvent.click(screen.getByRole('button', { name: 'Save the workflow' }))
    expect(
      await screen.findByText(/^The workflow is not saved\. The server cannot be reached/),
    ).toBe(document.activeElement)
    server.setDown(false)
    server.dropWorkflow(id)
    await userEvent.click(screen.getByRole('button', { name: 'Save the workflow' }))
    expect(
      await screen.findByText(
        'This workflow no longer exists on the server, so it cannot be saved.',
      ),
    ).toBeTruthy()
  })

  it('says when the workflows cannot be loaded, and tries again', async () => {
    seed()
    server.setDown(true)
    await renderAt('/')
    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toContain('Your workflows could not be loaded.')
    server.setDown(false)
    await userEvent.click(within(alert).getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('article')).toBeTruthy()
  })

  it('deletes a workflow once the user confirms, and says so', async () => {
    seed()
    const { container } = await renderAt('/')
    const user = userEvent.setup()
    await user.click(await screen.findByRole('button', { name: 'Delete “Urgent reviews”' }))
    const question = screen.getByRole('group', {
      name: 'Delete “Urgent reviews” and its history for good?',
    })
    const keep = within(question).getByRole('button', { name: 'Keep it' })
    expect(document.activeElement).toBe(keep)
    expect(await violations(container)).toEqual([])
    await user.click(keep)
    const button = screen.getByRole('button', { name: 'Delete “Urgent reviews”' })
    expect(document.activeElement).toBe(button)
    expect(server.workflowsOf(signedIn.email)).toHaveLength(1)

    await user.click(button)
    server.setDown(true)
    await user.click(screen.getByRole('button', { name: 'Delete for good' }))
    expect(await screen.findByText(/^“Urgent reviews” is not deleted\./)).toBeTruthy()
    server.setDown(false)
    await user.click(screen.getByRole('button', { name: 'Delete for good' }))
    expect(await screen.findByText('“Urgent reviews” is deleted.')).toBeTruthy()
    expect(screen.getByText('No workflow yet.')).toBeTruthy()
    expect(server.workflowsOf(signedIn.email)).toEqual([])
  })

  it('says when a workflow does not exist', async () => {
    await renderAt('/workflows/nope')
    expect(
      await screen.findByRole('heading', { level: 1, name: 'This workflow does not exist' }),
    ).toBeTruthy()
    cleanup()
    await renderAt('/workflows/nope/edit')
    expect(
      await screen.findByRole('heading', { level: 1, name: 'This workflow does not exist' }),
    ).toBeTruthy()
  })

  describe('the history', () => {
    it('says why nothing has run', async () => {
      const id = seed()
      await renderHistory(id)
      expect(
        screen.getByText('This workflow is off: nothing starts a run until you turn it on.'),
      ).toBeTruthy()
      expect(await screen.findByText('No run yet.')).toBeTruthy()
      cleanup()
      server.change(id, { enabled: true, lastCheckedAt: '2026-12-15T09:00:00Z' })
      await renderHistory(id)
      expect(screen.getByText(/^Service last checked .*15/)).toBeTruthy()
    })

    it('shows why a run ended and what each step did', async () => {
      const id = seed(true)
      server.addRun(id, stopped)
      await renderHistory(id)
      const run = await screen.findByRole('article')
      expect(within(run).getByRole('heading', { level: 3, name: 'Stopped' })).toBeTruthy()
      expect(within(run).getByText('Stopped at node_3: node_2.task_url was missing.')).toBeTruthy()

      const steps = within(run).getByRole('button', { name: /^Steps of the run of .*2026/ })
      expect(steps.getAttribute('aria-expanded')).toBe('false')
      await userEvent.click(steps)
      await within(run).findByText('node_2 · Todoist · Create a task')
      expect(steps.getAttribute('aria-expanded')).toBe('true')
      const list = document.getElementById(steps.getAttribute('aria-controls')!)!
      expect([...list.querySelectorAll('.step')].map((step) => step.textContent)).toEqual([
        '✓node_2 · Todoist · Create a taskDone',
        '✓Condition · One of these had to hold{{ trigger.pr_title }} contains: holds' +
          '{{ trigger.pr_url }} is absent: does not hold',
        '■If true · node_3 · Discord · Post a channel messageStopped here: a value was missing',
        '·If true · node_4 · Discord · Post a channel messageNot reached',
        '–Otherwise · node_3 · Todoist · Create a taskSkipped: it is on the other branch',
      ])
    })

    it.each([
      [{ status: 'SUCCEEDED', branch: 'ELSE' }, 'Completed through “Otherwise”', ''],
      [{ status: 'SUCCEEDED' }, 'Completed', ''],
      [{ status: 'RUNNING' }, 'Running', ''],
      [
        { status: 'FAILED', problem: { __typename: 'RunProblem', node: 'node_2', missing: null } },
        'Failed',
        'Failed at node_2: the service did not do what was asked.',
      ],
      [
        { status: 'FAILED', problem: { __typename: 'RunProblem', node: null, missing: null } },
        'Failed',
        'The workflow changed before this run was over.',
      ],
    ] as const)('words the outcome %o', async (details, title, reason) => {
      const id = seed(true)
      server.addRun(id, details)
      await renderHistory(id)
      expect(await screen.findByRole('heading', { level: 3, name: title })).toBeTruthy()
      expect(document.querySelector('.problem')?.textContent ?? '').toBe(reason)
    })

    it('follows a run until it is over, and shows older ones when asked', async () => {
      vi.useFakeTimers({ shouldAdvanceTime: true })
      const user = userEvent.setup({ advanceTimers: (ms) => vi.advanceTimersByTime(ms) })
      const id = seed(true)
      for (let i = 0; i < RUNS_PAGE + 1; i++) server.addRun(id)
      const running = server.addRun(id, { status: 'RUNNING' })
      await renderHistory(id)
      await screen.findByRole('heading', { level: 3, name: 'Running' })
      expect(screen.getAllByRole('article')).toHaveLength(RUNS_PAGE)
      await user.click(screen.getAllByRole('button', { name: /^Steps of/ })[0]!)
      await vi.waitFor(() =>
        expect(server.calls.filter((c) => c.operation === 'Run')).toHaveLength(1),
      )

      server.setDown(true)
      await user.click(screen.getByRole('button', { name: 'Show older runs' }))
      const alert = await screen.findByRole('alert')
      expect(alert.textContent).toContain('The runs could not be loaded.')
      expect(screen.getAllByRole('article')).toHaveLength(RUNS_PAGE)
      server.setDown(false)
      await user.click(screen.getByRole('button', { name: 'Show older runs' }))
      await vi.waitFor(() => expect(screen.getAllByRole('article')).toHaveLength(RUNS_PAGE + 2))
      expect(screen.queryByRole('alert')).toBeNull()
      expect(screen.queryByRole('button', { name: 'Show older runs' })).toBeNull()

      server.finishRun(running, stopped!)
      server.addRun(id, { branch: 'THEN' })
      await vi.advanceTimersByTimeAsync(POLL_INTERVAL_MS)
      expect(await screen.findByText('Stopped here: a value was missing')).toBeTruthy()
      expect(screen.queryByRole('heading', { level: 3, name: 'Running' })).toBeNull()
      expect(screen.getAllByRole('article')).toHaveLength(RUNS_PAGE + 3)
      expect(
        within(screen.getAllByRole('article')[0]!).getByText('Completed through “If true”'),
      ).toBeTruthy()
    })

    it('says when the runs or the steps cannot be loaded, and tries again', async () => {
      const id = seed(true)
      server.addRun(id, stopped)
      await renderHistory(id)
      const steps = await screen.findByRole('button', { name: /^Steps of/ })
      server.setDown(true)
      await userEvent.click(steps)
      const alert = await screen.findByRole('alert')
      expect(alert.textContent).toContain('The steps could not be loaded.')
      server.setDown(false)
      await userEvent.click(within(alert).getByRole('button', { name: 'Try again' }))
      expect(await screen.findByText('Not reached')).toBeTruthy()
    })

    it('reads in French', async () => {
      const id = seed(true)
      server.addRun(id, { branch: 'ELSE' })
      await renderHistory(id, 'fr')
      expect(
        screen.getByRole('heading', { level: 1, name: 'Historique de « Urgent reviews »' }),
      ).toBeTruthy()
      expect(
        await screen.findByRole('heading', { level: 3, name: 'Terminée par « Sinon »' }),
      ).toBeTruthy()
    })
  })

  it.each(['en', 'fr'] as const)('has no axe violation on the list and history (%s)', async (l) => {
    const id = seed(true)
    const list = await renderAt('/', l)
    await screen.findByRole('article')
    expect(await violations(list.container)).toEqual([])
    cleanup()
    server.addRun(id, stopped)
    const history = await renderHistory(id, l)
    await userEvent.click(await screen.findByRole('button', { name: /^Steps|^Étapes/ }))
    await screen.findByText(/^node_2 ·/)
    expect(await violations(history.container)).toEqual([])
  })
})
