import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { cleanup, render, screen, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import axe from 'axe-core'
import { createMemoryHistory } from 'vue-router'
import App from '@/App.vue'
import type { Draft } from '@/builder/model'
import { createAppI18n } from '@/i18n'
import { createAppRouter } from '@/router'
import { createServerAddress } from '@/server'
import { createAppSession, SESSION_STORAGE_KEY } from '@/session'
import { createAppTheme } from '@/theme'
import { createWorkflowStore } from '@/workflows'

async function renderAt(path: string, locale: 'en' | 'fr' = 'en') {
  sessionStorage.setItem(SESSION_STORAGE_KEY, 'ada@example.com')
  const session = createAppSession()
  const router = createAppRouter(session, createMemoryHistory())
  router.push(path)
  await router.isReady()
  const view = render(App, {
    global: {
      plugins: [
        session,
        router,
        createAppI18n(locale),
        createAppTheme('light'),
        createServerAddress(),
        createWorkflowStore(),
      ],
    },
  })
  return { router, ...view }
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
  const store = createWorkflowStore()
  const workflow = store.add('Urgent reviews', reviews())
  store.setEnabled(workflow.id, enabled)
  return workflow.id
}

async function violations(container: Element) {
  const result = await axe.run(container, { rules: { 'color-contrast': { enabled: false } } })
  return result.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(' | ')}`)
}

describe('the workflow screens', () => {
  beforeEach(() => {
    localStorage.clear()
    sessionStorage.clear()
  })
  afterEach(cleanup)

  it('says there is no workflow yet', async () => {
    await renderAt('/')
    expect(screen.getByText('No workflow yet.')).toBeTruthy()
    expect(screen.getByRole('link', { name: 'New workflow' })).toBeTruthy()
  })

  it('saves a new workflow, off, once it has a name and nothing to fix', async () => {
    const { router } = await renderAt('/workflows/new')
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Save the workflow' }))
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
  })

  it('lists a workflow with its steps, and turns it on and off', async () => {
    seed()
    await renderAt('/')
    const card = screen.getByRole('article')
    expect(within(card).getByText('GitHub · Review requested on a pull request')).toBeTruthy()
    expect(within(card).getByText('{{ trigger.pr_title }} contains “urgent”')).toBeTruthy()
    expect(within(card).getByText('No run yet. Service not checked yet.')).toBeTruthy()
    const toggle = screen.getByRole('checkbox', { name: 'On Urgent reviews' })
    await userEvent.click(toggle)
    expect(createWorkflowStore().list.value[0]!.enabled).toBe(true)
    await userEvent.click(toggle)
    expect(createWorkflowStore().list.value[0]!.enabled).toBe(false)
  })

  it('opens a saved workflow for editing, and keeps its state', async () => {
    const id = seed(true)
    const { router } = await renderAt(`/workflows/${id}/edit`)
    expect(screen.getByRole('heading', { level: 1, name: 'Edit “Urgent reviews”' })).toBeTruthy()
    const name = screen.getByLabelText('Name')
    await userEvent.clear(name)
    await userEvent.type(name, 'Reviews')
    await userEvent.click(screen.getByRole('button', { name: 'Save the workflow' }))
    expect(router.currentRoute.value.name).toBe('home')
    expect(createWorkflowStore().find(id)).toMatchObject({ name: 'Reviews', enabled: true })
    expect(await screen.findByText('“Reviews” is saved.')).toBeTruthy()
  })

  it('deletes a workflow and says so', async () => {
    seed()
    await renderAt('/')
    await userEvent.click(screen.getByRole('button', { name: 'Delete “Urgent reviews”' }))
    expect(screen.getByRole('status').textContent).toBe('“Urgent reviews” is deleted.')
    expect(screen.getByText('No workflow yet.')).toBeTruthy()
  })

  it('says when a workflow does not exist', async () => {
    await renderAt('/workflows/nope')
    expect(
      screen.getByRole('heading', { level: 1, name: 'This workflow does not exist' }),
    ).toBeTruthy()
    cleanup()
    await renderAt('/workflows/nope/edit')
    expect(
      screen.getByRole('heading', { level: 1, name: 'This workflow does not exist' }),
    ).toBeTruthy()
  })

  describe('the history', () => {
    it('runs only a workflow that is on', async () => {
      const id = seed()
      await renderAt(`/workflows/${id}`)
      expect(screen.getByText('No run yet. Service not checked yet.')).toBeTruthy()
      const run = screen.getByRole('button', { name: 'Run' }) as HTMLButtonElement
      expect(run.disabled).toBe(true)
      expect(run.getAttribute('aria-describedby')).toBe('run-disabled')
    })

    it('shows each run’s outcome, branch, steps and reason', async () => {
      const id = seed(true)
      await renderAt(`/workflows/${id}`)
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
      await renderAt(`/workflows/${id}`)
      await userEvent.click(screen.getByRole('button', { name: 'Check now' }))
      expect(screen.getByRole('status').textContent).toBe('Checked just now: nothing new.')
      expect(screen.getByText(/^No run yet\. Service last checked /)).toBeTruthy()
    })

    it('reads in French', async () => {
      const id = seed(true)
      await renderAt(`/workflows/${id}`, 'fr')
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
    expect(await violations(list.container)).toEqual([])
    cleanup()
    const history = await renderAt(`/workflows/${id}`, l)
    await userEvent.click(screen.getByRole('button', { name: l === 'fr' ? 'Exécuter' : 'Run' }))
    expect(await violations(history.container)).toEqual([])
  })
})
