import { afterEach, describe, expect, it } from 'vitest'
import { cleanup, render, screen, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import axe from 'axe-core'
import BuilderForm from '@/builder/BuilderForm.vue'
import { createAppI18n } from '@/i18n'
import { sampleCatalogue, sampleConnected } from '@/builder/sample'
import { useBuilder } from '@/builder/useBuilder'

function renderBuilder(locale: 'en' | 'fr' = 'en') {
  const builder = useBuilder()
  const view = render(BuilderForm, {
    props: { builder, catalogue: sampleCatalogue, connected: sampleConnected },
    global: { plugins: [createAppI18n(locale)] },
  })
  return { builder, ...view }
}

type User = ReturnType<typeof userEvent.setup>

/**
 * Presses a "+ Add a step" button. The last one of the main list also offers a
 * condition, so it opens a choice, and the helper takes the given one. The others
 * add a reaction at once.
 */
async function addStep(user: User, where: string, kind: string | RegExp = /^(Reaction|Réaction)$/) {
  await user.click(screen.getByRole('button', { name: where }))
  const choice = screen.queryByRole('button', { name: kind })
  if (choice) await user.click(choice)
}

const cards = () =>
  screen.getAllByRole('heading', { level: 3 }).map((h) => within(h).getByRole('button'))
const badges = () => cards().map((b) => b.querySelector('.badge')?.textContent)

describe('the builder form', () => {
  afterEach(cleanup)

  it('starts with a trigger to choose, and says a reaction is missing', () => {
    renderBuilder()
    expect(cards()).toHaveLength(1)
    const trigger = cards()[0]!
    expect(trigger.textContent).toContain('trigger')
    expect(trigger.textContent).toContain('Choose an action')
    expect(screen.getByText('Add at least one reaction.')).toBeTruthy()
  })

  it('opens a card in place, and closes it again', async () => {
    renderBuilder()
    const trigger = cards()[0]!
    expect(trigger.getAttribute('aria-expanded')).toBe('false')
    expect(screen.queryByLabelText('Action')).toBeNull()

    await userEvent.click(trigger)
    expect(trigger.getAttribute('aria-expanded')).toBe('true')
    expect(screen.getByLabelText('Action')).toBeTruthy()

    await userEvent.click(trigger)
    expect(screen.queryByLabelText('Action')).toBeNull()
  })

  it('shows, on a closed card, its summary and what is left to fix', async () => {
    renderBuilder()
    await userEvent.click(cards()[0]!)
    await userEvent.selectOptions(
      screen.getByLabelText('Action'),
      'GitHub · Review requested on a pull request',
    )
    await userEvent.click(cards()[0]!)

    const trigger = cards()[0]!
    expect(trigger.textContent).toContain('GitHub · Review requested on a pull request')
    const toFix = screen.getByRole('list', { name: 'To fix' })
    expect(within(toFix).getByText('“Repository” is required')).toBeTruthy()

    await userEvent.click(trigger)
    await userEvent.type(screen.getByLabelText(/Repository/), 'Holo-Org/Area')
    await userEvent.click(trigger)
    expect(screen.queryByRole('list', { name: 'To fix' })).toBeNull()
    expect(screen.getByText('Repository: Holo-Org/Area')).toBeTruthy()
  })

  it('says that a service is not connected, on the card and in what to fix', async () => {
    renderBuilder()
    await addStep(userEvent.setup(), 'Add a step after trigger')
    const reaction = cards()[1]!
    await userEvent.selectOptions(
      screen.getByLabelText('Reaction'),
      'Discord · Post a channel message',
    )
    await userEvent.click(reaction)
    expect(reaction.textContent).toContain('Discord · not connected')
    expect(screen.getByText('Connect Discord')).toBeTruthy()
  })

  it('reports an empty required field as soon as the field is left', async () => {
    renderBuilder()
    await addStep(userEvent.setup(), 'Add a step after trigger')
    await userEvent.selectOptions(
      screen.getByLabelText('Reaction'),
      'Discord · Post a channel message',
    )
    const channel = screen.getByLabelText(/Channel/)
    expect(screen.queryByText('“Channel” is required')).toBeNull()
    await userEvent.click(channel)
    await userEvent.tab()
    expect(await screen.findByText('“Channel” is required')).toBeTruthy()
    expect(channel.getAttribute('aria-invalid')).toBe('true')
  })

  it('adds a step between any two cards', async () => {
    renderBuilder()
    const user = userEvent.setup()
    await addStep(user, 'Add a step after trigger')
    await addStep(user, 'Add a step after node_2')
    expect(badges()).toEqual(['trigger', 'node_2', 'node_3'])

    // Between the trigger and what follows it: a click adds a reaction at once.
    await user.click(screen.getByRole('button', { name: 'Add a step after trigger' }))
    expect(badges()).toEqual(['trigger', 'node_2', 'node_3', 'node_4'])
    // The new card is the one right under the trigger, and it is open.
    const [, second] = cards()
    expect(second!.getAttribute('aria-expanded')).toBe('true')
  })

  it('moves focus to the first field of a step it adds', async () => {
    renderBuilder()
    await addStep(userEvent.setup(), 'Add a step after trigger')
    expect(document.activeElement).toBe(screen.getByLabelText('Reaction'))
  })

  it('removes a step, and keeps the trigger', async () => {
    renderBuilder()
    await addStep(userEvent.setup(), 'Add a step after trigger')
    expect(screen.getByRole('button', { name: 'Remove this step' })).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: 'Remove this step' }))
    expect(badges()).toEqual(['trigger'])
    await userEvent.click(cards()[0]!)
    expect(screen.queryByRole('button', { name: 'Remove this step' })).toBeNull()
  })

  it('closes the choice of a step with Escape and gives the focus back', async () => {
    renderBuilder()
    const user = userEvent.setup()
    const button = screen.getByRole('button', { name: 'Add a step after trigger' })
    await user.click(button)
    expect(screen.getByRole('button', { name: 'Condition' })).toBeTruthy()
    await user.keyboard('{Escape}')
    expect(screen.queryByRole('button', { name: 'Condition' })).toBeNull()
    expect(document.activeElement).toBe(button)
  })

  it('offers a condition only at the end of the main list, and only once', async () => {
    renderBuilder()
    const user = userEvent.setup()
    await addStep(user, 'Add a step after trigger')
    await addStep(user, 'Add a step after node_2')
    await user.click(screen.getByRole('button', { name: 'Add a step after trigger' }))
    expect(screen.queryByRole('button', { name: 'Condition' })).toBeNull()

    await user.click(screen.getByRole('button', { name: 'Add a step after node_4' }))
    await user.click(screen.getByRole('button', { name: 'Condition' }))
    expect(screen.getByRole('heading', { level: 3, name: /condition/ })).toBeTruthy()
    // With a condition, the main list ends: its last button adds a reaction.
    await user.click(screen.getByRole('button', { name: 'Add a step after node_4' }))
    expect(screen.queryByRole('button', { name: 'Condition' })).toBeNull()
    expect(badges().filter((n) => n === 'condition')).toHaveLength(1)
  })

  describe('with a condition', () => {
    async function withCondition(locale: 'en' | 'fr' = 'en') {
      const view = renderBuilder(locale)
      const user = userEvent.setup()
      const fr = locale === 'fr'
      await addStep(user, fr ? 'Ajouter une étape après trigger' : 'Add a step after trigger')
      await addStep(
        user,
        fr ? 'Ajouter une étape après node_2' : 'Add a step after node_2',
        'Condition',
      )
      return { ...view, user }
    }

    it('splits the list into two columns that read as empty', async () => {
      await withCondition()
      const yes = screen.getByRole('heading', { level: 2, name: 'If true' }).closest('section')!
      const no = screen.getByRole('heading', { level: 2, name: 'Otherwise' }).closest('section')!
      for (const column of [yes, no]) {
        expect(
          within(column).getByText('Nothing happens. The run ends here and succeeds.'),
        ).toBeTruthy()
      }
      expect(
        screen.getByText('Both branches are empty, so the condition decides nothing'),
      ).toBeTruthy()
    })

    it('adds a step at the end of each branch, and between two of its cards', async () => {
      await withCondition()
      await userEvent.click(screen.getByRole('button', { name: 'Add a step to “If true”' }))
      await userEvent.click(screen.getByRole('button', { name: 'Add a step to “Otherwise”' }))
      const yes = screen.getByRole('heading', { level: 2, name: 'If true' }).closest('section')!
      const no = screen.getByRole('heading', { level: 2, name: 'Otherwise' }).closest('section')!
      expect(within(yes).queryByText(/Nothing happens/)).toBeNull()
      expect(within(no).queryByText(/Nothing happens/)).toBeNull()
      expect(within(yes).getAllByRole('heading', { level: 3 })).toHaveLength(1)

      // Both branches continue the numbering after the same node.
      expect(yes.querySelector('.badge')?.textContent).toBe('node_3')
      expect(no.querySelector('.badge')?.textContent).toBe('node_3')

      await userEvent.click(within(yes).getByRole('button', { name: 'Add a step after node_3' }))
      expect(within(yes).getAllByRole('heading', { level: 3 })).toHaveLength(2)
    })

    it('says what became of the branches when the condition is removed', async () => {
      await withCondition()
      await userEvent.click(screen.getByRole('button', { name: 'Add a step to “If true”' }))
      await userEvent.click(screen.getByRole('button', { name: 'Add a step to “Otherwise”' }))
      // The condition card is still open from when it was added.
      await userEvent.click(screen.getByRole('button', { name: 'Remove the condition' }))

      expect(screen.queryByRole('heading', { level: 2 })).toBeNull()
      expect(screen.getByRole('status').textContent).toBe(
        'Condition removed. The “If true” steps now always run, and 1 “Otherwise” step was dropped.',
      )
      // The "if true" step now follows the others, and a condition can be added again.
      expect(badges()).toEqual(['trigger', 'node_2', 'node_3'])
    })
  })
})

describe('accessibility', () => {
  afterEach(cleanup)

  async function violations(container: Element) {
    const result = await axe.run(container, {
      // jsdom has no layout, so contrast cannot be measured here.
      rules: { 'color-contrast': { enabled: false } },
    })
    return result.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(' | ')}`)
  }

  it.each(['en', 'fr'] as const)(
    'has no axe violation, open and with a condition (%s)',
    async (locale) => {
      const { container } = renderBuilder(locale)
      const user = userEvent.setup()
      const fr = locale === 'fr'
      await addStep(user, fr ? 'Ajouter une étape après trigger' : 'Add a step after trigger')
      await addStep(
        user,
        fr ? 'Ajouter une étape après node_2' : 'Add a step after node_2',
        'Condition',
      )
      await user.click(cards()[0]!)
      expect(await violations(container)).toEqual([])
    },
  )
})
