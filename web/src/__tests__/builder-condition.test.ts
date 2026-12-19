import { afterEach, describe, expect, it } from 'vitest'
import { cleanup, render, screen, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import BuilderForm from '@/builder/BuilderForm.vue'
import { createAppI18n } from '@/i18n'
import { formatKeyPath, parseText, renameNodes } from '@/builder/keyPath'
import {
  MAX_COMPARISONS,
  MAX_NODES,
  comparisonCheck,
  settingsCheck,
  upstreamOf,
  workflowIssues,
  type ComponentDef,
  type Condition,
} from '@/builder/model'
import { sampleConnected, testCatalogue as sampleCatalogue } from './catalogue'
import { useBuilder } from '@/builder/useBuilder'

const catalogue = sampleCatalogue('en')
const github = catalogue.actions[0] as ComponentDef
const discord = catalogue.reactions[0] as ComponentDef
const todoist = catalogue.reactions[1] as ComponentDef
const trigger = { node: 'trigger', title: github.label, keys: github.keys }

function condition(...comparisons: Condition['comparisons']): Condition {
  return { id: 'c', connective: 'all', comparisons, then: [], else: [] }
}

describe('key paths', () => {
  it('reads every value to insert, and whether one stands alone', () => {
    expect(parseText('Review {{ trigger.pr_title }} at {{trigger.pr_url}}')).toEqual({
      ok: true,
      alone: false,
      references: [
        { node: 'trigger', key: 'pr_title', optional: false, text: '{{ trigger.pr_title }}' },
        { node: 'trigger', key: 'pr_url', optional: false, text: '{{trigger.pr_url}}' },
      ],
    })
    expect(parseText(' {{ node_2.message_url? }} ')).toMatchObject({ ok: true, alone: true })
    expect(parseText('no value at all')).toEqual({ ok: true, references: [], alone: false })
  })

  it('refuses what the server refuses', () => {
    for (const text of ['{{ trigger }}', '{{ step_2.key }}', '{{ trigger.Title }}', '{{ x']) {
      expect(parseText(text).ok).toBe(false)
    }
  })

  it('renames nodes and keeps the rest of the text', () => {
    const renamed = new Map([['node_3', 'node_2']])
    expect(renameNodes('A {{ node_3.task_url? }} and {{ trigger.pr_title }}', renamed)).toBe(
      'A {{ node_2.task_url? }} and {{ trigger.pr_title }}',
    )
    expect(formatKeyPath('trigger', 'pr_url', true)).toBe('{{ trigger.pr_url? }}')
  })
})

describe('renumbering', () => {
  it('follows a step when one is added or removed before it', () => {
    const b = useBuilder()
    const first = b.addReaction('main', 0)
    const second = b.addReaction('main', 1)
    b.setSetting(second.id, 'message', 'See {{ node_2.task_url }}')
    b.addReaction('main', 0)
    expect(second.settings.message).toBe('See {{ node_3.task_url }}')
    b.removeReaction(first.id)
    expect(second.settings.message).toBe('See {{ node_0.task_url }}')
  })

  it('renames a branch only from the steps that branch can see', () => {
    const b = useBuilder()
    b.addReaction('main', 0)
    b.addCondition({ keyPath: '{{ node_2.message_url }}', comparison: 'any.is_present', value: '' })
    const yes = [b.addReaction('then', 0), b.addReaction('then', 1)]
    const no = b.addReaction('else', 0)
    b.setSetting(yes[1]!.id, 'content', '{{ node_3.message_url }}')
    b.setSetting(no.id, 'content', '{{ node_3.task_url }}')
    b.removeReaction(yes[0]!.id)
    expect(yes[1]!.settings.content).toBe('{{ node_0.message_url }}')
    expect(no.settings.content).toBe('{{ node_3.task_url }}')
    b.addReaction('main', 0)
    expect(b.draft.value.condition!.comparisons[0]!.keyPath).toBe('{{ node_3.message_url }}')
    expect(no.settings.content).toBe('{{ node_4.task_url }}')
  })
})

describe('an open field', () => {
  afterEach(cleanup)

  it('shows the key paths a rename changed, and keeps them when typing goes on', async () => {
    const b = useBuilder()
    b.setComponent(b.draft.value.trigger.id, github.id)
    const first = b.addReaction('main', 0)
    b.setComponent(first.id, todoist.id)
    const second = b.addReaction('main', 1)
    b.setComponent(second.id, todoist.id)
    b.setSetting(second.id, 'content', 'See {{ node_2.task_url }}')
    render(BuilderForm, {
      props: { builder: b, catalogue, connected: sampleConnected },
      global: { plugins: [createAppI18n('en')] },
    })
    const user = userEvent.setup()
    const cards = () =>
      screen.getAllByRole('heading', { level: 3 }).map((h) => within(h).getByRole('button'))
    await user.click(cards()[2]!)
    await user.click(cards()[1]!)
    await user.click(screen.getAllByRole('button', { name: 'Remove this step' })[0]!)

    const input = screen.getAllByLabelText(/^Task/)[0] as HTMLInputElement
    expect(second.settings.content).toBe('See {{ node_0.task_url }}')
    expect(input.value).toBe('See {{ node_0.task_url }}')
    await user.type(input, '!')
    expect(second.settings.content).toBe('See {{ node_0.task_url }}!')
  })
})

describe('the values a step uses', () => {
  const step = (settings: Record<string, string>) => ({ id: 's', component: '', settings })

  it('offers only the steps before, in each branch', () => {
    const b = useBuilder()
    b.setComponent(b.draft.value.trigger.id, github.id)
    const first = b.addReaction('main', 0)
    b.setComponent(first.id, todoist.id)
    const c = b.addCondition()
    const yes = b.addReaction('then', 0)
    const later = b.addReaction('then', 1)
    const no = b.addReaction('else', 0)
    const nodes = (id: string) => upstreamOf(b.draft.value, id, catalogue).map((s) => s.node)
    expect(nodes(b.draft.value.trigger.id)).toEqual([])
    expect(nodes(first.id)).toEqual(['trigger'])
    expect(nodes(c)).toEqual(['trigger', 'node_2'])
    expect(nodes(later.id)).toEqual(['trigger', 'node_2', 'node_3'])
    expect(nodes(no.id)).toEqual(['trigger', 'node_2'])
    expect(nodes(yes.id)).toEqual(['trigger', 'node_2'])
  })

  it('checks each value against the server rules', () => {
    const check = (def: ComponentDef, settings: Record<string, string>) =>
      settingsCheck(step(settings), def, [trigger])
    expect(check(discord, { channel: '{{ trigger.pr_title }}' }).issues).toEqual([
      { code: 'key_path_not_accepted', param: 'channel', label: 'Channel' },
    ])
    expect(check(discord, { message: '{{ trigger.pr_title' }).issues).toEqual([
      { code: 'invalid_key_path', param: 'message', label: 'Message' },
    ])
    expect(check(discord, { message: '{{ node_2.message_url }}' }).issues).toMatchObject([
      { code: 'not_upstream', ref: '{{ node_2.message_url }}' },
    ])
    expect(check(discord, { message: '{{ trigger.title }}' }).issues).toMatchObject([
      { code: 'unknown_key' },
    ])
    expect(check(discord, { message: '{{ trigger.pr_title? }}' }).issues).toMatchObject([
      { code: 'optional_not_allowed' },
    ])
  })

  it('warns when a value that may be missing would stop the run', () => {
    const required = settingsCheck(step({ content: '{{ trigger.requested_reviewer }}' }), todoist, [
      trigger,
    ])
    expect(required.warnings).toEqual([
      expect.not.objectContaining({ optional: expect.anything() }),
    ])
    const optional = settingsCheck(
      step({ description: '{{ trigger.requested_reviewer }}' }),
      todoist,
      [trigger],
    )
    expect(optional.warnings).toMatchObject([{ optional: '{{ trigger.requested_reviewer? }}' }])
    const marked = settingsCheck(
      step({ description: '{{ trigger.requested_reviewer? }}' }),
      todoist,
      [trigger],
    )
    expect(marked).toEqual({ issues: [], warnings: [] })
  })

  it('counts every step, the trigger and condition included', () => {
    const b = useBuilder()
    for (let i = 0; i < MAX_NODES - 1; i++) b.addReaction('main', i)
    expect(workflowIssues(b.draft.value)).toEqual([])
    b.addReaction('main', 0)
    expect(workflowIssues(b.draft.value)).toEqual([
      { code: 'too_many_nodes', count: MAX_NODES + 1 },
    ])
  })
})

describe('the comparisons of a condition', () => {
  const comparisons = catalogue.comparisons
  const check = (c: Condition) => comparisonCheck(c, [trigger], comparisons)
  const title = '{{ trigger.pr_title }}'

  it('holds 1 to 10 comparisons', () => {
    expect(check(condition()).issues).toEqual([{ code: 'comparison_count', count: 0 }])
    const many = Array.from({ length: MAX_COMPARISONS + 1 }, () => ({
      keyPath: title,
      comparison: 'any.is_present',
      value: '',
    }))
    expect(check(condition(...many)).issues).toEqual([
      { code: 'comparison_count', count: MAX_COMPARISONS + 1 },
    ])
  })

  it('compares one value, never written with “?” nor among other text', () => {
    for (const keyPath of ['', 'x {{ trigger.pr_title }}', '{{ trigger.pr_title? }}']) {
      expect(check(condition({ keyPath, comparison: 'any.is_present', value: '' })).issues).toEqual(
        [{ code: 'left_side', comparison: 0 }],
      )
    }
  })

  it('takes an empty value for equals, but not for contains and its kin', () => {
    const empty = (comparison: string) =>
      check(condition({ keyPath: title, comparison, value: '' })).issues
    expect(empty('text.equals')).toEqual([])
    expect(empty('text.does_not_equal')).toEqual([])
    for (const id of ['contains', 'starts_with', 'ends_with', 'does_not_contain']) {
      expect(empty(`text.${id}`)).toEqual([{ code: 'empty_value', comparison: 0 }])
    }
  })

  it('warns that a “does not” comparison holds when the value is missing', () => {
    const result = check(
      condition(
        {
          keyPath: '{{ trigger.requested_reviewer }}',
          comparison: 'text.does_not_equal',
          value: 'a',
        },
        { keyPath: '{{ trigger.requested_reviewer }}', comparison: 'text.equals', value: 'a' },
      ),
    )
    expect(result).toEqual({ issues: [], warnings: [{ code: 'maybe_negative', comparison: 0 }] })
  })
})

describe('the condition editor', () => {
  afterEach(cleanup)

  async function setUp(locale: 'en' | 'fr' = 'en') {
    const builder = useBuilder()
    builder.setComponent(builder.draft.value.trigger.id, github.id)
    render(BuilderForm, {
      props: { builder, catalogue: sampleCatalogue(locale), connected: sampleConnected },
      global: { plugins: [createAppI18n(locale)] },
    })
    const user = userEvent.setup()
    const fr = locale === 'fr'
    await user.click(
      screen.getByRole('button', {
        name: fr ? 'Ajouter une étape après trigger' : 'Add a step after trigger',
      }),
    )
    const reaction = screen.queryByRole('button', { name: /^(Reaction|Réaction)$/ })
    if (reaction) await user.click(reaction)
    await user.click(
      screen.getByRole('button', {
        name: fr ? 'Ajouter une étape après node_2' : 'Add a step after node_2',
      }),
    )
    await user.click(screen.getByRole('button', { name: 'Condition' }))
    return { builder, user }
  }

  it('starts with one comparison on the trigger’s first value', async () => {
    const { builder } = await setUp()
    expect(builder.draft.value.condition!.comparisons).toEqual([
      { keyPath: '{{ trigger.requested_reviewer }}', comparison: 'text.equals', value: '' },
    ])
    const first = screen.getByRole('group', { name: 'Comparison 1' })
    expect(within(first).getByLabelText('Value')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Remove comparison 1' })).toBeNull()
  })

  it('joins comparisons with “any”, and says what is wrong under each control', async () => {
    const { builder, user } = await setUp()
    await user.click(screen.getByRole('radio', { name: 'any of these holds' }))
    await user.click(screen.getByRole('button', { name: 'Add a comparison' }))
    const second = screen.getByRole('group', { name: 'Comparison 2' })
    expect(document.activeElement).toBe(within(second).getByLabelText('Value'))
    await user.selectOptions(within(second).getByLabelText('Comparison'), 'contains')

    const value = within(second).getByLabelText('Compared with')
    expect(value.getAttribute('aria-invalid')).toBe('true')
    expect(value.getAttribute('aria-describedby')).toBeTruthy()
    expect(screen.getAllByText('This comparison needs something to compare with')).toHaveLength(1)

    await user.type(value, 'urgent')
    expect(value.getAttribute('aria-invalid')).toBeNull()
    expect(builder.draft.value.condition).toMatchObject({
      connective: 'any',
      comparisons: [
        { comparison: 'text.equals' },
        { comparison: 'text.contains', value: 'urgent' },
      ],
    })

    await user.selectOptions(within(second).getByLabelText('Comparison'), 'is present')
    expect(within(second).queryByLabelText('Compared with')).toBeNull()
    await user.click(screen.getByRole('button', { name: 'Remove comparison 2' }))
    expect(builder.draft.value.condition!.comparisons).toHaveLength(1)
  })

  it('warns under the comparison when a missing value makes it hold', async () => {
    await setUp()
    const first = screen.getByRole('group', { name: 'Comparison 1' })
    await userEvent.selectOptions(within(first).getByLabelText('Comparison'), 'does not equal')
    const warning = within(first).getByText(
      'This value may be missing, and a “does not” comparison holds when it is.',
    )
    expect(within(first).getByLabelText('Comparison').getAttribute('aria-describedby')).toBe(
      warning.id,
    )
  })

  it('stops offering comparisons at ten', async () => {
    const { user } = await setUp()
    for (let i = 1; i < MAX_COMPARISONS; i++) {
      await user.click(screen.getByRole('button', { name: 'Add a comparison' }))
    }
    expect(screen.queryByRole('button', { name: 'Add a comparison' })).toBeNull()
    expect(screen.getByText('A condition holds at most 10 comparisons.')).toBeTruthy()
  })

  it('reads in French', async () => {
    await setUp('fr')
    const first = screen.getByRole('group', { name: 'Comparaison 1' })
    expect(within(first).getByRole('option', { name: /Relecteur demandé/ })).toBeTruthy()
    expect(within(first).getByRole('option', { name: 'est égal à' })).toBeTruthy()
  })
})

describe('inserting a value', () => {
  afterEach(cleanup)

  it('writes the value into the field, and warns when it may be missing', async () => {
    const builder = useBuilder()
    builder.setComponent(builder.draft.value.trigger.id, github.id)
    const step = builder.addReaction('main', 0)
    builder.setComponent(step.id, todoist.id)
    render(BuilderForm, {
      props: { builder, catalogue, connected: sampleConnected },
      global: { plugins: [createAppI18n('en')] },
    })
    const user = userEvent.setup()
    const card = screen.getByRole('heading', { level: 3, name: /node_2/ })
    await user.click(within(card).getByRole('button'))
    await user.click(
      screen.getByRole('button', {
        name: /^Insert Requested reviewer from Trigger · GitHub .* into “Description”$/,
      }),
    )
    expect(step.settings.description).toBe('{{ trigger.requested_reviewer }}')
    expect(
      screen.getAllByText(/“Description” uses \{\{ trigger.requested_reviewer \}\}, which may be/)
        .length,
    ).toBeGreaterThan(0)
  })

  it('hides the add buttons once the workflow is full', async () => {
    const builder = useBuilder()
    for (let i = 0; i < MAX_NODES - 1; i++) builder.addReaction('main', i)
    render(BuilderForm, {
      props: { builder, catalogue, connected: sampleConnected },
      global: { plugins: [createAppI18n('en')] },
    })
    expect(screen.queryByRole('button', { name: /^Add a step/ })).toBeNull()
    expect(screen.getByText(/holds the most steps it can: 20/)).toBeTruthy()
  })
})
