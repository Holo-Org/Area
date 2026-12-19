import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { cleanup, screen, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import axe from 'axe-core'
import type { Draft } from '@/builder/model'
import { ENABLED_STORAGE_KEY } from '@/workflows'
import { toInput } from '@/workflows/convert'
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

function enabledInTab(): Record<string, boolean> {
  return JSON.parse(sessionStorage.getItem(ENABLED_STORAGE_KEY) ?? '{}')
}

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
  afterEach(cleanup)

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
    const toggle = screen.getByRole('checkbox', { name: 'On Urgent reviews' })
    await userEvent.click(toggle)
    expect(enabledInTab()[id]).toBe(true)
    await userEvent.click(toggle)
    expect(enabledInTab()[id]).toBe(false)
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

  it('deletes a workflow and says so', async () => {
    seed()
    await renderAt('/')
    await userEvent.click(await screen.findByRole('button', { name: 'Delete “Urgent reviews”' }))
    expect(screen.getByRole('status').textContent).toBe('“Urgent reviews” is deleted.')
    expect(screen.getByText('No workflow yet.')).toBeTruthy()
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
    it('runs only a workflow that is on', async () => {
      const id = seed()
      await renderHistory(id)
      expect(screen.getByText('No run yet. Service not checked yet.')).toBeTruthy()
      const run = screen.getByRole('button', { name: 'Run' }) as HTMLButtonElement
      expect(run.disabled).toBe(true)
      expect(run.getAttribute('aria-describedby')).toBe('run-disabled')
    })

    it('shows each run’s outcome, branch, steps and reason', async () => {
      const id = seed(true)
      await renderHistory(id)
      const user = userEvent.setup()
      const title = screen.getByLabelText('Pull request title')
      await user.clear(title)
      await user.type(title, 'URGENT fix')
      await user.click(screen.getByRole('button', { name: 'Run' }))
      expect(screen.getByRole('status').textContent).toBe('Run done: Completed through “If true”.')
      const completed = screen.getByRole('article')
      expect(within(completed).getByText(/contains “urgent”: holds/)).toBeTruthy()
      expect(
        within(completed).getByText('If true · node_3 · Discord · Post a channel message'),
      ).toBeTruthy()

      await user.selectOptions(
        screen.getByLabelText('Make a service fail at'),
        'node_2 · Todoist · Create a task',
      )
      await user.click(screen.getByRole('button', { name: 'Run' }))
      const failed = screen.getAllByRole('article')[0]!
      expect(within(failed).getByRole('heading', { level: 3, name: 'Failed' })).toBeTruthy()
      expect(
        within(failed).getByText('Failed at node_2: Todoist · Create a task returned an error.'),
      ).toBeTruthy()
      expect(failed.className).toContain('failed')
      expect(within(failed).getAllByText('Not reached')).toHaveLength(1)
      expect(within(failed).getByText('Not reached.')).toBeTruthy()
    })

    it('checks the service now', async () => {
      const id = seed(true)
      await renderHistory(id)
      await userEvent.click(screen.getByRole('button', { name: 'Check now' }))
      expect(screen.getByRole('status').textContent).toBe('Checked just now: nothing new.')
      expect(screen.getByText(/^No run yet\. Service last checked /)).toBeTruthy()
    })

    it('reads in French', async () => {
      const id = seed(true)
      await renderHistory(id, 'fr')
      expect(
        screen.getByRole('heading', { level: 1, name: 'Historique de « Urgent reviews »' }),
      ).toBeTruthy()
      await userEvent.click(screen.getByRole('button', { name: 'Exécuter' }))
      expect(screen.getByRole('heading', { level: 3, name: 'Terminée par « Sinon »' })).toBeTruthy()
    })
  })

  it.each(['en', 'fr'] as const)('has no axe violation on the list and history (%s)', async (l) => {
    const id = seed(true)
    const list = await renderAt('/', l)
    await screen.findByRole('article')
    expect(await violations(list.container)).toEqual([])
    cleanup()
    const history = await renderHistory(id, l)
    await userEvent.click(screen.getByRole('button', { name: l === 'fr' ? 'Exécuter' : 'Run' }))
    expect(await violations(history.container)).toEqual([])
  })
})
